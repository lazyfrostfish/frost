package orbit

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"orbit/internal/core"
	"orbit/internal/core/lsp"
	"orbit/internal/lang"
)

// LangServerInfo is the wire shape of one language-server status row —
// exactly what the IDE's language-service panel renders (name, language,
// Running/Stopped, restart & configure buttons).
type LangServerInfo struct {
	Language string `json:"language"`
	Name     string `json:"name"`
	Version  string `json:"version,omitempty"`
	State    string `json:"state"` // starting | running | stopped | error
	Error    string `json:"error,omitempty"`
	Ready    bool   `json:"ready"` // true when the server is usable
}

// lspManager owns one lsp.Server per language for the open project.
type lspManager struct {
	mu          sync.Mutex
	root        string
	servers     map[string]*lsp.Server   // language -> running server
	starting    map[string]chan struct{} // language -> in-flight start
	stopGen     map[string]uint64        // language -> bumped to cancel an in-flight start
	errs        map[string]string        // language -> last auto-start error
	overrides   map[string]LSPServerOverride
	progress    map[string][]lsp.Progress
	gen         uint64 // bumped when project/config changes an in-flight start belongs to
	initTimeout float64
	svc         *Service
}

// LSPServerOverride is a user-configured language server launch spec saved
// in settings.json (Settings > Language Servers > Custom executable).
type LSPServerOverride struct {
	Command string   `json:"command,omitempty"`
	Args    []string `json:"args,omitempty"`
}

func newLSPManager() *lspManager {
	return &lspManager{
		servers: map[string]*lsp.Server{}, starting: map[string]chan struct{}{}, stopGen: map[string]uint64{},
		errs: map[string]string{}, overrides: map[string]LSPServerOverride{},
		progress: map[string][]lsp.Progress{}, initTimeout: 120,
	}
}

// SetLSPServerOverrides replaces the per-language custom server launch specs
// and stops running servers so the next file open picks up the new config.
func (s *Service) SetLSPServerOverrides(overrides map[string]LSPServerOverride) {
	s.lsp.setOverrides(overrides)
}

// SetLSPInitTimeout sets how many seconds a freshly started language server
// may take to answer initialize.
func (s *Service) SetLSPInitTimeout(seconds float64) {
	if seconds < 5 {
		seconds = 5
	}
	if seconds > 300 {
		seconds = 300
	}
	s.lsp.mu.Lock()
	s.lsp.initTimeout = seconds
	s.lsp.mu.Unlock()
}

func (m *lspManager) setOverrides(overrides map[string]LSPServerOverride) {
	clean := map[string]LSPServerOverride{}
	for k, v := range overrides {
		v.Command = strings.TrimSpace(v.Command)
		if v.Command == "" && len(v.Args) == 0 {
			continue
		}
		clean[k] = v
	}
	m.mu.Lock()
	changed := len(clean) != len(m.overrides)
	if !changed {
		for k, v := range clean {
			old, ok := m.overrides[k]
			if !ok || old.Command != v.Command || strings.Join(old.Args, "\x00") != strings.Join(v.Args, "\x00") {
				changed = true
				break
			}
		}
	}
	if !changed {
		m.mu.Unlock()
		return
	}
	old := m.servers
	cleared := make([]string, 0, len(m.progress))
	for lang := range m.progress {
		cleared = append(cleared, lang)
	}
	m.servers = map[string]*lsp.Server{}
	m.errs = map[string]string{}
	m.progress = map[string][]lsp.Progress{}
	m.overrides = clean
	m.gen++
	m.mu.Unlock()
	for _, srv := range old {
		_ = srv.Stop()
	}
	for _, lang := range cleared {
		if m.svc != nil {
			m.svc.fireLSPProgress(lang, nil)
		}
	}
}

// lspPushHandler forwards server notifications (published diagnostics)
// to the Service, which in turn hands them to the UI.
type lspPushHandler struct {
	svc  *Service
	lang string
}

func (h lspPushHandler) OnDiagnostics(uri string, _ []lsp.Diagnostic) {
	if h.svc != nil {
		core.Run("orbit: LSP diagnostics handler", func() {
			h.svc.fireLSPDiag(h.lang, lsp.URIToPath(uri))
		})
	}
}

func (h lspPushHandler) OnStateChange(old, new lsp.State) {}

func (h lspPushHandler) OnProgress(list []lsp.Progress) {
	if h.svc != nil {
		core.Run("orbit: LSP progress handler", func() {
			h.svc.fireLSPProgress(h.lang, list)
		})
	}
}

// SetLSPDiagnosticsHandler registers a callback fired whenever a language
// server publishes diagnostics (called from the server's reader goroutine).
func (s *Service) SetLSPDiagnosticsHandler(fn func(lang, path string)) {
	s.lspDiagMu.Lock()
	s.lspDiagFn = fn
	s.lspDiagMu.Unlock()
}

func (s *Service) fireLSPDiag(lang, path string) {
	s.lspDiagMu.RLock()
	fn := s.lspDiagFn
	s.lspDiagMu.RUnlock()
	if fn != nil {
		core.Run("orbit: LSP diagnostics callback", func() { fn(lang, path) })
	}
}

// SetLSPProgressHandler registers a callback fired whenever a language
// server reports work-done progress changes.
func (s *Service) SetLSPProgressHandler(fn func()) {
	s.lspProgressMu.Lock()
	s.lspProgressFn = fn
	s.lspProgressMu.Unlock()
}

func (s *Service) fireLSPProgress(lang string, list []lsp.Progress) {
	s.lspProgressMu.Lock()
	if s.lspProgress == nil {
		s.lspProgress = map[string][]lsp.Progress{}
	}
	if len(list) == 0 {
		delete(s.lspProgress, lang)
	} else {
		s.lspProgress[lang] = append([]lsp.Progress(nil), list...)
	}
	fn := s.lspProgressFn
	s.lspProgressMu.Unlock()
	if fn != nil {
		core.Run("orbit: LSP progress callback", fn)
	}
}

// LSPProgressInfo is one active indexing/progress item shown in the bottom
// status bar, tagged with its language server.
type LSPProgressInfo struct {
	Language   string  `json:"language"`
	Name       string  `json:"name"`
	Title      string  `json:"title,omitempty"`
	Message    string  `json:"message,omitempty"`
	Percentage float64 `json:"percentage,omitempty"`
	HasPercent bool    `json:"hasPercent,omitempty"`
}

// LSPProgress returns every active work-done progress item of running
// language servers.
func (s *Service) LSPProgress() []LSPProgressInfo {
	s.mu.RLock()
	root := s.root
	s.mu.RUnlock()
	_ = root
	s.lspProgressMu.RLock()
	defer s.lspProgressMu.RUnlock()
	var out []LSPProgressInfo
	for lang, list := range s.lspProgress {
		name := lsp.ServerName(lang)
		for _, p := range list {
			out = append(out, LSPProgressInfo{
				Language: lang, Name: name, Title: p.Title, Message: p.Message,
				Percentage: p.Percentage, HasPercent: p.HasPercent,
			})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Language != out[j].Language {
			return out[i].Language < out[j].Language
		}
		return out[i].Title < out[j].Title
	})
	return out
}

// setRoot stops every server when the project changes. Re-setting the
// same root is a no-op, so callers may invoke it before every request.
func (m *lspManager) setRoot(root string) {
	m.mu.Lock()
	if m.root == root {
		m.mu.Unlock()
		return
	}
	old := m.servers
	cleared := make([]string, 0, len(m.progress))
	for lang := range m.progress {
		cleared = append(cleared, lang)
	}
	m.servers = map[string]*lsp.Server{}
	m.errs = map[string]string{}
	m.progress = map[string][]lsp.Progress{}
	m.root = root
	m.gen++
	m.mu.Unlock()
	for _, srv := range old {
		_ = srv.Stop()
	}
	for _, lang := range cleared {
		if m.svc != nil {
			m.svc.fireLSPProgress(lang, nil)
		}
	}
}

// server returns the current server for lang (nil when none is running).
func (m *lspManager) server(lang string) *lsp.Server {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.servers[lang]
}

// ensure returns the running server for lang, starting it lazily. Starting a
// server happens without holding the manager lock (initialize can take many
// seconds), and concurrent requests for the same language share one start.
func (m *lspManager) ensure(lang string) (*lsp.Server, error) {
	for {
		m.mu.Lock()
		if m.root == "" {
			m.mu.Unlock()
			return nil, fmt.Errorf("no project is open")
		}
		if srv, ok := m.servers[lang]; ok {
			info := srv.Info()
			if info.State == lsp.StateRunning || info.State == lsp.StateStarting {
				m.mu.Unlock()
				return srv, nil
			}
			// dead server: drop and restart below
			delete(m.servers, lang)
		}
		if ch, ok := m.starting[lang]; ok {
			m.mu.Unlock()
			<-ch
			// Another goroutine started it. Pick up its result, or retry if
			// that start was discarded because the project/config changed.
			m.mu.Lock()
			if srv, ok := m.servers[lang]; ok {
				info := srv.Info()
				if info.State == lsp.StateRunning || info.State == lsp.StateStarting {
					m.mu.Unlock()
					return srv, nil
				}
			}
			if msg := m.errs[lang]; msg != "" {
				m.mu.Unlock()
				return nil, fmt.Errorf("%s", msg)
			}
			m.mu.Unlock()
			continue
		}
		ch := make(chan struct{})
		m.starting[lang] = ch
		delete(m.errs, lang)
		root := m.root
		ov := m.overrides[lang]
		gen := m.gen
		sgen := m.stopGen[lang]
		timeout := m.initTimeout
		svc := m.svc
		m.mu.Unlock()

		var srv *lsp.Server
		var err error
		if ov.Command != "" || len(ov.Args) > 0 {
			srv, err = lsp.NewServerCommandTimeout(root, lang, ov.Command, ov.Args, timeout,
				lspPushHandler{svc: svc, lang: lang})
		} else {
			srv, err = lsp.NewServerCommandTimeout(root, lang, "", nil, timeout,
				lspPushHandler{svc: svc, lang: lang})
		}

		m.mu.Lock()
		delete(m.starting, lang)
		stale := m.gen != gen || m.stopGen[lang] != sgen
		if stale {
			if srv != nil {
				err = fmt.Errorf("项目或语言服务配置已更改")
			}
		} else if err != nil {
			m.errs[lang] = err.Error()
		} else {
			delete(m.errs, lang)
			m.servers[lang] = srv
		}
		close(ch)
		m.mu.Unlock()
		if stale && srv != nil {
			_ = srv.Stop()
			return nil, err
		}
		if err != nil {
			return nil, err
		}
		return srv, nil
	}
}

// stop shuts down the server for lang.
func (m *lspManager) stop(lang string) {
	m.mu.Lock()
	srv := m.servers[lang]
	_, wasProgress := m.progress[lang]
	delete(m.servers, lang)
	delete(m.errs, lang)
	delete(m.progress, lang)
	m.stopGen[lang]++
	m.mu.Unlock()
	if srv != nil {
		_ = srv.Stop()
	}
	if wasProgress && m.svc != nil {
		m.svc.fireLSPProgress(lang, nil)
	}
}

// stopAll shuts every server down (app exit).
func (m *lspManager) stopAll() {
	m.mu.Lock()
	old := m.servers
	cleared := make([]string, 0, len(m.progress))
	for lang := range m.progress {
		cleared = append(cleared, lang)
	}
	m.servers = map[string]*lsp.Server{}
	m.errs = map[string]string{}
	m.progress = map[string][]lsp.Progress{}
	m.gen++
	m.mu.Unlock()
	for _, srv := range old {
		_ = srv.Stop()
	}
	for _, lang := range cleared {
		if m.svc != nil {
			m.svc.fireLSPProgress(lang, nil)
		}
	}
}

// list reports the status of language servers that are actually active:
// starting, running, stopped-after-start or failed. Languages whose server
// was never started are not listed; opening a file of that language starts
// its server automatically.
func (m *lspManager) list() []LangServerInfo {
	m.mu.Lock()
	servers := make(map[string]*lsp.Server, len(m.servers))
	for k, v := range m.servers {
		servers[k] = v
	}
	starting := make([]string, 0, len(m.starting))
	for lang := range m.starting {
		starting = append(starting, lang)
	}
	errs := make(map[string]string, len(m.errs))
	for k, v := range m.errs {
		errs[k] = v
	}
	m.mu.Unlock()
	out := []LangServerInfo{}
	for lang, srv := range servers {
		info := srv.Info()
		if info.State == lsp.StateStopped && errs[lang] == "" {
			continue
		}
		entry := LangServerInfo{
			Language: lang,
			Name:     info.Name,
			Version:  info.Version,
			State:    string(info.State),
			Error:    info.Error,
			Ready:    info.State == lsp.StateRunning,
		}
		if entry.Name == "" {
			entry.Name = lsp.ServerName(lang)
		}
		if entry.Error == "" {
			entry.Error = errs[lang]
		}
		out = append(out, entry)
		delete(errs, lang)
	}
	for _, lang := range starting {
		if _, ok := servers[lang]; ok {
			continue
		}
		out = append(out, LangServerInfo{
			Language: lang, Name: lsp.ServerName(lang), State: string(lsp.StateStarting),
		})
		delete(errs, lang)
	}
	for lang, msg := range errs {
		if msg == "" {
			continue
		}
		out = append(out, LangServerInfo{
			Language: lang, Name: lsp.ServerName(lang), State: string(lsp.StateError), Error: msg,
		})
	}
	rank := func(st string) int {
		switch st {
		case string(lsp.StateRunning):
			return 0
		case string(lsp.StateStarting):
			return 1
		case string(lsp.StateError):
			return 2
		}
		return 3
	}
	sort.SliceStable(out, func(i, j int) bool {
		ri, rj := rank(out[i].State), rank(out[j].State)
		if ri != rj {
			return ri < rj
		}
		return out[i].Language < out[j].Language
	})
	return out
}

// languageKey maps a display language ("Go", "TypeScript", …) or a language
// id to the LSP language identifier used by the manager.
func languageKey(displayLang string) string {
	key := strings.ToLower(strings.TrimSpace(displayLang))
	if key == "" {
		return ""
	}
	// Direct id match in the embedded table, including compound ids.
	if l := lang.ByID(key); l != nil && len(l.Servers) > 0 {
		return l.ID
	}
	if l := lang.ByID(strings.ReplaceAll(key, " ", "-")); l != nil && len(l.Servers) > 0 {
		return l.ID
	}
	// Display-name match: prefer the definition whose UI mode or name fits.
	if l := lang.ByID(lang.LanguageByName(key)); l != nil && len(l.Servers) > 0 {
		return l.ID
	}
	switch key {
	case "go", "go module", "go.mod":
		return "go"
	case "go workspace", "go.work":
		return "go"
	case "python":
		return "python"
	case "rust":
		return "rust"
	case "typescript", "javascript", "typescript jsx", "javascript jsx":
		return "typescript"
	}
	return ""
}

// lspKeyForPath maps a file path to the LSP language identifier that owns
// it (empty when no language server is configured for the file type).
func lspKeyForPath(path string) string {
	if l := lang.Match(path); l != nil {
		for _, s := range l.Servers {
			if s.Command != "" {
				return l.ID
			}
		}
		// Plain Text, JSONC and other ids without a server map to a shared
		// server when the table has one under the language's ui mode.
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".go":
		return "go"
	case ".py", ".pyi":
		return "python"
	case ".rs":
		return "rust"
	case ".ts", ".tsx", ".mts", ".cts", ".js", ".jsx", ".mjs", ".cjs":
		return "typescript"
	}
	return ""
}

// ---- Service methods (bound to the frontend) ----

// LSPStart ensures the language server for the given language is running for
// the open project and returns its status. lang uses the display form ("Go")
// or the language id.
func (s *Service) LSPStart(_ context.Context, langName string) (LangServerInfo, error) {
	key := languageKey(langName)
	if key == "" {
		return LangServerInfo{}, fmt.Errorf("暂不支持 %s 的语言服务", langName)
	}
	s.mu.RLock()
	root := s.root
	s.mu.RUnlock()
	s.lsp.setRoot(root) // re-target if project changed
	srv, err := s.lsp.ensure(key)
	if err != nil {
		return LangServerInfo{Language: key, Name: lsp.ServerName(key), State: string(lsp.StateError), Error: err.Error()}, nil
	}
	info := srv.Info()
	return LangServerInfo{
		Language: key,
		Name:     info.Name,
		Version:  info.Version,
		State:    string(info.State),
		Ready:    info.State == lsp.StateRunning,
	}, nil
}

// LSPStop stops the language server for lang.
func (s *Service) LSPStop(_ context.Context, langName string) (LangServerInfo, error) {
	key := languageKey(langName)
	if key == "" {
		return LangServerInfo{}, fmt.Errorf("暂不支持 %s 的语言服务", langName)
	}
	s.lsp.stop(key)
	return LangServerInfo{Language: key, Name: lsp.ServerName(key), State: string(lsp.StateStopped)}, nil
}

// LSPList returns the status of all language servers for the panel.
func (s *Service) LSPList() []LangServerInfo {
	s.mu.RLock()
	root := s.root
	s.mu.RUnlock()
	s.lsp.setRoot(root)
	return s.lsp.list()
}

// LSPDiagnostics returns the server-published diagnostics for one file.
func (s *Service) LSPDiagnostics(path string) []IssueInfo {
	s.mu.RLock()
	root := s.root
	s.mu.RUnlock()
	srv := s.lsp.server(lspKeyForPath(path))
	if srv == nil {
		return []IssueInfo{}
	}
	out := []IssueInfo{}
	for _, d := range srv.Diagnostics(path) {
		out = append(out, IssueInfo{
			Path:     path,
			Rel:      coreRel(root, path),
			Line:     d.Line,
			Col:      d.Col,
			Message:  d.Message,
			Severity: sevString(d.Severity),
		})
	}
	return out
}

// LSPDidOpen/DidChange/DidSave/DidClose keep the language server in sync
// with editor tabs.
func (s *Service) LSPDidOpen(_ context.Context, path, text, langID string) error {
	key := langID
	if key == "" {
		key = lspKeyForPath(path)
	}
	srv := s.lsp.server(key)
	if srv == nil {
		return nil
	}
	return srv.DidOpen(path, text, langID)
}

func (s *Service) LSPDidChange(_ context.Context, path, text string) error {
	srv := s.lsp.server(lspKeyForPath(path))
	if srv == nil {
		return nil
	}
	return srv.DidChange(path, text)
}

func (s *Service) LSPDidSave(_ context.Context, path string) error {
	srv := s.lsp.server(lspKeyForPath(path))
	if srv == nil {
		return nil
	}
	return srv.DidSave(path)
}

func (s *Service) LSPDidClose(_ context.Context, path string) error {
	srv := s.lsp.server(lspKeyForPath(path))
	if srv == nil {
		return nil
	}
	return srv.DidClose(path)
}

// LSPComplete returns completion candidates at a 1-based position.
func (s *Service) LSPComplete(_ context.Context, path string, line, col int) ([]lsp.CompletionItem, error) {
	srv, err := s.lspFor(lspKeyForPath(path))
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return srv.Completion(ctx, path, line, col)
}

// LSPHover returns hover markdown at a 1-based position.
func (s *Service) LSPHover(_ context.Context, path string, line, col int) (*lsp.Hover, error) {
	srv, err := s.lspFor(lspKeyForPath(path))
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return srv.Hover(ctx, path, line, col)
}

// LSPDefinition resolves the symbol at a position to its definition.
func (s *Service) LSPDefinition(_ context.Context, path string, line, col int) ([]lsp.Location, error) {
	srv, err := s.lspFor(lspKeyForPath(path))
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return srv.Definition(ctx, path, line, col)
}

// LSPReferences finds usages of the symbol at a position.
func (s *Service) LSPReferences(_ context.Context, path string, line, col int, includeDecl bool) ([]lsp.Location, error) {
	srv, err := s.lspFor(lspKeyForPath(path))
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.References(ctx, path, line, col, includeDecl)
}

// LSPRename renames a symbol workspace-wide, returning per-file edits.
func (s *Service) LSPRename(_ context.Context, path string, line, col int, newName string) (map[string][]lsp.TextEdit, error) {
	srv, err := s.lspFor(lspKeyForPath(path))
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	edits, err := srv.Rename(ctx, path, line, col, newName)
	if err != nil {
		return nil, err
	}
	out := map[string][]lsp.TextEdit{}
	for uri, list := range edits {
		p := uri
		if strings.HasPrefix(uri, "file://") {
			p = lsp.URIToPath(uri)
		}
		out[p] = list
	}
	return out, nil
}

// LSPFormat formats a file with the server's formatter.
func (s *Service) LSPFormat(_ context.Context, path string) ([]lsp.TextEdit, error) {
	srv, err := s.lspFor(lspKeyForPath(path))
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Formatting(ctx, path)
}

// LSPSymbols returns the document outline.
func (s *Service) LSPSymbols(_ context.Context, path string) ([]lsp.Symbol, error) {
	srv, err := s.lspFor(lspKeyForPath(path))
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.DocumentSymbols(ctx, path)
}

// LSPInlayHints returns the server's inlay hints over a 1-based range.
func (s *Service) LSPInlayHints(ctx context.Context, path string, startLine, startCol, endLine, endCol int) ([]lsp.InlayHint, error) {
	srv, err := s.lspFor(lspKeyForPath(path))
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return srv.InlayHints(ctx, path, startLine, startCol, endLine, endCol)
}

// LSPSignatureHelp returns the call signatures at a 1-based position.
func (s *Service) LSPSignatureHelp(ctx context.Context, path string, line, col int) (*lsp.SignatureHelp, error) {
	srv, err := s.lspFor(lspKeyForPath(path))
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	return srv.SignatureHelp(ctx, path, line, col)
}

// LSPCodeActions returns code actions at a 1-based position.
func (s *Service) LSPCodeActions(ctx context.Context, path string, line, col int) ([]lsp.CodeAction, error) {
	srv, err := s.lspFor(lspKeyForPath(path))
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	return srv.CodeActions(ctx, path, line, col)
}

// LSPExecuteCommand runs a server command returned by a code action.
func (s *Service) LSPExecuteCommand(ctx context.Context, langName, command string, args []json.RawMessage) error {
	key := languageKey(langName)
	if key == "" {
		key = langName
	}
	srv, err := s.lspFor(key)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	return srv.ExecuteCommand(ctx, command, args)
}

// LSPWorkspaceSymbols searches the project's symbols for query.
func (s *Service) LSPWorkspaceSymbols(ctx context.Context, langName, query string) ([]lsp.WorkspaceSymbol, error) {
	key := languageKey(langName)
	if key == "" {
		key = "go"
	}
	srv, err := s.lspFor(key)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	out, err := srv.WorkspaceSymbols(ctx, query)
	if err != nil {
		return nil, err
	}
	if len(out) > 300 {
		out = out[:300]
	}
	return out, nil
}

// lspFor returns a ready server for key, starting it if needed.
func (s *Service) lspFor(key string) (*lsp.Server, error) {
	s.mu.RLock()
	root := s.root
	s.mu.RUnlock()
	s.lsp.setRoot(root)
	return s.lsp.ensure(key)
}

// sevString maps LSP severity to Orbit's issue severity labels.
func sevString(sev lsp.Severity) string {
	switch sev {
	case lsp.Err:
		return "error"
	case lsp.Warning:
		return "warning"
	case lsp.Info:
		return "info"
	default:
		return "hint"
	}
}

// coreRel re-exports core.Rel for this file.
func coreRel(root, path string) string {
	if root == "" {
		return filepath.Base(path)
	}
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(rel)
}

// LSPToolInfo is the installation status of one language server binary,
// shown by the language-server settings panel so it can offer a one-click
// install for the missing ones.
type LSPToolInfo struct {
	Language    string   `json:"language"`
	LanguageID  string   `json:"languageId,omitempty"`
	Name        string   `json:"name"`
	DisplayName string   `json:"displayName,omitempty"`
	InstallCmd  string   `json:"installCmd"`
	InstallKind string   `json:"installKind,omitempty"` // command | release | manual
	InstallHint string   `json:"installHint,omitempty"`
	InstallURL  string   `json:"installUrl,omitempty"`
	Installed   bool     `json:"installed"`
	Path        string   `json:"path,omitempty"`
	Version     string   `json:"version,omitempty"`
	Args        []string `json:"args,omitempty"`
}

// LSPToolLabel returns the display name of a language-server language key.
func LSPToolLabel(langID string) string {
	return lang.Label(langID)
}

// firstInstallURL extracts the first http(s) link from an install hint.
func firstInstallURL(s string) string {
	for _, field := range strings.Fields(s) {
		start := strings.Index(field, "http://")
		if start < 0 {
			start = strings.Index(field, "https://")
		}
		if start < 0 {
			continue
		}
		u := field[start:]
		u = strings.TrimRight(u, ").,;，。；）]}>\"'")
		if u != "" {
			return u
		}
	}
	return ""
}

// classifyInstall sets InstallKind/InstallURL of info from its command and
// the embedded server entries.
func classifyInstall(info *LSPToolInfo, langID string) {
	info.InstallKind = "manual"
	if info.InstallCmd != "" {
		info.InstallKind = "command"
	} else if _, ok := lsp.ReleaseInstallForLang(langID); ok {
		info.InstallKind = "release"
	}
	if info.InstallURL == "" {
		info.InstallURL = firstInstallURL(info.InstallHint)
	}
	if info.InstallURL == "" {
		for _, e := range lang.ServerCommandsFor(langID) {
			if u := firstInstallURL(e.Install); u != "" {
				info.InstallURL = u
				break
			}
		}
	}
}

func lspToolInfo(langID string) LSPToolInfo {
	name := lsp.ServerName(langID)
	info := LSPToolInfo{
		Language:    langID,
		LanguageID:  langID,
		Name:        name,
		DisplayName: lspDisplayNameFor(langID),
		InstallCmd:  lsp.InstallCommand(langID),
	}
	entries := lang.ServerCommandsFor(langID)
	if len(entries) > 0 {
		info.InstallHint = entries[0].Install
		info.Args = entries[0].Args
	}
	// Prefer the server that is actually installed, since a language can
	// list fallback servers (for example pyright when basedpyright is absent)
	// and NewServer launches the first one found on PATH.
	for _, e := range entries {
		if p, err := lsp.LookPath(e.Command); err == nil {
			info.Installed = true
			info.Path = p
			info.Name = e.Command
			info.Args = e.Args
			break
		}
	}
	classifyInstall(&info, langID)
	return info
}

// lspServerPaths maps each installed language-server command to its path and
// version so the panel can list installed servers in milliseconds.
func lspServerPaths() map[string]string {
	out := map[string]string{}
	for _, e := range lang.ServerCatalog() {
		if _, ok := out[e.Command]; ok {
			continue
		}
		if p, err := lsp.LookPath(e.Command); err == nil {
			out[e.Command] = p
		}
	}
	return out
}

// lspDisplayNameFor is the friendly language name for a server id, using
// the embedded table first.
func lspDisplayNameFor(langID string) string {
	if l := lang.ByID(langID); l != nil && l.Name != "" {
		return l.Name
	}
	if _, l := lang.ServerFor(langID); l != nil && l.Name != "" {
		return l.Name
	}
	switch langID {
	case "go":
		return "Go"
	case "python":
		return "Python"
	case "rust":
		return "Rust"
	case "typescript":
		return "TypeScript"
	}
	return langID
}

// LSPTools reports which supported language-server binaries are installed
// on this machine, ordered with installed servers first.
func (s *Service) LSPTools() []LSPToolInfo {
	langIDs := lsp.SupportedLangs()
	out := make([]LSPToolInfo, 0, len(langIDs))
	for _, langID := range langIDs {
		out = append(out, lspToolInfo(langID))
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Installed != out[j].Installed {
			return out[i].Installed
		}
		return out[i].DisplayName < out[j].DisplayName
	})
	return out
}

// LSPToolCatalog lists every language server in the embedded table, with
// installation status, for the "语言服务" settings page.
func (s *Service) LSPToolCatalog() []LSPToolInfo {
	catalog := lang.ServerCatalog()
	paths := lspServerPaths()
	seen := map[string]bool{}
	// Prefer languages that have a server (one row per language, with its
	// preferred server first followed by fallbacks).
	var out []LSPToolInfo
	for _, id := range lang.LanguagesWithServers() {
		l := lang.ByID(id)
		entries := lang.ServerCommandsFor(id)
		if l == nil || len(entries) == 0 {
			continue
		}
		primary := entries[0]
		if seen[primary.Command] {
			continue
		}
		seen[primary.Command] = true
		info := LSPToolInfo{
			Language:    id,
			LanguageID:  id,
			Name:        primary.Command,
			DisplayName: l.Name,
			InstallHint: primary.Install,
			Args:        primary.Args,
		}
		if lsp.IsInstallCommand(primary.Install) {
			info.InstallCmd = primary.Install
		}
		for _, e := range entries {
			if p, ok := paths[e.Command]; ok {
				info.Installed = true
				info.Path = p
				info.Name = e.Command
				info.Args = e.Args
				break
			}
		}
		classifyInstall(&info, id)
		out = append(out, info)
	}
	_ = catalog
	return out
}

// LSPInstall runs the install command of the language server of lang and
// reports its new installation status. It blocks until the command ends,
// so the UI runs it from a goroutine.
func (s *Service) LSPInstall(ctx context.Context, langName string) (LSPToolInfo, error) {
	key := languageKey(langName)
	if key == "" {
		key = strings.ToLower(strings.TrimSpace(langName))
	}
	cmdLine := lsp.InstallCommand(key)
	if cmdLine == "" {
		// No package-manager command: try the built-in GitHub release
		// installer (phoxite, clangd, java-analyzer, zls, ols, elixir-ls,
		// helm_ls, lemminx).
		if _, ok := lsp.ReleaseInstallForLang(key); ok {
			_, err := lsp.InstallRelease(ctx, key)
			info := lspToolInfo(key)
			if err != nil {
				return info, err
			}
			return info, nil
		}
		info := lspToolInfo(key)
		hint := strings.TrimSpace(info.InstallHint)
		if hint == "" {
			hint = "该语言服务器需要在系统中手动安装并加入 PATH"
		}
		return info, fmt.Errorf("暂不支持自动安装 %s 的语言服务，请手动安装：%s", lspDisplayNameFor(key), hint)
	}
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "cmd.exe", "/C", cmdLine)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", cmdLine)
	}
	hideWindow(cmd)
	out, err := cmd.CombinedOutput()
	info := lspToolInfo(key)
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if len(msg) > 300 {
			msg = msg[len(msg)-300:]
		}
		if msg != "" {
			return info, fmt.Errorf("%s", msg)
		}
		return info, err
	}
	return info, nil
}

// lspToolHome expands the path of a language-server tool for display.
func lspToolHome(path string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" || path == "" {
		return path
	}
	if strings.HasPrefix(strings.ToLower(path), strings.ToLower(home)) {
		return "~" + path[len(home):]
	}
	return path
}
