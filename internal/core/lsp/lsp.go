// Package lsp is a minimal Language Server Protocol client for Orbit: it
// spawns a server (gopls) per project, speaks JSON-RPC over stdio and keeps
// the latest diagnostics for every open file. It is UI-agnostic so both the
// webview frontend and a future native frontend can drive it.
package lsp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf16"

	"orbit/internal/core"
	"orbit/internal/lang"
)

// Severity mirrors LSP DiagnosticSeverity (1=error … 4=hint).
type Severity int

const (
	Err     Severity = 1
	Warning Severity = 2
	Info    Severity = 3
	Hint    Severity = 4
)

// State is the lifecycle of a language server.
type State string

const (
	StateStarting State = "starting"
	StateRunning  State = "running"
	StateStopped  State = "stopped"
	StateError    State = "error"
)

// Diagnostic is one published problem, in Orbit's own shape.
type Diagnostic struct {
	URI      string   `json:"uri"`
	Line     int      `json:"line"`    // 1-based
	Col      int      `json:"col"`     // 1-based
	EndLine  int      `json:"endLine"` // 1-based
	EndCol   int      `json:"endCol"`  // 1-based
	Message  string   `json:"message"`
	Severity Severity `json:"severity"`
	Source   string   `json:"source,omitempty"`
}

// Location is a position in a file (1-based line/col).
type Location struct {
	Path string `json:"path"`
	Line int    `json:"line"`
	Col  int    `json:"col"`
}

// Progress is one active server-reported work item ($/progress), used for
// the bottom indexing status bar (for example Rust Analyzer's "Roots
// Scanned 93%").
type Progress struct {
	Token      string  `json:"token"`
	Title      string  `json:"title,omitempty"`
	Message    string  `json:"message,omitempty"`
	Percentage float64 `json:"percentage,omitempty"`
	HasPercent bool    `json:"hasPercent,omitempty"`
}

// ProgressHandler is optionally implemented by a Handler that also wants
// server work-done progress updates. It is called from the reader goroutine.
type ProgressHandler interface {
	OnProgress([]Progress)
}

// Hover is a hover response: markdown contents + range.
type Hover struct {
	Markdown string `json:"markdown"`
	Line     int    `json:"line"`
	Col      int    `json:"col"`
}

// CompletionItem is one completion candidate.
type CompletionItem struct {
	Label         string `json:"label"`
	Kind          int    `json:"kind"`
	Detail        string `json:"detail,omitempty"`
	Documentation string `json:"documentation,omitempty"`
	InsertText    string `json:"insertText,omitempty"`
	InsertFormat  int    `json:"insertTextFormat,omitempty"`
	FilterText    string `json:"filterText,omitempty"`
	SortText      string `json:"sortText,omitempty"`
}

// InlayHint is one inline hint shown in the editor (a parameter name or an
// inferred type). Line and Col are 1-based; Kind follows LSP (1=type,
// 2=parameter).
type InlayHint struct {
	Line         int    `json:"line"`
	Col          int    `json:"col"`
	Label        string `json:"label"`
	Kind         int    `json:"kind,omitempty"`
	PaddingLeft  bool   `json:"paddingLeft,omitempty"`
	PaddingRight bool   `json:"paddingRight,omitempty"`
}

// SignatureParameter is one parameter of a callable's signature.
type SignatureParameter struct {
	Label         string `json:"label"`
	Documentation string `json:"documentation,omitempty"`
}

// Signature is one signature help candidate.
type Signature struct {
	Label           string               `json:"label"`
	Documentation   string               `json:"documentation,omitempty"`
	Parameters      []SignatureParameter `json:"parameters,omitempty"`
	ActiveParameter int                  `json:"activeParameter"`
}

// SignatureHelp is the response to textDocument/signatureHelp.
type SignatureHelp struct {
	Signatures      []Signature `json:"signatures"`
	ActiveSignature int         `json:"activeSignature"`
	ActiveParameter int         `json:"activeParameter"`
}

// Command is an LSP command reference.
type Command struct {
	Title     string            `json:"title"`
	Command   string            `json:"command"`
	Arguments []json.RawMessage `json:"arguments,omitempty"`
}

// CodeAction is one code action offered for a position or diagnostic, with
// its workspace edit already resolved to per-file TextEdits (paths absolute).
type CodeAction struct {
	Title     string                `json:"title"`
	Kind      string                `json:"kind,omitempty"`
	Preferred bool                  `json:"preferred,omitempty"`
	Edit      map[string][]TextEdit `json:"edit,omitempty"`
	Command   *Command              `json:"command,omitempty"`
}

// WorkspaceSymbol is one symbol found by workspace/symbol.
type WorkspaceSymbol struct {
	Name      string `json:"name"`
	Kind      int    `json:"kind"`
	Container string `json:"container,omitempty"`
	Path      string `json:"path"`
	Line      int    `json:"line"`
	Col       int    `json:"col"`
}

// Server is one language-server process bound to a project root.
type Server struct {
	lang        string // "go" => gopls
	name        string // executable name, possibly overridden by settings
	root        string
	cmd         *exec.Cmd
	stdin       io.WriteCloser
	stdout      *jsonDecoder
	nextID      int64
	idMu        sync.Mutex
	writeMu     sync.Mutex
	version     string
	docMu       sync.Mutex
	docVersions map[string]int

	mu          sync.RWMutex
	state       State
	lastErr     string
	diags       map[string][]Diagnostic // uri -> latest
	pending     map[int64]chan rpcResp
	handler     Handler
	shutdown    bool
	progress    map[string]Progress
	initTimeout time.Duration
}

// Handler receives asynchronous notifications from the server. All methods
// are called from the reader goroutine, so implementers must not block.
type Handler interface {
	OnDiagnostics(uri string, diags []Diagnostic)
	OnStateChange(old, new State)
}

// ServerInfo describes a running server for status panels.
type ServerInfo struct {
	Language string `json:"language"`
	Name     string `json:"name"` // e.g. "gopls"
	Version  string `json:"version,omitempty"`
	State    State  `json:"state"`
	Error    string `json:"error,omitempty"`
}

// NewServer spawns langServer for root and performs the LSP initialize
// handshake. Non-Windows builds are supported too: gopls is cross-platform.
func NewServer(root, lang string, h Handler) (*Server, error) {
	return newServer(root, lang, "", nil, 0, h)
}

// NewServerCommand starts a language server with a user-configured command
// and arguments (Settings > Language Servers custom executable), falling
// back to the embedded server table when command is empty.
func NewServerCommand(root, lang, command string, args []string, h Handler) (*Server, error) {
	return newServer(root, lang, command, args, 0, h)
}

// NewServerCommandTimeout is NewServerCommand with an initialize timeout in
// seconds (0 keeps the default of two minutes).
func NewServerCommandTimeout(root, lang, command string, args []string, timeoutSeconds float64, h Handler) (*Server, error) {
	return newServer(root, lang, command, args, timeoutSeconds, h)
}

func newServer(root, lang, command string, args []string, timeoutSeconds float64, h Handler) (*Server, error) {
	spec, err := serverSpecFor(lang)
	if command != "" {
		spec = serverSpec{Name: command, Args: args}
	} else if err != nil {
		return nil, err
	} else if len(args) > 0 {
		spec.Args = args
	}
	execName := spec.Name
	if p, lerr := LookPath(spec.Name); lerr == nil {
		execName = p
	}
	execArgs := spec.Args
	if low := strings.ToLower(execName); strings.HasSuffix(low, ".cmd") || strings.HasSuffix(low, ".bat") {
		// Batch shims (for example the elixir-ls launcher) must run through
		// cmd.exe on Windows.
		execArgs = append([]string{"/C", execName}, execArgs...)
		execName = "cmd.exe"
	}
	cmd := exec.Command(execName, execArgs...)
	cmd.Dir = root
	cmd.Env = envWithTools()
	hideConsole(cmd)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}

	s := &Server{
		lang:        lang,
		name:        spec.Name,
		root:        root,
		cmd:         cmd,
		stdin:       stdin,
		stdout:      newJSONDecoder(stdout),
		state:       StateStarting,
		diags:       map[string][]Diagnostic{},
		pending:     map[int64]chan rpcResp{},
		docVersions: map[string]int{},
		handler:     h,
		initTimeout: time.Duration(timeoutSeconds * float64(time.Second)),
	}

	if err := cmd.Start(); err != nil {
		return nil, err
	}
	go s.readLoop()
	core.Go("lsp: stderr drain", func() { drainStderr(stderr, func(msg string) { s.setError(msg) }) })

	if err := s.initialize(); err != nil {
		_ = s.Stop()
		return nil, err
	}
	s.setState(StateRunning)
	return s, nil
}

// serverSpec describes how to launch one language server.
type serverSpec struct {
	Name    string
	Args    []string
	Install string
}

// serverSpecFor resolves the preferred installed server of a language from
// the embedded language table. Fallback servers are tried when the first
// server's executable is not on PATH.
func serverSpecFor(langID string) (serverSpec, error) {
	entries := lang.ServerCommandsFor(langID)
	if len(entries) == 0 {
		return serverSpec{}, fmt.Errorf("no language server configured for %q", langID)
	}
	for _, e := range entries {
		if _, err := LookPath(e.Command); err == nil {
			return serverSpec{Name: e.Command, Args: e.Args, Install: e.Install}, nil
		}
	}
	first := entries[0]
	hint := first.Install
	if hint == "" {
		hint = "install " + first.Command + " and make sure it is on PATH"
	}
	return serverSpec{}, fmt.Errorf("%s not found on PATH (%s)", first.Command, hint)
}

// serverCommand resolves the language server binary name of the preferred
// server entry.
func serverCommand(langID string) string {
	entries := lang.ServerCommandsFor(langID)
	if len(entries) > 0 {
		return entries[0].Command
	}
	return ""
}

// ServerName is the binary name of the language server configured for lang.
func ServerName(langID string) string { return serverCommand(langID) }

// InstallCommand is the shell command that installs the language server of
// a language. Hints that are prose rather than a runnable command yield ""
// so the UI offers manual installation instead of running prose.
func InstallCommand(langID string) string {
	entries := lang.ServerCommandsFor(langID)
	for _, e := range entries {
		if IsInstallCommand(e.Install) {
			return e.Install
		}
	}
	return ""
}

// IsInstallCommand reports whether an install hint looks like a command
// line that can be run by the shell, rather than prose instructions.
func IsInstallCommand(hint string) bool {
	h := strings.TrimSpace(hint)
	if h == "" {
		return false
	}
	lower := strings.ToLower(h)
	for _, prefix := range []string{
		"go install", "npm ", "npx ", "pip ", "pip3 ", "uv ", "cargo ", "rustup ",
		"dotnet ", "brew ", "apt ", "apt-get ", "gem ", "composer ", "opam ", "ghcup ",
		"cs ", "nix ", "winget ", "choco ", "scoop ", "mise ", "pkg ", "port ", "pacman ",
		"conda ", "mamba ", "asdf ", "volta ",
	} {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}

// SupportedLangs lists every language id that has a configured server.
func SupportedLangs() []string { return lang.LanguagesWithServers() }

// hideConsole prevents a console window flash on Windows.
func hideConsole(cmd *exec.Cmd) {
	// Implemented per-OS in exec_windows.go / exec_other.go of this package.
	hideConsoleWindow(cmd)
}

// cleanServerVersion turns the serverInfo.version reported by a language
// server into a short one-line label. gopls reports its full Go build info
// JSON here ("{\"GoVersion\":...,\"Main\":{\"Version\":...}}"), which would
// otherwise flood the status panel.
func cleanServerVersion(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return ""
	}
	if strings.HasPrefix(v, "{") {
		var bi struct {
			Version string `json:"Version"`
			Main    struct {
				Version string `json:"Version"`
				Path    string `json:"Path"`
			} `json:"Main"`
		}
		if json.Unmarshal([]byte(v), &bi) == nil {
			for _, c := range []string{bi.Main.Version, bi.Version} {
				c = strings.TrimSpace(c)
				if c != "" && c != "(devel)" && !strings.HasPrefix(c, "{") {
					return c
				}
			}
		}
		return ""
	}
	if i := strings.IndexByte(v, 10); i >= 0 {
		v = strings.TrimSpace(v[:i])
	}
	r := []rune(v)
	if len(r) > 28 {
		v = string(r[:27]) + "…"
	}
	return v
}

// initialize performs the LSP initialize / initialized handshake.
func (s *Server) initialize() error {
	caps := map[string]any{
		"workspace": map[string]any{
			"workspaceEdit": map[string]any{"documentChanges": true},
			"symbol":        map[string]any{},
		},
		"textDocument": map[string]any{
			"completion": map[string]any{
				"completionItem": map[string]any{
					"snippetSupport":       true,
					"documentationFormat":  []string{"markdown", "plaintext"},
					"insertReplaceSupport": true,
				},
			},
			"hover": map[string]any{
				"contentFormat": []string{"markdown", "plaintext"},
			},
			"signatureHelp": map[string]any{
				"signatureInformation": map[string]any{
					"documentationFormat":    []string{"markdown", "plaintext"},
					"parameterInformation":   map[string]any{"labelOffsetSupport": true},
					"activeParameterSupport": true,
				},
			},
			"publishDiagnostics": map[string]any{"relatedInformation": false},
			"codeAction": map[string]any{
				"codeActionLiteralSupport": map[string]any{
					"codeActionKind": map[string]any{"valueSet": []string{
						"quickfix", "refactor", "refactor.extract", "refactor.inline", "refactor.rewrite",
						"source", "source.organizeImports", "source.fixAll", "",
					}},
				},
				"dataSupport": true,
			},
			"inlayHint": map[string]any{},
			"diagnostic": map[string]any{
				"dynamicRegistration":    false,
				"relatedDocumentSupport": false,
			},
		},
	}
	var result json.RawMessage
	// Slow machines and cold Rust Analyzer / gopls first runs can take well
	// over 15 seconds to answer initialize; cancelling too early made some
	// servers report -32800 "server stopped". The timeout is configurable
	// (Settings > Language Servers) and defaults to two minutes.
	timeout := s.initTimeout
	if timeout <= 0 {
		timeout = 120 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	err := s.call(ctx, "initialize", map[string]any{
		"processId":        os.Getpid(),
		"rootPath":         s.root,
		"rootUri":          pathToURI(s.root),
		"clientName":       "Orbit",
		"capabilities":     caps,
		"workspaceFolders": []map[string]any{{"uri": pathToURI(s.root), "name": filepath.Base(s.root)}},
	}, &result)
	if err != nil {
		return fmt.Errorf("initialize failed: %w", err)
	}
	// Extract server version for the status panel (best effort).
	var init struct {
		ServerInfo struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"serverInfo"`
	}
	_ = json.Unmarshal(result, &init)
	s.mu.Lock()
	s.version = cleanServerVersion(init.ServerInfo.Version)
	s.mu.Unlock()

	if err := s.notify("initialized", map[string]any{}); err != nil {
		return err
	}
	// gopls keeps inlay hints disabled until its settings enable them;
	// other servers simply ignore an unknown configuration section.
	_ = s.notify("workspace/didChangeConfiguration", map[string]any{
		"settings": map[string]any{"gopls": map[string]any{
			"hints": map[string]any{
				"assignVariableTypes":    true,
				"compositeLiteralFields": true,
				"compositeLiteralTypes":  true,
				"constantValues":         true,
				"functionTypeParameters": true,
				"parameterNames":         true,
				"rangeVariableTypes":     true,
			},
		}},
	})
	return nil
}

// DidOpen tells the server a file is open in an editor.
func (s *Server) DidOpen(path, text string, languageID string) error {
	return s.notify("textDocument/didOpen", map[string]any{
		"textDocument": map[string]any{
			"uri":        pathToURI(path),
			"languageId": languageID,
			"version":    1,
			"text":       text,
		},
	})
}

// DidChange pushes new text for an open file.
func (s *Server) DidChange(path, text string) error {
	return s.notify("textDocument/didChange", map[string]any{
		"textDocument":   map[string]any{"uri": pathToURI(path), "version": s.bumpVersion(path)},
		"contentChanges": []map[string]any{{"text": text}},
	})
}

// DidClose releases a file.
func (s *Server) DidClose(path string) error {
	return s.notify("textDocument/didClose", map[string]any{
		"textDocument": map[string]any{"uri": pathToURI(path)},
	})
}

// DidSave reports a save.
func (s *Server) DidSave(path string) error {
	return s.notify("textDocument/didSave", map[string]any{
		"textDocument": map[string]any{"uri": pathToURI(path)},
	})
}

// versionSeq assigns monotonically increasing document versions.
func (s *Server) bumpVersion(path string) int {
	s.docMu.Lock()
	defer s.docMu.Unlock()
	s.docVersions[pathToURI(path)]++
	return s.docVersions[pathToURI(path)]
}

// Definition returns where the symbol at (line,col) is defined.
func (s *Server) Definition(ctx context.Context, path string, line, col int) ([]Location, error) {
	res, err := slocations(ctx, s, "textDocument/definition", path, line, col)
	return res, err
}

// References returns where the symbol at (line,col) is used.
func (s *Server) References(ctx context.Context, path string, line, col int, includeDecl bool) ([]Location, error) {
	var raw []Location
	err := s.rangeCall(ctx, "textDocument/references", map[string]any{
		"textDocument": map[string]any{"uri": pathToURI(path)},
		"position":     pos(line, col),
		"context":      map[string]any{"includeDeclaration": includeDecl},
	}, &raw)
	return raw, err
}

// Hover returns hover text at a position.
func (s *Server) Hover(ctx context.Context, path string, line, col int) (*Hover, error) {
	var raw struct {
		Contents json.RawMessage `json:"contents"`
		Range    struct {
			Start Pos `json:"start"`
		} `json:"range"`
	}
	err := s.rangeCall(ctx, "textDocument/hover", map[string]any{
		"textDocument": map[string]any{"uri": pathToURI(path)},
		"position":     pos(line, col),
	}, &raw)
	if err != nil {
		return nil, err
	}
	if len(raw.Contents) == 0 || string(raw.Contents) == "null" {
		return nil, nil
	}
	h := &Hover{Line: raw.Range.Start.Line + 1, Col: raw.Range.Start.Character + 1}
	h.Markdown = renderMarkup(raw.Contents)
	return h, nil
}

// Completion asks for completions at a position.
func (s *Server) Completion(ctx context.Context, path string, line, col int) ([]CompletionItem, error) {
	var raw struct {
		Items []rawCompletionItem `json:"items"`
	}
	// Some servers return a bare array; try object first.
	var obj json.RawMessage
	err := s.rangeCall(ctx, "textDocument/completion", map[string]any{
		"textDocument": map[string]any{"uri": pathToURI(path)},
		"position":     pos(line, col),
	}, &obj)
	if err != nil {
		return nil, err
	}
	var rawItems []rawCompletionItem
	if len(obj) > 0 && obj[0] == '[' {
		if err := json.Unmarshal(obj, &rawItems); err != nil {
			return nil, err
		}
	} else {
		if err := json.Unmarshal(obj, &raw); err != nil {
			return nil, err
		}
		rawItems = raw.Items
	}
	out := make([]CompletionItem, 0, len(rawItems))
	for _, it := range rawItems {
		out = append(out, CompletionItem{
			Label:         it.Label,
			Kind:          it.Kind,
			Detail:        it.Detail,
			Documentation: unpackDocumentation(it.Documentation),
			InsertText:    it.InsertText,
			InsertFormat:  it.InsertFormat,
			FilterText:    it.FilterText,
			SortText:      it.SortText,
		})
	}
	return out, nil
}

// rawCompletionItem mirrors the wire shape of an LSP CompletionItem.
type rawCompletionItem struct {
	Label         string          `json:"label"`
	Kind          int             `json:"kind"`
	Detail        string          `json:"detail"`
	Documentation json.RawMessage `json:"documentation"`
	InsertText    string          `json:"insertText"`
	InsertFormat  int             `json:"insertTextFormat"`
	FilterText    string          `json:"filterText"`
	SortText      string          `json:"sortText"`
}

// InlayHints asks for inline hints in the given 1-based range.
func (s *Server) InlayHints(ctx context.Context, path string, startLine, startCol, endLine, endCol int) ([]InlayHint, error) {
	var raw []struct {
		Position     Pos             `json:"position"`
		Label        json.RawMessage `json:"label"`
		Kind         int             `json:"kind"`
		PaddingLeft  bool            `json:"paddingLeft"`
		PaddingRight bool            `json:"paddingRight"`
	}
	err := s.call(ctx, "textDocument/inlayHint", map[string]any{
		"textDocument": map[string]any{"uri": pathToURI(path)},
		"range": map[string]any{
			"start": pos(startLine, startCol),
			"end":   pos(endLine, endCol),
		},
	}, &raw)
	if err != nil {
		return nil, err
	}
	out := make([]InlayHint, 0, len(raw))
	for _, h := range raw {
		label := unpackLabel(h.Label, "")
		if label == "" {
			continue
		}
		out = append(out, InlayHint{
			Line: h.Position.Line + 1, Col: h.Position.Character + 1,
			Label: label, Kind: h.Kind, PaddingLeft: h.PaddingLeft, PaddingRight: h.PaddingRight,
		})
	}
	return out, nil
}

// unpackLabel decodes an LSP label that may be a string or a list of
// InlayHintLabelPart objects.
func unpackLabel(raw json.RawMessage, sig string) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var str string
	if json.Unmarshal(raw, &str) == nil {
		return str
	}
	var parts []struct {
		Value string `json:"value"`
	}
	if json.Unmarshal(raw, &parts) == nil {
		var b strings.Builder
		for _, p := range parts {
			b.WriteString(p.Value)
		}
		return b.String()
	}
	var pair []int
	if sig != "" && json.Unmarshal(raw, &pair) == nil && len(pair) == 2 {
		return sliceUTF16(sig, pair[0], pair[1])
	}
	return ""
}

// unpackDocumentation decodes a MarkupContent/string documentation value.
func unpackDocumentation(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var str string
	if json.Unmarshal(raw, &str) == nil {
		return str
	}
	return renderMarkup(raw)
}

// sliceUTF16 cuts s from the start to end UTF-16 code units (LSP label
// offsets).
func sliceUTF16(s string, start, end int) string {
	if start < 0 {
		start = 0
	}
	if end < start {
		end = start
	}
	var b strings.Builder
	u := 0
	for _, r := range s {
		n := utf16.RuneLen(r)
		if n < 1 {
			n = 1
		}
		if u >= end {
			break
		}
		if u >= start {
			b.WriteRune(r)
		}
		u += n
	}
	return b.String()
}

// SignatureHelp returns the signatures of the call at a position.
func (s *Server) SignatureHelp(ctx context.Context, path string, line, col int) (*SignatureHelp, error) {
	type rawParam struct {
		Label         json.RawMessage `json:"label"`
		Documentation json.RawMessage `json:"documentation"`
	}
	type rawSig struct {
		Label           string          `json:"label"`
		Documentation   json.RawMessage `json:"documentation"`
		Parameters      []rawParam      `json:"parameters"`
		ActiveParameter *int            `json:"activeParameter"`
	}
	var raw *struct {
		Signatures      []rawSig `json:"signatures"`
		ActiveSignature int      `json:"activeSignature"`
		ActiveParameter int      `json:"activeParameter"`
	}
	err := s.rangeCall(ctx, "textDocument/signatureHelp", map[string]any{
		"textDocument": map[string]any{"uri": pathToURI(path)},
		"position":     pos(line, col),
	}, &raw)
	if err != nil {
		return nil, err
	}
	if raw == nil || len(raw.Signatures) == 0 {
		return nil, nil
	}
	out := &SignatureHelp{
		Signatures:      make([]Signature, 0, len(raw.Signatures)),
		ActiveSignature: raw.ActiveSignature,
		ActiveParameter: raw.ActiveParameter,
	}
	if out.ActiveSignature < 0 || out.ActiveSignature >= len(raw.Signatures) {
		out.ActiveSignature = 0
	}
	for i, rs := range raw.Signatures {
		sig := Signature{
			Label:           rs.Label,
			Documentation:   unpackDocumentation(rs.Documentation),
			Parameters:      make([]SignatureParameter, 0, len(rs.Parameters)),
			ActiveParameter: -1,
		}
		for _, rp := range rs.Parameters {
			sig.Parameters = append(sig.Parameters, SignatureParameter{
				Label:         unpackLabel(rp.Label, rs.Label),
				Documentation: unpackDocumentation(rp.Documentation),
			})
		}
		if i == out.ActiveSignature && rs.ActiveParameter != nil {
			_ = rs.ActiveParameter
		}
		out.Signatures = append(out.Signatures, sig)
	}
	if rs := raw.Signatures[out.ActiveSignature]; rs.ActiveParameter != nil {
		out.ActiveParameter = *rs.ActiveParameter
	}
	if out.ActiveParameter < 0 {
		out.ActiveParameter = 0
	}
	return out, nil
}

// rawTextEdit is the wire form of a TextEdit.
type rawTextEdit struct {
	Range struct {
		Start Pos `json:"start"`
		End   Pos `json:"end"`
	} `json:"range"`
	NewText string `json:"newText"`
}

func convertTextEdits(list []rawTextEdit) []TextEdit {
	out := make([]TextEdit, 0, len(list))
	for _, r := range list {
		out = append(out, TextEdit{
			Line: r.Range.Start.Line + 1, Col: r.Range.Start.Character + 1,
			EndLine: r.Range.End.Line + 1, EndCol: r.Range.End.Character + 1,
			NewText: r.NewText,
		})
	}
	return out
}

// decodeWorkspaceEdit converts changes/documentChanges into absolute-path
// TextEdits.
func decodeWorkspaceEdit(raw json.RawMessage) map[string][]TextEdit {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var w struct {
		Changes         map[string][]rawTextEdit `json:"changes"`
		DocumentChanges []struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
			Edits []rawTextEdit `json:"edits"`
		} `json:"documentChanges"`
	}
	if json.Unmarshal(raw, &w) != nil {
		return nil
	}
	out := map[string][]TextEdit{}
	for uri, list := range w.Changes {
		p := uriToPath(uri)
		if p == "" {
			continue
		}
		out[p] = append(out[p], convertTextEdits(list)...)
	}
	for _, dc := range w.DocumentChanges {
		if dc.TextDocument.URI == "" || len(dc.Edits) == 0 {
			continue
		}
		p := uriToPath(dc.TextDocument.URI)
		if p == "" {
			continue
		}
		out[p] = append(out[p], convertTextEdits(dc.Edits)...)
	}
	return out
}

// CodeActions asks for code actions at a position, passing the diagnostics
// of its line as context so quick fixes can match.
func (s *Server) CodeActions(ctx context.Context, path string, line, col int) ([]CodeAction, error) {
	diags := s.Diagnostics(path)
	wireDiags := make([]map[string]any, 0, len(diags))
	for _, d := range diags {
		if d.Line > line || line > d.EndLine {
			continue
		}
		wireDiags = append(wireDiags, map[string]any{
			"range": map[string]any{
				"start": map[string]any{"line": d.Line - 1, "character": d.Col - 1},
				"end":   map[string]any{"line": d.EndLine - 1, "character": d.EndCol - 1},
			},
			"severity": int(d.Severity), "source": d.Source, "message": d.Message,
		})
	}
	var raw json.RawMessage
	err := s.call(ctx, "textDocument/codeAction", map[string]any{
		"textDocument": map[string]any{"uri": pathToURI(path)},
		"range": map[string]any{
			"start": pos(line, col),
			"end":   pos(line, col),
		},
		"context": map[string]any{"diagnostics": wireDiags},
	}, &raw)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var items []json.RawMessage
	if json.Unmarshal(raw, &items) != nil {
		return nil, nil
	}
	out := make([]CodeAction, 0, len(items))
	for _, it := range items {
		if act, ok := s.decodeCodeAction(ctx, it); ok {
			out = append(out, act)
		}
	}
	return out, nil
}

// decodeCodeAction decodes one codeAction item, resolving it through
// codeAction/resolve when it carries data but no edit or command yet.
func (s *Server) decodeCodeAction(ctx context.Context, raw json.RawMessage) (CodeAction, bool) {
	var m struct {
		Title     string          `json:"title"`
		Kind      string          `json:"kind"`
		Preferred bool            `json:"preferred"`
		Edit      json.RawMessage `json:"edit"`
		Command   json.RawMessage `json:"command"`
		Data      json.RawMessage `json:"data"`
		Disabled  json.RawMessage `json:"disabled"`
	}
	if json.Unmarshal(raw, &m) != nil {
		return CodeAction{}, false
	}
	if len(m.Disabled) > 0 && string(m.Disabled) != "null" {
		return CodeAction{}, false
	}
	act := CodeAction{Title: m.Title, Kind: m.Kind, Preferred: m.Preferred}
	if len(m.Edit) > 0 && string(m.Edit) != "null" {
		act.Edit = decodeWorkspaceEdit(m.Edit)
	}
	if len(m.Command) > 0 && string(m.Command) != "null" {
		if m.Command[0] == '"' {
			var name string
			var args []json.RawMessage
			if json.Unmarshal(m.Command, &name) == nil {
				var extra struct {
					Arguments []json.RawMessage `json:"arguments"`
				}
				_ = json.Unmarshal(raw, &extra)
				args = extra.Arguments
				act.Command = &Command{Title: m.Title, Command: name, Arguments: args}
			}
		} else {
			var cmd Command
			if json.Unmarshal(m.Command, &cmd) == nil && cmd.Command != "" {
				if cmd.Title == "" {
					cmd.Title = m.Title
				}
				act.Command = &cmd
			}
		}
	}
	if act.Edit == nil && act.Command == nil && len(m.Data) > 0 && string(m.Data) != "null" {
		var resolved json.RawMessage
		if s.call(ctx, "codeAction/resolve", json.RawMessage(raw), &resolved) == nil && len(resolved) > 0 {
			if a2, ok := s.decodeCodeAction(ctx, resolved); ok {
				return a2, true
			}
		}
	}
	if act.Title == "" || (len(act.Edit) == 0 && act.Command == nil) {
		return CodeAction{}, false
	}
	return act, true
}

// ExecuteCommand runs a workspace command (textDocument/codeAction command).
func (s *Server) ExecuteCommand(ctx context.Context, command string, args []json.RawMessage) error {
	params := map[string]any{"command": command}
	if len(args) > 0 {
		params["arguments"] = args
	}
	var raw json.RawMessage
	return s.call(ctx, "workspace/executeCommand", params, &raw)
}

// WorkspaceSymbols searches the workspace for symbols matching query.
func (s *Server) WorkspaceSymbols(ctx context.Context, query string) ([]WorkspaceSymbol, error) {
	var raw json.RawMessage
	if err := s.call(ctx, "workspace/symbol", map[string]any{"query": query}, &raw); err != nil {
		return nil, err
	}
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var items []struct {
		Name          string `json:"name"`
		Kind          int    `json:"kind"`
		ContainerName string `json:"containerName"`
		Location      struct {
			URI       string `json:"uri"`
			TargetURI string `json:"targetUri"`
			Range     struct {
				Start Pos `json:"start"`
			} `json:"range"`
			TargetRange struct {
				Start Pos `json:"start"`
			} `json:"targetRange"`
			TargetSelectionRange struct {
				Start Pos `json:"start"`
			} `json:"targetSelectionRange"`
		} `json:"location"`
	}
	if json.Unmarshal(raw, &items) != nil {
		return nil, nil
	}
	out := make([]WorkspaceSymbol, 0, len(items))
	for _, it := range items {
		uri := it.Location.URI
		if uri == "" {
			uri = it.Location.TargetURI
		}
		if uri == "" {
			continue
		}
		path := uriToPath(uri)
		if path == "" {
			continue
		}
		p := it.Location.Range.Start
		if p.Line == 0 && p.Character == 0 {
			p = it.Location.TargetSelectionRange.Start
			if p.Line == 0 && p.Character == 0 {
				p = it.Location.TargetRange.Start
			}
		}
		out = append(out, WorkspaceSymbol{
			Name: it.Name, Kind: it.Kind, Container: it.ContainerName,
			Path: path, Line: p.Line + 1, Col: p.Character + 1,
		})
	}
	return out, nil
}

// Rename renames the symbol at a position across the workspace. It returns
// the edits grouped by file path for the frontend to apply.
func (s *Server) Rename(ctx context.Context, path string, line, col int, newName string) (map[string][]TextEdit, error) {
	type rawEdit struct {
		Range struct {
			Start Pos `json:"start"`
			End   Pos `json:"end"`
		} `json:"range"`
		NewText string `json:"newText"`
	}
	var raw struct {
		Changes         map[string][]rawEdit `json:"changes"`
		DocumentChanges []struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
			Edits []rawEdit `json:"edits"`
		} `json:"documentChanges"`
	}
	err := s.rangeCall(ctx, "textDocument/rename", map[string]any{
		"textDocument": map[string]any{"uri": pathToURI(path)},
		"position":     pos(line, col),
		"newName":      newName,
	}, &raw)
	if err != nil {
		return nil, err
	}
	conv := func(list []rawEdit) []TextEdit {
		out := make([]TextEdit, 0, len(list))
		for _, r := range list {
			out = append(out, TextEdit{
				Line:    r.Range.Start.Line + 1,
				Col:     r.Range.Start.Character + 1,
				EndLine: r.Range.End.Line + 1,
				EndCol:  r.Range.End.Character + 1,
				NewText: r.NewText,
			})
		}
		return out
	}
	out := map[string][]TextEdit{}
	for uri, edits := range raw.Changes {
		out[uriToPath(uri)] = conv(edits)
	}
	for _, dc := range raw.DocumentChanges {
		if dc.TextDocument.URI == "" || len(dc.Edits) == 0 {
			continue
		}
		out[uriToPath(dc.TextDocument.URI)] = conv(dc.Edits)
	}
	return out, nil
}

// TextEdit is one replacement inside a file.
type TextEdit struct {
	Line    int    `json:"line"`
	Col     int    `json:"col"`
	EndLine int    `json:"endLine"`
	EndCol  int    `json:"endCol"`
	NewText string `json:"newText"`
}

// Formatting runs the server's document formatter (gofmt via gopls).
func (s *Server) Formatting(ctx context.Context, path string) ([]TextEdit, error) {
	var raw []struct {
		Range struct {
			Start Pos `json:"start"`
			End   Pos `json:"end"`
		} `json:"range"`
		NewText string `json:"newText"`
	}
	err := s.rangeCall(ctx, "textDocument/formatting", map[string]any{
		"textDocument": map[string]any{"uri": pathToURI(path)},
		"options":      map[string]any{"tabSize": 4, "insertSpaces": false},
	}, &raw)
	if err != nil {
		return nil, err
	}
	out := make([]TextEdit, 0, len(raw))
	for _, r := range raw {
		out = append(out, TextEdit{
			Line:    r.Range.Start.Line + 1,
			Col:     r.Range.Start.Character + 1,
			EndLine: r.Range.End.Line + 1,
			EndCol:  r.Range.End.Character + 1,
			NewText: r.NewText,
		})
	}
	return out, nil
}

// Symbol is one outline entry of a document.
type Symbol struct {
	Name     string   `json:"name"`
	Kind     int      `json:"kind"`
	Line     int      `json:"line"`
	Col      int      `json:"col"`
	Children []Symbol `json:"children,omitempty"`
}

// DocumentSymbol returns the outline of a file.
func (s *Server) DocumentSymbols(ctx context.Context, path string) ([]Symbol, error) {
	var raw []lspSymbol
	err := s.rangeCall(ctx, "textDocument/documentSymbol", map[string]any{
		"textDocument": map[string]any{"uri": pathToURI(path)},
	}, &raw)
	if err != nil {
		return nil, err
	}
	return convertSymbols(raw), nil
}

// Diagnostics returns the latest diagnostics for a file (empty if none).
func (s *Server) Diagnostics(path string) []Diagnostic {
	s.mu.RLock()
	defer s.mu.RUnlock()
	uri := pathToURI(path)
	out := append([]Diagnostic(nil), s.diags[uri]...)
	return out
}

// AllDiagnostics returns a copy of every stored diagnostic keyed by path.
func (s *Server) AllDiagnostics() map[string][]Diagnostic {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string][]Diagnostic, len(s.diags))
	for uri, list := range s.diags {
		out[uriToPath(uri)] = append([]Diagnostic(nil), list...)
	}
	return out
}

// Info returns the current server status for the language-service panel.
func (s *Server) Info() ServerInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	name := s.name
	if name == "" {
		name = serverCommand(s.lang)
	}
	return ServerInfo{
		Language: s.lang,
		Name:     name,
		Version:  s.version,
		State:    s.state,
		Error:    s.lastErr,
	}
}

// Stop shuts the server down politely (shutdown -> exit -> kill).
func (s *Server) Stop() error {
	s.mu.Lock()
	if s.shutdown {
		s.mu.Unlock()
		return nil
	}
	s.shutdown = true
	s.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = s.call(ctx, "shutdown", nil, nil)
	_ = s.notify("exit", nil)

	done := make(chan struct{})
	core.Go("lsp: process wait", func() { _ = s.cmd.Wait(); close(done) })
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		_ = s.cmd.Process.Kill()
	}
	s.setState(StateStopped)
	return nil
}

// ---- JSON-RPC plumbing ----

type rpcResp struct {
	Result json.RawMessage `json:"result"`
	Error  *rpcError       `json:"error"`
	ID     int64           `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}
type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *rpcError) err() error {
	if e == nil {
		return nil
	}
	return fmt.Errorf("lsp %d: %s", e.Code, e.Message)
}

func (s *Server) nextReqID() int64 {
	s.idMu.Lock()
	defer s.idMu.Unlock()
	s.nextID++
	return s.nextID
}

// call sends a request and waits for its response.
func (s *Server) call(ctx context.Context, method string, params any, result any) error {
	id := s.nextReqID()
	ch := make(chan rpcResp, 1)
	// Register the waiter before writing: a fast server can answer before
	// writeMessage returns, and a response that arrives before the pending
	// entry exists was dropped, leaving initialize to time out with
	// "-32800 server stopped".
	s.mu.Lock()
	if s.pending == nil {
		s.pending = map[int64]chan rpcResp{}
	}
	s.pending[id] = ch
	s.mu.Unlock()
	cleanup := func() {
		s.mu.Lock()
		delete(s.pending, id)
		s.mu.Unlock()
	}
	if err := s.writeMessage("request", id, method, params); err != nil {
		cleanup()
		return err
	}
	defer cleanup()
	select {
	case resp := <-ch:
		if err := resp.Error.err(); err != nil {
			return err
		}
		if result != nil && len(resp.Result) > 0 {
			return json.Unmarshal(resp.Result, result)
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// notify sends a notification (no response expected).
func (s *Server) notify(method string, params any) error {
	return s.writeMessage("notification", 0, method, params)
}

// writeMessage frames and writes a JSON-RPC message over stdin.
func (s *Server) writeMessage(kind string, id int64, method string, params any) error {
	msg := map[string]any{"jsonrpc": "2.0", "method": method}
	if params != nil {
		msg["params"] = params
	}
	if kind == "request" {
		msg["id"] = id
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err = fmt.Fprintf(s.stdin, "Content-Length: %d\r\n\r\n%s", len(data), data)
	return err
}

// readLoop parses server frames and dispatches responses / notifications.
func (s *Server) readLoop() {
	defer func() {
		if r := recover(); r != nil {
			core.LogPanic("lsp: read loop", r)
		}
	}()
	for {
		data, err := s.stdout.nextFrame()
		if err != nil {
			if !s.isStopped() && !errors.Is(err, io.EOF) {
				s.setError(err.Error())
			}
			s.failPending(errors.Is(err, io.EOF))
			return
		}
		var msg rpcResp
		if err := json.Unmarshal(data, &msg); err != nil {
			continue
		}
		if msg.ID != 0 {
			s.mu.Lock()
			ch, ok := s.pending[msg.ID]
			if ok {
				ch <- msg
				delete(s.pending, msg.ID)
			}
			s.mu.Unlock()
			if !ok && msg.Method != "" {
				// Server-initiated request (workspace/configuration,
				// window/workDoneProgress/create, client/registerCapability,
				// ...). Ignoring these blocks some servers during startup.
				s.answerServerRequest(msg.ID, msg.Method, msg.Params)
			}
			continue
		}
		s.dispatch(msg.Method, msg.Params)
	}
}

// answerServerRequest replies to a request the server sent to the client.
func (s *Server) answerServerRequest(id int64, method string, params json.RawMessage) {
	var result any
	switch method {
	case "workspace/configuration":
		var p struct {
			Items []json.RawMessage `json:"items"`
		}
		_ = json.Unmarshal(params, &p)
		if len(p.Items) == 0 {
			result = []any{}
		} else {
			arr := make([]any, len(p.Items))
			for i := range arr {
				arr[i] = map[string]any{}
			}
			result = arr
		}
	case "workspace/workspaceFolders":
		if s.root != "" {
			result = []map[string]any{{"uri": pathToURI(s.root), "name": filepath.Base(s.root)}}
		} else {
			result = []any{}
		}
	case "workspace/applyEdit":
		result = map[string]any{"applied": false}
	case "window/showMessageRequest":
		result = nil
	default:
		result = nil
	}
	data, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "result": result})
	if err != nil {
		return
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, _ = fmt.Fprintf(s.stdin, "Content-Length: %d\r\n\r\n%s", len(data), data)
}

// failPending releases every waiting caller when the stream dies.
func (s *Server) failPending(normalEOF bool) {
	s.mu.Lock()
	pending := s.pending
	s.pending = map[int64]chan rpcResp{}
	detail := s.lastErr
	progress := s.progress
	s.progress = map[string]Progress{}
	s.mu.Unlock()
	msg := "server stopped"
	if !normalEOF {
		msg = "server stream error"
	}
	if detail != "" {
		msg += ": " + detail
	}
	for _, ch := range pending {
		ch <- rpcResp{Error: &rpcError{Code: -32800, Message: msg}}
	}
	if len(progress) > 0 {
		s.notifyProgress(nil)
	}
}

// notifyProgress sends the active progress list to a ProgressHandler.
func (s *Server) notifyProgress(list []Progress) {
	if h, ok := s.handler.(ProgressHandler); ok {
		defer func() {
			if r := recover(); r != nil {
				core.LogPanic("lsp: progress handler", r)
			}
		}()
		h.OnProgress(list)
	}
}

// dispatch handles server-initiated notifications.
func (s *Server) dispatch(method string, params json.RawMessage) {
	switch method {
	case "textDocument/publishDiagnostics":
		var p struct {
			URI         string    `json:"uri"`
			Diagnostics []rawDiag `json:"diagnostics"`
		}
		if json.Unmarshal(params, &p) != nil {
			return
		}
		list := make([]Diagnostic, 0, len(p.Diagnostics))
		for _, d := range p.Diagnostics {
			list = append(list, Diagnostic{
				URI:      p.URI,
				Line:     d.Range.Start.Line + 1,
				Col:      d.Range.Start.Character + 1,
				EndLine:  d.Range.End.Line + 1,
				EndCol:   d.Range.End.Character + 1,
				Message:  d.Message,
				Severity: sevOr(d.Severity, Info),
				Source:   d.Source,
			})
		}
		s.mu.Lock()
		s.diags[p.URI] = list
		s.mu.Unlock()
		if s.handler != nil {
			defer func() {
				if r := recover(); r != nil {
					core.LogPanic("lsp: diagnostics handler", r)
				}
			}()
			s.handler.OnDiagnostics(p.URI, list)
		}
	case "window/showMessage":
		// surfaced as state error text, best effort
		var p struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(params, &p) == nil && p.Message != "" {
			s.setError(p.Message)
		}
	case "$/progress":
		var p struct {
			Token json.RawMessage `json:"token"`
			Value struct {
				Kind       string   `json:"kind"`
				Title      string   `json:"title"`
				Message    string   `json:"message"`
				Percentage *float64 `json:"percentage"`
			} `json:"value"`
		}
		if json.Unmarshal(params, &p) != nil {
			return
		}
		token := strings.Trim(strings.TrimSpace(string(p.Token)), `"`)
		if token == "" {
			return
		}
		s.mu.Lock()
		if s.progress == nil {
			s.progress = map[string]Progress{}
		}
		switch p.Value.Kind {
		case "begin":
			pr := Progress{Token: token, Title: p.Value.Title, Message: p.Value.Message}
			if p.Value.Percentage != nil {
				pr.Percentage, pr.HasPercent = *p.Value.Percentage, true
			}
			s.progress[token] = pr
		case "report":
			pr, ok := s.progress[token]
			if !ok {
				pr = Progress{Token: token, Title: p.Value.Title}
			}
			if p.Value.Title != "" {
				pr.Title = p.Value.Title
			}
			if p.Value.Message != "" {
				pr.Message = p.Value.Message
			}
			if p.Value.Percentage != nil {
				pr.Percentage, pr.HasPercent = *p.Value.Percentage, true
			}
			s.progress[token] = pr
		case "end":
			delete(s.progress, token)
		}
		list := make([]Progress, 0, len(s.progress))
		for _, pr := range s.progress {
			list = append(list, pr)
		}
		s.mu.Unlock()
		sort.Slice(list, func(i, j int) bool { return list[i].Title+list[i].Token < list[j].Title+list[j].Token })
		s.notifyProgress(list)
	}
}

func sevOr(v Severity, def Severity) Severity {
	if v == 0 {
		return def
	}
	return v
}

// drainStderr consumes the server's stderr so it cannot block; gopls logs
// there. The last non-empty line is surfaced as the error string.
func drainStderr(r io.Reader, onError func(string)) {
	buf := make([]byte, 16*1024)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			if line := strings.TrimSpace(string(buf[:n])); line != "" {
				onError(lastLine(line))
			}
		}
		if err != nil {
			return
		}
	}
}

func lastLine(s string) string {
	if i := strings.LastIndexByte(s, '\n'); i >= 0 {
		return strings.TrimSpace(s[i+1:])
	}
	return s
}

func (s *Server) setState(n State) {
	s.mu.Lock()
	old := s.state
	s.state = n
	s.mu.Unlock()
	if s.handler != nil && old != n {
		defer func() {
			if r := recover(); r != nil {
				core.LogPanic("lsp: state handler", r)
			}
		}()
		s.handler.OnStateChange(old, n)
	}
}

func (s *Server) setError(msg string) {
	s.mu.Lock()
	s.lastErr = msg
	s.mu.Unlock()
}

func (s *Server) isStopped() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.shutdown || s.state == StateStopped
}

// pos converts 1-based editor coords to 0-based LSP.
func pos(line, col int) Pos { return Pos{Line: line - 1, Character: col - 1} }

// Pos is an LSP text position (0-based).
type Pos struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

// rawDiag is the wire form of a diagnostic.
type rawDiag struct {
	Range struct {
		Start Pos `json:"start"`
		End   Pos `json:"end"`
	} `json:"range"`
	Message  string   `json:"message"`
	Severity Severity `json:"severity"`
	Source   string   `json:"source"`
}

// rangeCall is a request whose params are {textDocument, position, ...}.
func (s *Server) rangeCall(ctx context.Context, method string, params map[string]any, result any) error {
	return s.call(ctx, method, params, result)
}

// slocations handles definition-type requests that may return a single
// location, a list, or null.
func slocations(ctx context.Context, s *Server, method string, path string, line, col int) ([]Location, error) {
	var raw json.RawMessage
	err := s.call(ctx, method, map[string]any{
		"textDocument": map[string]any{"uri": pathToURI(path)},
		"position":     pos(line, col),
	}, &raw)
	if err != nil || len(raw) == 0 || string(raw) == "null" {
		return nil, err
	}
	if raw[0] == '[' {
		var ls []wireLoc
		if err := json.Unmarshal(raw, &ls); err != nil {
			return nil, err
		}
		out := make([]Location, 0, len(ls))
		for _, l := range ls {
			out = append(out, l.toLocation())
		}
		return out, nil
	}
	var l wireLoc
	if err := json.Unmarshal(raw, &l); err != nil {
		return nil, err
	}
	return []Location{l.toLocation()}, nil
}

// wireLoc is the wire form of a Location.
type wireLoc struct {
	URI   string `json:"uri"`
	Range struct {
		Start Pos `json:"start"`
	} `json:"range"`
}

func (l wireLoc) toLocation() Location {
	return Location{Path: uriToPath(l.URI), Line: l.Range.Start.Line + 1, Col: l.Range.Start.Character + 1}
}

// lspSymbol is the wire form of DocumentSymbol (flat variant handled too).
type lspSymbol struct {
	Name  string `json:"name"`
	Kind  int    `json:"kind"`
	Range struct {
		Start Pos `json:"start"`
	} `json:"range"`
	SelectionRange struct {
		Start Pos `json:"start"`
	} `json:"selectionRange"`
	Children []lspSymbol `json:"children"`
}

func convertSymbols(in []lspSymbol) []Symbol {
	out := make([]Symbol, 0, len(in))
	for _, s := range in {
		line, col := s.SelectionRange.Start.Line+1, s.SelectionRange.Start.Character+1
		if line < 1 {
			line, col = s.Range.Start.Line+1, s.Range.Start.Character+1
		}
		out = append(out, Symbol{
			Name: s.Name, Kind: s.Kind, Line: line, Col: col,
			Children: convertSymbols(s.Children),
		})
	}
	return out
}

// renderMarkup extracts markdown/plain text from a Hover contents value,
// which may be MarkedString, MarkedString[], or MarkupContent.
func renderMarkup(raw json.RawMessage) string {
	var markup struct {
		Kind  string `json:"kind"`
		Value string `json:"value"`
	}
	if err := json.Unmarshal(raw, &markup); err == nil && markup.Value != "" {
		return markup.Value
	}
	var one struct {
		Value string `json:"value"`
	}
	if err := json.Unmarshal(raw, &one); err == nil && one.Value != "" {
		return one.Value
	}
	var many []struct {
		Value string `json:"value"`
	}
	if err := json.Unmarshal(raw, &many); err == nil {
		parts := make([]string, 0, len(many))
		for _, m := range many {
			if m.Value != "" {
				parts = append(parts, m.Value)
			}
		}
		return strings.Join(parts, "\n\n")
	}
	return ""
}

// pathToURI converts a filesystem path to a file:// URI. On Windows it
// expands 8.3 short names (ADMINI~1) to long paths first, because gopls
// rejects workspace folders whose spelling differs from the OS report.
func pathToURI(path string) string {
	path = expandShortPath(path)
	path = filepath.ToSlash(filepath.Clean(path))
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return "file://" + path
}

// uriToPath converts a file:// URI back to a filesystem path.
func uriToPath(uri string) string {
	p := strings.TrimPrefix(uri, "file://")
	p = strings.TrimPrefix(p, "/")
	if runtime.GOOS == "windows" {
		p = strings.ReplaceAll(p, "/", "\\")
	}
	return p
}

// URIToPath is the exported form of uriToPath for service layers.
func URIToPath(uri string) string { return uriToPath(uri) }
