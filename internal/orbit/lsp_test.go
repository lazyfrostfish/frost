package orbit

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	"orbit/internal/core/lsp"
)

// The fake LSP helper is built once for the whole package test binary so
// the individual tests stay fast.
var (
	fakeLSPBuildOnce sync.Once
	fakeLSPBuildCmd  string
	fakeLSPBuildErr  error
	fakeLSPBuildOut  string
)

// waitFor polls cond until it is true or the deadline passes. It is used
// instead of fixed sleeps so the tests stay fast and deterministic.
func waitFor(t *testing.T, timeout time.Duration, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		if cond() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// fakeLSPProgram is a tiny LSP server: it answers initialize and shutdown and
// ignores everything else, staying alive until exit. It is built as a real
// executable so the lspManager can start it through a normal override command.
const fakeLSPProgram = `package main

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"strconv"
	"strings"
)

func main() {
	r := bufio.NewReader(os.Stdin)
	for {
		length := 0
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			line = strings.TrimRight(line, "\r\n")
			if line == "" {
				break
			}
			if strings.HasPrefix(strings.ToLower(line), "content-length:") {
				length, _ = strconv.Atoi(strings.TrimSpace(line[len("content-length:"):]))
			}
		}
		body := make([]byte, length)
		if _, err := io.ReadFull(r, body); err != nil {
			return
		}
		var msg map[string]json.RawMessage
		_ = json.Unmarshal(body, &msg)
		method := strings.Trim(string(msg["method"]), "\"")
		id := msg["id"]
		write := func(v any) {
			data, _ := json.Marshal(v)
			_, _ = os.Stdout.Write([]byte("Content-Length: " + strconv.Itoa(len(data)) + "\r\n\r\n"))
			_, _ = os.Stdout.Write(data)
		}
		switch method {
		case "initialize":
			write(map[string]any{"jsonrpc": "2.0", "id": id, "result": map[string]any{"capabilities": map[string]any{}}})
		case "shutdown":
			write(map[string]any{"jsonrpc": "2.0", "id": id, "result": nil})
		case "exit":
			return
		}
	}
}
`

// buildFakeLSPServer compiles fakeLSPProgram once per test binary and returns
// the override that launches it. The test is skipped when the go toolchain
// cannot build the helper.
func buildFakeLSPServer(t *testing.T) LSPServerOverride {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping fake LSP build in -short mode")
	}
	fakeLSPBuildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "orbit-fakelsp-*")
		if err != nil {
			fakeLSPBuildErr = err
			return
		}
		src := filepath.Join(dir, "fakelsp")
		writeTestFile(t, filepath.Join(src, "go.mod"), "module fakelsp\n\ngo 1.21\n")
		writeTestFile(t, filepath.Join(src, "main.go"), fakeLSPProgram)
		bin := filepath.Join(dir, "fakelsp-bin")
		if runtime.GOOS == "windows" {
			bin += ".exe"
		}
		c := exec.Command("go", "build", "-o", bin, ".")
		c.Dir = src
		out, err := c.CombinedOutput()
		if err != nil {
			fakeLSPBuildErr = err
			fakeLSPBuildOut = string(out)
			return
		}
		fakeLSPBuildCmd = bin
	})
	if fakeLSPBuildErr != nil {
		t.Skipf("go toolchain unavailable for fake LSP: %v\n%s", fakeLSPBuildErr, fakeLSPBuildOut)
	}
	return LSPServerOverride{Command: fakeLSPBuildCmd}
}

func TestLSPListIsEmptyBeforeStart(t *testing.T) {
	m := newLSPManager()
	if got := m.list(); len(got) != 0 {
		t.Fatalf("new manager list = %+v, want empty", got)
	}
}

func TestLSPEnsureRequiresRoot(t *testing.T) {
	m := newLSPManager()
	if _, err := m.ensure("go"); err == nil {
		t.Fatal("ensure without a root should fail")
	}
}

func TestLSPListShowsStartingLanguage(t *testing.T) {
	m := newLSPManager()
	m.root = t.TempDir()
	m.mu.Lock()
	m.starting["go"] = make(chan struct{})
	m.mu.Unlock()
	got := m.list()
	if len(got) != 1 || got[0].Language != "go" || got[0].State != string(lsp.StateStarting) || got[0].Ready {
		t.Fatalf("list with starting = %+v, want starting go row", got)
	}
	m.mu.Lock()
	delete(m.starting, "go")
	m.mu.Unlock()
}

func TestLSPEnsureConcurrentCallsShareOneStart(t *testing.T) {
	m := newLSPManager()
	m.root = t.TempDir()
	m.overrides["go"] = LSPServerOverride{Command: "orbit-no-such-lsp-binary-xyz"}

	const callers = 8
	var wg sync.WaitGroup
	results := make([]error, callers)
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := m.ensure("go")
			results[i] = err
		}(i)
	}
	wg.Wait()
	for i, err := range results {
		if err == nil {
			t.Fatalf("caller %d: ensure should fail for missing binary", i)
		}
	}
	m.mu.Lock()
	recorded := m.errs["go"]
	_, stillStarting := m.starting["go"]
	m.mu.Unlock()
	if recorded == "" {
		t.Fatal("failed ensure should record error")
	}
	if stillStarting {
		t.Fatal("starting entry should be cleared after failure")
	}
	if srv := m.server("go"); srv != nil {
		t.Fatalf("server registered after failed start: %+v", srv)
	}
}

func TestLSPEnsureStartFailureListedAndClearedOnStop(t *testing.T) {
	m := newLSPManager()
	m.root = t.TempDir()
	m.overrides["go"] = LSPServerOverride{Command: "orbit-no-such-lsp-binary-xyz"}

	if _, err := m.ensure("go"); err == nil {
		t.Fatal("ensure should fail for missing binary")
	}
	got := m.list()
	if len(got) != 1 || got[0].Language != "go" || got[0].State != string(lsp.StateError) {
		t.Fatalf("list after failed start = %+v, want go error", got)
	}
	if got[0].Error == "" {
		t.Fatalf("error row missing message: %+v", got[0])
	}

	m.stop("go")
	if got := m.list(); len(got) != 0 {
		t.Fatalf("list after stop = %+v, want empty", got)
	}
	m.mu.Lock()
	_, hasErr := m.errs["go"]
	m.mu.Unlock()
	if hasErr {
		t.Fatal("stop should clear recorded error")
	}
}

func TestLSPStopClearsProgressFiresCallback(t *testing.T) {
	m := newLSPManager()
	m.root = t.TempDir()
	svc := &Service{}
	m.svc = svc

	fired := 0
	svc.SetLSPProgressHandler(func() { fired++ })

	m.mu.Lock()
	m.progress["go"] = []lsp.Progress{{Title: "Loading", Message: "packages"}}
	m.mu.Unlock()

	m.stop("go")
	m.mu.Lock()
	_, hasProgress := m.progress["go"]
	m.mu.Unlock()
	if hasProgress {
		t.Fatal("stop should clear progress for the language")
	}
	if fired == 0 {
		t.Fatal("stop should notify the progress callback when progress was present")
	}
	svc.lspProgressMu.RLock()
	_, stillGlobal := svc.lspProgress["go"]
	svc.lspProgressMu.RUnlock()
	if stillGlobal {
		t.Fatal("global progress map should be cleared by stop")
	}
}

func TestLSPStopWithoutProgressDoesNotFire(t *testing.T) {
	m := newLSPManager()
	m.root = t.TempDir()
	svc := &Service{}
	m.svc = svc
	fired := 0
	svc.SetLSPProgressHandler(func() { fired++ })
	m.stop("go")
	if fired != 0 {
		t.Fatalf("stop without progress fired callback %d times", fired)
	}
}

func TestLSPOverridesDedupAndClearServers(t *testing.T) {
	m := newLSPManager()
	m.root = t.TempDir()
	m.mu.Lock()
	m.progress["go"] = []lsp.Progress{{Title: "x"}}
	m.mu.Unlock()

	m.setOverrides(map[string]LSPServerOverride{
		"go": {Command: "  gopls  ", Args: []string{"-x"}},
		"rs": {Command: "   ", Args: nil},
	})
	m.mu.Lock()
	clean := m.overrides
	gen := m.gen
	progress := len(m.progress)
	servers := len(m.servers)
	m.mu.Unlock()
	if len(clean) != 1 || clean["go"].Command != "gopls" {
		t.Fatalf("clean overrides = %+v", clean)
	}
	if _, ok := clean["rs"]; ok {
		t.Fatalf("blank override should be omitted: %+v", clean)
	}
	if servers != 0 || progress != 0 {
		t.Fatalf("overrides change left servers=%d progress=%d", servers, progress)
	}
	if gen == 0 {
		t.Fatal("overrides change should bump generation")
	}

	m.setOverrides(map[string]LSPServerOverride{
		"go": {Command: "  gopls  ", Args: []string{"-x"}},
	})
	m.mu.Lock()
	gen2 := m.gen
	m.mu.Unlock()
	if gen2 != gen {
		t.Fatalf("identical overrides bumped generation %d -> %d", gen, gen2)
	}

	m.setOverrides(map[string]LSPServerOverride{
		"go": {Command: "gopls", Args: []string{"-y"}},
	})
	m.mu.Lock()
	gen3 := m.gen
	m.mu.Unlock()
	if gen3 == gen2 {
		t.Fatal("changed args should bump generation")
	}
}

func TestLSPInitTimeoutBounds(t *testing.T) {
	svc := newTestService(t)
	svc.lsp = newLSPManager()

	cases := []struct {
		in   float64
		want float64
	}{
		{-10, 5}, {0, 5}, {4.9, 5}, {5, 5}, {30, 30}, {120, 120}, {300, 300}, {301, 300}, {1e9, 300},
	}
	for _, tc := range cases {
		svc.SetLSPInitTimeout(tc.in)
		svc.lsp.mu.Lock()
		got := svc.lsp.initTimeout
		svc.lsp.mu.Unlock()
		if got != tc.want {
			t.Errorf("SetLSPInitTimeout(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestLSPProgressCollectionAndOrdering(t *testing.T) {
	svc := newTestService(t)
	svc.lsp = newLSPManager()

	fired := 0
	svc.SetLSPProgressHandler(func() { fired++ })
	svc.fireLSPProgress("typescript", []lsp.Progress{
		{Title: "Loading", Message: "ts", Percentage: 50, HasPercent: true},
		{Title: "Checking", Message: "types"},
	})
	svc.fireLSPProgress("go", []lsp.Progress{
		{Title: "Indexing", Message: "packages", Percentage: 20, HasPercent: true},
	})
	if fired != 2 {
		t.Fatalf("progress callback fired %d times, want 2", fired)
	}
	got := svc.LSPProgress()
	if len(got) != 3 {
		t.Fatalf("progress count = %d, want 3: %+v", len(got), got)
	}
	if got[0].Language != "go" || got[0].Title != "Indexing" || !got[0].HasPercent || got[0].Percentage != 20 {
		t.Fatalf("first progress = %+v", got[0])
	}
	if got[1].Language != "typescript" || got[1].Title != "Checking" {
		t.Fatalf("second progress = %+v", got[1])
	}
	if got[2].Language != "typescript" || got[2].Title != "Loading" || !got[2].HasPercent {
		t.Fatalf("third progress = %+v", got[2])
	}
	if got[0].Name == "" {
		t.Fatalf("progress should carry server name: %+v", got[0])
	}

	svc.fireLSPProgress("typescript", nil)
	got = svc.LSPProgress()
	if len(got) != 1 || got[0].Language != "go" {
		t.Fatalf("after clearing typescript = %+v, want only go", got)
	}
	svc.fireLSPProgress("go", []lsp.Progress{})
	if got := svc.LSPProgress(); len(got) != 0 {
		t.Fatalf("after clearing all = %+v, want none", got)
	}
}

func TestLSPPushHandlerForwardsProgressAndDiagnostics(t *testing.T) {
	svc := newTestService(t)
	progressFired := 0
	svc.SetLSPProgressHandler(func() { progressFired++ })
	diagLang, diagPath := "", ""
	svc.SetLSPDiagnosticsHandler(func(lang, path string) { diagLang, diagPath = lang, path })

	svc.fireLSPProgress("go", nil)
	if progressFired != 1 {
		t.Fatalf("progress handler fired %d times, want 1", progressFired)
	}
	svc.fireLSPDiag("python", "C:/proj/a.py")
	if diagLang != "python" || diagPath == "" {
		t.Fatalf("diag handler = %q %q", diagLang, diagPath)
	}

	h := lspPushHandler{svc: svc, lang: "rust"}
	h.OnProgress([]lsp.Progress{{Title: "Indexing", Percentage: 10, HasPercent: true}})
	if got := svc.LSPProgress(); len(got) != 1 || got[0].Language != "rust" || got[0].Title != "Indexing" {
		t.Fatalf("progress after push handler = %+v", got)
	}
	if progressFired < 2 {
		t.Fatalf("push handler did not fire progress callback: %d", progressFired)
	}
	h.OnDiagnostics("file:///C:/proj/main.rs", nil)
	if diagLang != "rust" {
		t.Fatalf("push diagnostics lang = %q", diagLang)
	}
	nilH := lspPushHandler{}
	nilH.OnProgress([]lsp.Progress{{Title: "x"}})
	nilH.OnDiagnostics("file:///x", nil)
}

func TestLSPLanguageKeyAndPathMapping(t *testing.T) {
	cases := map[string]string{
		"Go": "go", "go": "go", "Python": "python", " python ": "python",
		"rust": "rust", "Rust": "rust", "typescript": "typescript",
		"": "", "unknown-lang-xyz": "",
	}
	for in, want := range cases {
		if got := languageKey(in); got != want {
			t.Errorf("languageKey(%q) = %q, want %q", in, got, want)
		}
	}
	dir := t.TempDir()
	paths := map[string]string{
		"a/b/main.go": "go", "x.py": "python", "x.rs": "rust", "x.ts": "typescript",
		"x.js": "javascript", "notes.txt": "",
	}
	for p, want := range paths {
		if got := lspKeyForPath(filepath.Join(dir, filepath.FromSlash(p))); got != want {
			t.Errorf("lspKeyForPath(%q) = %q, want %q", p, got, want)
		}
	}
}

func TestServiceLSPListFiltersUnstarted(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	svc := newTestService(t)
	svc.lsp = newLSPManager()
	if _, err := svc.OpenProject(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { svc.lsp.stopAll() })
	if got := svc.LSPList(); len(got) != 0 {
		t.Fatalf("fresh project LSPList = %+v, want empty", got)
	}
	if _, err := svc.LSPStart(context.Background(), "no-such-language-xyz"); err == nil {
		t.Fatal("LSPStart of unsupported language should fail")
	}
	if _, err := svc.LSPStop(context.Background(), "no-such-language-xyz"); err == nil {
		t.Fatal("LSPStop of unsupported language should fail")
	}
}

// TestServiceLSPFakeServerFlow exercises the happy path with a real helper
// process speaking LSP: a custom override is started, listed as running,
// shared by concurrent ensures, and stopped again.
func TestServiceLSPFakeServerFlow(t *testing.T) {
	dir := t.TempDir()
	ov := buildFakeLSPServer(t)

	svc := newTestService(t)
	svc.lsp = newLSPManager()
	svc.lsp.svc = svc
	if _, err := svc.OpenProject(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { svc.lsp.stopAll() })
	svc.SetLSPServerOverrides(map[string]LSPServerOverride{"go": ov})

	info, err := svc.LSPStart(context.Background(), "Go")
	if err != nil {
		t.Fatalf("LSPStart: %v", err)
	}
	if info.State != string(lsp.StateRunning) || !info.Ready {
		t.Fatalf("LSPStart info = %+v, want running/ready", info)
	}
	list := svc.LSPList()
	if len(list) != 1 || list[0].Language != "go" || list[0].State != string(lsp.StateRunning) || !list[0].Ready {
		t.Fatalf("LSPList = %+v, want running go", list)
	}
	// Repeated/concurrent ensure returns the same running server.
	srv1, err := svc.lsp.ensure("go")
	if err != nil {
		t.Fatalf("ensure: %v", err)
	}
	srv2, err := svc.lsp.ensure("go")
	if err != nil {
		t.Fatalf("ensure 2: %v", err)
	}
	if srv1 != srv2 {
		t.Fatal("ensure returned different servers for a running language")
	}

	stopped, err := svc.LSPStop(context.Background(), "Go")
	if err != nil || stopped.State != string(lsp.StateStopped) {
		t.Fatalf("LSPStop = %+v err=%v", stopped, err)
	}
	if got := svc.LSPList(); len(got) != 0 {
		t.Fatalf("LSPList after stop = %+v, want empty", got)
	}
}

func TestLSPToolInstallKinds(t *testing.T) {
	t.Setenv("ORBIT_TOOLS_DIR", t.TempDir())
	// Package-manager install command.
	if info := lspToolInfo("go"); info.InstallKind != "command" || info.InstallCmd == "" {
		t.Fatalf("go install kind = %q cmd=%q, want command", info.InstallKind, info.InstallCmd)
	}
	// GitHub release recipe (.env / Phoxite has only a prose hint).
	if info := lspToolInfo("dotenv"); info.InstallKind != "release" {
		t.Fatalf("dotenv install kind = %q, want release", info.InstallKind)
	}
	// Release fallback for C/C++ (clangd) even though the first server is
	// the Xcode toolchain.
	if info := lspToolInfo("c"); info.InstallKind != "release" {
		t.Fatalf("c install kind = %q, want release", info.InstallKind)
	}
	// Manual install with a documentation/download URL extracted from hint.
	if info := lspToolInfo("powershell"); info.InstallKind != "manual" {
		t.Fatalf("powershell install kind = %q, want manual", info.InstallKind)
	}
	if u := firstInstallURL("Install X from https://example.com/download?x=1)."); u != "https://example.com/download?x=1" {
		t.Fatalf("firstInstallURL = %q", u)
	}
}

// TestServiceLSPFakeServerConcurrentEnsure starts many ensure calls against a
// real helper that is slow to answer initialize; all callers must share the
// single start and end with the same running server.
func TestServiceLSPFakeServerConcurrentEnsure(t *testing.T) {
	dir := t.TempDir()
	ov := buildFakeLSPServer(t)

	svc := newTestService(t)
	svc.lsp = newLSPManager()
	svc.lsp.svc = svc
	m := svc.lsp
	m.root = dir
	m.overrides["go"] = ov

	const callers = 6
	servers := make([]*lsp.Server, callers)
	errs := make([]error, callers)
	var wg sync.WaitGroup
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			servers[i], errs[i] = m.ensure("go")
		}(i)
	}
	wg.Wait()
	t.Cleanup(func() { m.stopAll() })
	for i := 0; i < callers; i++ {
		if errs[i] != nil {
			t.Fatalf("caller %d err = %v", i, errs[i])
		}
		if i > 0 && servers[i] != servers[0] {
			t.Fatalf("caller %d got a different server instance", i)
		}
	}
	rows := m.list()
	if len(rows) != 1 || rows[0].State != string(lsp.StateRunning) {
		t.Fatalf("list after concurrent start = %+v", rows)
	}
}
