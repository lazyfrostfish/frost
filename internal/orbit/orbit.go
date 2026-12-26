// Package orbit is the backend of the Orbit IDE: it exposes the workspace,
// files, git, search, diagnostics and command-runner services to the
// TypeScript frontend through mygo bindings.
package orbit

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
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

	"github.com/egoist/mygo"

	"orbit/internal/core"
	"orbit/internal/core/lsp"
	"orbit/internal/lang"
	"orbit/internal/textenc"
)

// Recent is one entry of the welcome screen's recent-project list.
type Recent struct {
	Path       string `json:"path"`
	Name       string `json:"name"`
	LastOpened string `json:"lastOpened"`
}

// Project is the currently open project.
type Project struct {
	Root    string   `json:"root"`
	Name    string   `json:"name"`
	Branch  string   `json:"branch"`
	IsGit   bool     `json:"isGit"`
	Changed []string `json:"changed"`
}

// TreeEntry is one file or directory in the project tree.
type TreeEntry struct {
	Name     string      `json:"name"`
	Path     string      `json:"path"`
	Rel      string      `json:"rel"`
	Dir      bool        `json:"dir"`
	Children []TreeEntry `json:"children,omitempty"`
}

// State is everything the frontend needs to render the shell.
type State struct {
	Project  *Project    `json:"project"`
	Tree     []TreeEntry `json:"tree"`
	Recent   []Recent    `json:"recent"`
	Home     string      `json:"home"`
	Version  string      `json:"version"`
	Platform string      `json:"platform"`
}

// FileInfo is an opened text file.
type FileInfo struct {
	Path  string `json:"path"`
	Rel   string `json:"rel"`
	Name  string `json:"name"`
	Lang  string `json:"lang"`
	Text  string `json:"text"`
	Lines int    `json:"lines"`
	// Encoding is the detected file encoding used to decode Text and restore
	// it on save (UTF-8, UTF-8 with BOM, UTF-16 LE/BE, GBK, ...).
	Encoding string `json:"encoding,omitempty"`
	// Large marks files opened in read-only, unhighlighted mode so that a
	// 100 MB log or SQL dump still opens within the Phase 0 budget.
	Large bool `json:"large,omitempty"`
}

const (
	// LargeFileThreshold is the size beyond which files open read-only and
	// skip syntax highlighting, LSP sync and git gutter computation.
	LargeFileThreshold = 8 << 20
	// MaxFileBytes is the hard cap for opening a text file in the editor.
	MaxFileBytes = 128 << 20
)

// IssueInfo is one diagnostic.
type IssueInfo struct {
	Path     string `json:"path"`
	Rel      string `json:"rel"`
	Line     int    `json:"line"`
	Col      int    `json:"col"`
	Message  string `json:"message"`
	Severity string `json:"severity"`
}

// GitFile is one changed file of the working tree.
type GitFile struct {
	Path   string `json:"path"`
	Rel    string `json:"rel"`
	Status string `json:"status"`
}

// GitInfo is the source-control widget state.
type GitInfo struct {
	IsGit   bool      `json:"isGit"`
	Branch  string    `json:"branch"`
	Changed []GitFile `json:"changed"`
}

// SearchHit is one full-text search match.
type SearchHit struct {
	Path       string `json:"path"`
	Rel        string `json:"rel"`
	Line       int    `json:"line"`
	Col        int    `json:"col"`
	Text       string `json:"text"`
	MatchStart int    `json:"matchStart"`
	MatchEnd   int    `json:"matchEnd"`
}

// RunLine is one line of command output streamed to the Run/Terminal panels.
type RunLine struct {
	Stream string `json:"stream"`
	Text   string `json:"text"`
}

// OpenedFile is returned by PickFile: the chosen file and its directory.
type OpenedFile struct {
	Path string `json:"path"`
	Dir  string `json:"dir"`
}

// Service is the bound "Orbit" service.
type Service struct {
	mu      sync.RWMutex
	root    string
	recent  []Recent
	recPath string
	home    string

	cacheMu          sync.Mutex
	cacheRoot        string
	cacheGen         uint64
	treeCache        []TreeEntry
	treeValid        bool
	gitStatusCache   core.GitStatus
	gitStatusValid   bool
	gitDetailedCache GitDetailed
	gitDetailedValid bool
	headFiles        map[string]headFileCacheEntry

	lsp *lspManager

	lspDiagMu sync.RWMutex
	lspDiagFn func(lang, path string)

	lspProgressMu sync.RWMutex
	lspProgress   map[string][]lsp.Progress
	lspProgressFn func()

	termMu sync.Mutex
	terms  map[string]*core.PTY
}

// New creates the service and loads the recent-project list.
func New() *Service {
	s := &Service{home: resolveExistingHome()}
	s.lsp = newLSPManager()
	s.lsp.svc = s
	if dir, err := mygo.App.Path(mygo.PathUserData); err == nil && dir != "" {
		s.recPath = filepath.Join(dir, "recent-projects.json")
	} else if dir, err := os.UserConfigDir(); err == nil {
		s.recPath = filepath.Join(dir, "Orbit", "recent-projects.json")
	}
	s.loadRecent()
	return s
}

// SetUserDataDir overrides where the service stores recent projects and
// settings (used by headless benchmarks and tests).
func (s *Service) SetUserDataDir(dir string) {
	s.mu.Lock()
	s.recPath = filepath.Join(dir, "recent-projects.json")
	s.mu.Unlock()
}

// SettingsPath is where the IDE persists its user settings.
func (s *Service) SettingsPath() string {
	if s.recPath == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(s.recPath), "settings.json")
}

func (s *Service) loadRecent() {
	if s.recPath == "" {
		return
	}
	data, err := os.ReadFile(s.recPath)
	if err != nil {
		return
	}
	_ = json.Unmarshal(data, &s.recent)
	kept := s.recent[:0]
	for _, r := range s.recent {
		if st, err := os.Stat(r.Path); err == nil && st.IsDir() {
			kept = append(kept, r)
		}
	}
	s.recent = kept
}

func (s *Service) saveRecent() {
	if s.recPath == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(s.recPath), 0o755)
	data, err := json.MarshalIndent(s.recent, "", "  ")
	if err == nil {
		_ = os.WriteFile(s.recPath, data, 0o644)
	}
}

func (s *Service) touchRecent(path string) {
	name := filepath.Base(path)
	now := time.Now().Format(time.RFC3339)
	out := make([]Recent, 0, len(s.recent)+1)
	out = append(out, Recent{Path: path, Name: name, LastOpened: now})
	for _, r := range s.recent {
		if !strings.EqualFold(r.Path, path) {
			out = append(out, r)
		}
	}
	if len(out) > 30 {
		out = out[:30]
	}
	s.recent = out
	s.saveRecent()
}

// rootPath returns the open project root (caller holds s.mu).
func (s *Service) rootPath() string { return s.root }

// Version is the build version, overridable at link time with
// -ldflags "-X orbit/internal/orbit.Version=x.y.z".
var Version = "1.0.0"

// state builds the shell state (caller holds s.mu).
func (s *Service) state() State {
	st := State{
		Recent:   append([]Recent(nil), s.recent...),
		Version:  Version,
		Platform: runtime.GOOS,
	}
	st.Home = s.home
	if s.root == "" {
		return st
	}
	root := s.root
	proj := &Project{Root: root, Name: filepath.Base(root)}
	if git := s.cachedGitStatus(root); git.Branch != "" || len(git.Changed) > 0 {
		proj.IsGit = true
		proj.Branch = git.Branch
		proj.Changed = git.Changed
	}
	st.Project = proj
	st.Tree = s.cachedTree(root)
	return st
}

func toEntries(root string, nodes []*core.Node) []TreeEntry {
	relRoot := absRoot(root)
	var conv func([]*core.Node) []TreeEntry
	conv = func(nodes []*core.Node) []TreeEntry {
		out := make([]TreeEntry, 0, len(nodes))
		for _, n := range nodes {
			out = append(out, TreeEntry{
				Name:     n.Name,
				Path:     n.Path,
				Rel:      relTo(relRoot, n.Path),
				Dir:      n.IsDir,
				Children: conv(n.Children),
			})
		}
		return out
	}
	return conv(nodes)
}

// Bootstrap returns the initial state: either the welcome screen (Project
// nil) or the project given on the command line.
func (s *Service) Bootstrap() State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state()
}

// OpenProject opens the folder at path and makes it the current project.
func (s *Service) OpenProject(path string) (State, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return State{}, errors.New("no folder given")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return State{}, err
	}
	st, err := os.Stat(abs)
	if err != nil {
		return State{}, fmt.Errorf("cannot open %s: %w", abs, err)
	}
	if !st.IsDir() {
		return State{}, fmt.Errorf("%s is not a folder", abs)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.root = abs
	s.invalidateCaches()
	s.touchRecent(abs)
	return s.state(), nil
}

// PickProject shows a native folder picker and returns the chosen path, or
// "" when the user cancelled.
func (s *Service) PickProject(ctx context.Context) (string, error) {
	picked, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:    mygo.CallerWindow(ctx),
		Title:     "Open Project",
		Directory: true,
	})
	if err != nil {
		return "", err
	}
	if len(picked) == 0 {
		return "", nil
	}
	return picked[0], nil
}

// PickFile shows a native file picker and returns the chosen file.
func (s *Service) PickFile(ctx context.Context) (OpenedFile, error) {
	picked, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: mygo.CallerWindow(ctx),
		Title:  "Open File",
	})
	if err != nil || len(picked) == 0 {
		return OpenedFile{}, err
	}
	return OpenedFile{Path: picked[0], Dir: filepath.Dir(picked[0])}, nil
}

// CloseProject returns to the welcome screen.
func (s *Service) CloseProject() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.root = ""
	s.invalidateCaches()
	return s.state()
}

// Refresh rescans the current project, bypassing cached tree/git results.
func (s *Service) Refresh() State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	s.invalidateCaches()
	return s.state()
}

// RemoveRecent removes one entry from the recent-project list.
func (s *Service) RemoveRecent(path string) State {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.recent[:0]
	for _, r := range s.recent {
		if !strings.EqualFold(r.Path, path) {
			out = append(out, r)
		}
	}
	s.recent = out
	s.saveRecent()
	return s.state()
}

// ClearRecent empties the recent-project list.
func (s *Service) ClearRecent() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.recent = nil
	s.saveRecent()
	return s.state()
}

// ReadFile opens a text file from the project.
func (s *Service) ReadFile(path string) (FileInfo, error) {
	s.mu.RLock()
	root := s.root
	s.mu.RUnlock()
	st, err := os.Stat(path)
	if err != nil {
		return FileInfo{}, err
	}
	if st.IsDir() {
		return FileInfo{}, errors.New("path is a directory")
	}
	if st.Size() > MaxFileBytes {
		return FileInfo{}, errors.New("file is too large to open (over 128 MB)")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return FileInfo{}, err
	}
	if len(raw) > LargeFileThreshold {
		// Large files are opened read-only without highlighting; avoid the
		// extra decode pass and line count we never show.
		text := string(raw)
		if isBinaryString(text) {
			return FileInfo{}, errors.New("binary files are not supported")
		}
		return FileInfo{
			Path:     path,
			Rel:      relForRoot(root, path),
			Name:     filepath.Base(path),
			Lang:     languageOf(path),
			Text:     text,
			Large:    true,
			Encoding: textenc.UTF8,
		}, nil
	}
	text, enc, derr := textenc.Decode(raw)
	if derr != nil {
		if errors.Is(derr, textenc.ErrBinary) {
			return FileInfo{}, errors.New("binary files are not supported")
		}
		return FileInfo{}, derr
	}
	return FileInfo{
		Path:     path,
		Rel:      relForRoot(root, path),
		Name:     filepath.Base(path),
		Lang:     languageOf(path),
		Text:     text,
		Lines:    countLines(text),
		Encoding: enc,
	}, nil
}

func isBinaryString(text string) bool {
	n := len(text)
	if n > 8192 {
		n = 8192
	}
	return strings.IndexByte(text[:n], 0) >= 0
}

// SaveFile writes UTF-8 text to path, invalidating working-tree caches.
func (s *Service) SaveFile(path, text string) error {
	return s.SaveFileEncoded(path, text, textenc.UTF8)
}

// SaveFileEncoded writes text using the given file encoding.
func (s *Service) SaveFileEncoded(path, text, enc string) error {
	data, err := textenc.Encode(text, enc)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		s.invalidateWorkingTreeCaches()
		return err
	}
	_, werr := f.Write(data)
	cerr := f.Close()
	s.invalidateWorkingTreeCaches()
	if werr != nil {
		return werr
	}
	return cerr
}

// CreateFile creates a new empty file in dir and returns the refreshed state.
func (s *Service) CreateFile(dir, name string) (State, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return State{}, errors.New("a file needs a name")
	}
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return State{}, err
	}
	if err := core.CreateFile(path); err != nil {
		return State{}, err
	}
	s.invalidateWorkingTreeCaches()
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state(), nil
}

// CreateDir creates a new folder in dir and returns the refreshed state.
func (s *Service) CreateDir(dir, name string) (State, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return State{}, errors.New("a folder needs a name")
	}
	if err := core.CreateDir(filepath.Join(dir, name)); err != nil {
		return State{}, err
	}
	s.invalidateWorkingTreeCaches()
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state(), nil
}

// Rename moves oldPath to newPath and returns the refreshed state.
func (s *Service) Rename(oldPath, newPath string) (State, error) {
	if strings.TrimSpace(newPath) == "" {
		return State{}, errors.New("a new name is required")
	}
	if err := os.MkdirAll(filepath.Dir(newPath), 0o755); err != nil {
		return State{}, err
	}
	if err := core.Rename(oldPath, newPath); err != nil {
		return State{}, err
	}
	s.invalidateWorkingTreeCaches()
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state(), nil
}

// Delete removes path and returns the refreshed state.
func (s *Service) Delete(path string) (State, error) {
	if err := core.Delete(path); err != nil {
		return State{}, err
	}
	s.invalidateWorkingTreeCaches()
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state(), nil
}

// Search runs a full-text search in the open project.
func (s *Service) Search(query string, caseSensitive bool) []SearchHit {
	return s.SearchWith(query, SearchOptions{CaseSensitive: caseSensitive})
}

// SearchOptions mirrors core.SearchOptions over the wire.
type SearchOptions struct {
	CaseSensitive bool `json:"caseSensitive"`
	WholeWord     bool `json:"wholeWord"`
	Regex         bool `json:"regex"`
}

// SearchWith runs a project-wide text search with regex / whole-word options.
func (s *Service) SearchWith(query string, opts SearchOptions) []SearchHit {
	return s.searchCore(query, core.SearchOptions{CaseSensitive: opts.CaseSensitive, WholeWord: opts.WholeWord, Regex: opts.Regex})
}

func (s *Service) searchCore(query string, opts core.SearchOptions) []SearchHit {
	s.mu.RLock()
	root := s.root
	s.mu.RUnlock()
	if root == "" {
		return []SearchHit{}
	}
	hits := searchProject(root, query, opts, 500)
	out := make([]SearchHit, 0, len(hits))
	for _, h := range hits {
		out = append(out, SearchHit{
			Path: h.Path, Rel: h.Rel, Line: h.Line, Col: h.Col,
			Text: h.Text, MatchStart: h.MatchStart, MatchEnd: h.MatchEnd,
		})
	}
	return out
}

// Diagnostics parses the given Go source and returns syntax errors.
func (s *Service) Diagnostics(path, text string) []IssueInfo {
	s.mu.RLock()
	root := s.root
	s.mu.RUnlock()
	out := []IssueInfo{}
	if !core.IsGoFile(path) {
		return out
	}
	if text != "" {
		for _, is := range core.GoDiagnostics(path, []byte(text)) {
			out = append(out, IssueInfo{
				Path: is.Path, Rel: relForRoot(root, is.Path), Line: is.Line, Col: is.Col,
				Message: is.Message, Severity: is.Severity,
			})
		}
	}
	for _, is := range s.LSPDiagnostics(path) {
		dup := false
		for _, have := range out {
			if have.Line == is.Line && have.Col == is.Col && have.Message == is.Message {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, is)
		}
	}
	return out
}

// Git returns the source-control status of the open project.
func (s *Service) Git() GitInfo {
	s.mu.RLock()
	root := s.root
	s.mu.RUnlock()
	if root == "" {
		return GitInfo{}
	}
	return gitInfoFromStatus(root, s.cachedGitStatus(root))
}

func gitInfo(root string) GitInfo {
	if root == "" {
		return GitInfo{}
	}
	return gitInfoFromStatus(root, gitStatusSnapshot(root))
}

func gitInfoFromStatus(root string, st core.GitStatus) GitInfo {
	if st.Branch == "" && len(st.Changed) == 0 {
		return GitInfo{}
	}
	info := GitInfo{IsGit: true, Branch: st.Branch, Changed: make([]GitFile, 0, len(st.Changed))}
	for _, rel := range st.Changed {
		info.Changed = append(info.Changed, GitFile{
			Path:   filepath.Join(root, filepath.FromSlash(rel)),
			Rel:    rel,
			Status: "M",
		})
	}
	return info
}

// Run executes command in dir (the project root when empty), streaming
// stdout and stderr lines to out. It returns an error for a non-zero exit.
func (s *Service) Run(ctx context.Context, dir, command string, out *mygo.Channel[RunLine]) error {
	return s.RunFunc(ctx, dir, command, func(l RunLine) { _ = out.Send(l) })
}

// RunFunc runs command in dir and passes every line of its output to onLine.
// It is the Go-native form of Run used by the built-in UI.
func (s *Service) RunFunc(ctx context.Context, dir, command string, onLine func(RunLine)) error {
	return s.RunFuncInput(ctx, dir, command, nil, onLine)
}

// RunFuncInput is RunFunc with an optional stdin stream, so the Run panel can
// feed keyboard input to interactive programs, and it kills the whole process
// tree when ctx is cancelled so Stop actually ends go run / cargo / npm.
func (s *Service) RunFuncInput(ctx context.Context, dir, command string, stdin io.Reader, onLine func(RunLine)) error {
	s.mu.RLock()
	root := s.root
	s.mu.RUnlock()
	if dir == "" {
		dir = root
	}
	command = strings.TrimSpace(command)
	if command == "" {
		return errors.New("nothing to run")
	}
	if dir == "" {
		return errors.New("no project is open")
	}
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd.exe", "/C", command)
	} else {
		cmd = exec.Command("sh", "-c", command)
	}
	cmd.Dir = dir
	hideWindow(cmd)
	if stdin != nil {
		cmd.Stdin = stdin
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	// Kill the process tree on cancellation, not only the cmd.exe/sh wrapper.
	watchDone := make(chan struct{})
	core.Go("orbit: run kill watcher", func() {
		select {
		case <-ctx.Done():
			killProcessTree(cmd)
		case <-watchDone:
		}
	})
	var wg sync.WaitGroup
	scan := func(stream string, f interface{ Read([]byte) (int, error) }) {
		defer wg.Done()
		defer func() {
			if r := recover(); r != nil {
				core.LogPanic("orbit: run scan "+stream, r)
			}
		}()
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 64*1024), 1024*1024)
		for sc.Scan() {
			line := sc.Text()
			func() {
				if onLine == nil {
					return
				}
				defer func() {
					if r := recover(); r != nil {
						core.LogPanic("orbit: run onLine", r)
					}
				}()
				onLine(RunLine{Stream: stream, Text: line})
			}()
		}
	}
	wg.Add(2)
	go scan("stdout", stdout)
	go scan("stderr", stderr)
	wg.Wait()
	err = cmd.Wait()
	close(watchDone)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

// Vet runs `go vet` in dir and returns the issues it found.
func (s *Service) Vet(ctx context.Context, dir string) []IssueInfo {
	s.mu.RLock()
	root := s.root
	s.mu.RUnlock()
	if dir == "" {
		dir = root
	}
	out := []IssueInfo{}
	if dir == "" {
		return out
	}
	for _, is := range core.Vet(ctx, dir) {
		out = append(out, IssueInfo{
			Path: is.Path, Rel: relForRoot(root, is.Path), Line: is.Line, Col: is.Col,
			Message: is.Message, Severity: is.Severity,
		})
	}
	return out
}

// TodoItem is one TODO/FIXME marker.
type TodoItem struct {
	Path string `json:"path"`
	Rel  string `json:"rel"`
	Line int    `json:"line"`
	Col  int    `json:"col"`
	Kind string `json:"kind"`
	Text string `json:"text"`
}

// Todos scans the project for TODO/FIXME comments.
func (s *Service) Todos() []TodoItem {
	s.mu.RLock()
	root := s.root
	s.mu.RUnlock()
	out := []TodoItem{}
	if root == "" {
		return out
	}
	for _, t := range core.TodoScanner(root) {
		out = append(out, TodoItem{Path: t.Path, Rel: relForRoot(root, t.Path), Line: t.Line, Col: t.Col, Kind: t.Kind, Text: t.Text})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Rel != out[j].Rel {
			return out[i].Rel < out[j].Rel
		}
		return out[i].Line < out[j].Line
	})
	return out
}

// HostLabels returns the platform-specific window/shortcut labels.
func (s *Service) HostLabels() map[string]string {
	return map[string]string{
		"os":    runtime.GOOS,
		"mod":   map[bool]string{true: "⌘", false: "Ctrl"}[runtime.GOOS == "darwin"],
		"label": map[bool]string{true: "macOS", false: map[bool]string{true: "Windows", false: "Linux"}[runtime.GOOS == "windows"]}[runtime.GOOS == "darwin"],
	}
}

func isBinary(data []byte) bool {
	n := len(data)
	if n > 8192 {
		n = 8192
	}
	return bytes.IndexByte(data[:n], 0) >= 0
}

func countLines(text string) int {
	if text == "" {
		return 1
	}
	n := strings.Count(text, "\n") + 1
	if strings.HasSuffix(text, "\n") {
		n--
	}
	if n < 1 {
		n = 1
	}
	return n
}

// languageOf returns the display language of a file using the embedded
// OpenIDEA language table (109 languages), falling back to Plain Text.
func languageOf(path string) string {
	return lang.DisplayName(path)
}

// terminalKey normalises a session id so that start and lookup agree on the
// map key used for s.terms.
func terminalKey(id string) string {
	id = strings.TrimSpace(id)
	if id == "" {
		return "default"
	}
	return id
}

// terminal returns the running shell registered under id, or nil.
func (s *Service) terminal(id string) *core.PTY {
	s.termMu.Lock()
	p := s.terms[terminalKey(id)]
	s.termMu.Unlock()
	return p
}

// terminalCommand turns a shell selector into a command line for StartPTY.
// Interactive PowerShell sessions get the starship prompt when available:
// -NoExit keeps the session alive after the init snippet runs.
func terminalCommand(shell string) string {
	shell = strings.TrimSpace(shell)
	switch shell {
	case "", "powershell":
		if init := PowerShellInit(); init != "" {
			// Only enable PSReadLine prediction when the installed module has
			// the parameter: older Windows PowerShell builds reject it.
			return `powershell.exe -NoLogo -NoProfile -NoExit -Command "` +
				init + `; ` +
				`if ((Get-Command Set-PSReadLineOption -ErrorAction SilentlyContinue).Parameters.ContainsKey('PredictionSource')) { Set-PSReadLineOption -PredictionSource History -ErrorAction SilentlyContinue }"`
		}
		return "powershell.exe -NoLogo -NoProfile"
	case "cmd":
		return "cmd.exe"
	case "wsl":
		return "wsl.exe"
	}
	if rest, ok := strings.CutPrefix(shell, "wsl:"); ok {
		rest = strings.TrimSpace(rest)
		if rest == "" {
			return "wsl.exe"
		}
		return "wsl.exe -d " + rest
	}
	if rest, ok := strings.CutPrefix(shell, "ssh:"); ok {
		rest = strings.TrimSpace(rest)
		if rest == "" {
			return "ssh"
		}
		return "ssh " + rest
	}
	return shell
}

// TerminalCommand is the exported form of terminalCommand for embedders
// (the native terminal view) that start a shell of their own.
func TerminalCommand(shell string) string { return terminalCommand(shell) }

// closeAllTerminals shuts down every running shell and clears the registry.
func (s *Service) closeAllTerminals() {
	s.termMu.Lock()
	terms := s.terms
	s.terms = nil
	s.termMu.Unlock()
	for _, p := range terms {
		_ = p.Close()
	}
}

// TerminalStart runs an interactive shell in a Windows pseudo console and
// streams its raw output (base64 encoded bytes) until the session ends.
// Sessions are keyed by id so that several terminals can run at once.
func (s *Service) TerminalStart(ctx context.Context, id string, dir string, shell string, cols int, rows int, out *mygo.Channel[string]) error {
	return s.startTerminal(ctx, id, dir, shell, cols, rows, func(b []byte) {
		_ = out.Send(base64.StdEncoding.EncodeToString(b))
	})
}

// StartTerminal runs an interactive shell and streams its raw output to
// onData until the session ends. It is the Go-native form of TerminalStart
// used by the built-in UI.
func (s *Service) StartTerminal(ctx context.Context, id string, dir string, shell string, cols int, rows int, onData func([]byte)) error {
	return s.startTerminal(ctx, id, dir, shell, cols, rows, onData)
}

func (s *Service) startTerminal(ctx context.Context, id string, dir string, shell string, cols int, rows int, onData func([]byte)) error {
	id = terminalKey(id)
	dir = strings.TrimSpace(dir)
	if dir == "" {
		s.mu.RLock()
		dir = s.root
		s.mu.RUnlock()
		if dir == "" {
			dir, _ = os.UserHomeDir()
		}
	}
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		dir, _ = os.UserHomeDir()
	}
	env := append(os.Environ(), Env()...)
	pty, err := core.StartPTY(terminalCommand(shell), dir, cols, rows, env, onData)
	if err != nil {
		return err
	}
	s.termMu.Lock()
	if s.terms == nil {
		s.terms = make(map[string]*core.PTY)
	}
	prev := s.terms[id]
	s.terms[id] = pty
	s.termMu.Unlock()
	if prev != nil {
		_ = prev.Close()
	}
	defer func() {
		s.termMu.Lock()
		if s.terms[id] == pty {
			delete(s.terms, id)
		}
		s.termMu.Unlock()
		_ = pty.Close()
	}()

	select {
	case <-ctx.Done():
	case <-pty.Done():
	}
	return nil
}

// TerminalWrite forwards keyboard input to the shell of session id.
func (s *Service) TerminalWrite(ctx context.Context, id string, data string) error {
	p := s.terminal(id)
	if p == nil {
		return errors.New("no terminal is running")
	}
	return p.Write([]byte(data))
}

// TerminalResize applies new terminal dimensions to session id.
func (s *Service) TerminalResize(ctx context.Context, id string, cols int, rows int) error {
	p := s.terminal(id)
	if p == nil {
		return nil
	}
	return p.Resize(cols, rows)
}

// TerminalClose terminates the shell of session id.
func (s *Service) TerminalClose(ctx context.Context, id string) error {
	p := s.terminal(id)
	if p == nil {
		return nil
	}
	return p.Close()
}

// CreateProject creates a new folder (optionally a git repository) and opens it.
func (s *Service) CreateProject(ctx context.Context, parent string, name string, gitInit bool) (State, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return State{}, errors.New("项目名称不能为空")
	}
	if name == "." || name == ".." || strings.ContainsAny(name, `<>:"/\|?*`) {
		return State{}, errors.New("项目名称包含非法字符")
	}
	parent = strings.TrimSpace(parent)
	if parent == "" {
		parent, _ = os.UserHomeDir()
	}
	absParent, err := filepath.Abs(parent)
	if err != nil {
		return State{}, err
	}
	if st, err := os.Stat(absParent); err != nil || !st.IsDir() {
		return State{}, errors.New("位置不是有效目录: " + absParent)
	}
	target := filepath.Join(absParent, name)
	if _, err := os.Stat(target); err == nil {
		return State{}, errors.New("目录已存在: " + target)
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return State{}, err
	}
	if gitInit {
		cmd := exec.CommandContext(ctx, "git", "init")
		cmd.Dir = target
		hideWindow(cmd)
		_, _ = cmd.CombinedOutput()
	}
	return s.OpenProject(target)
}
