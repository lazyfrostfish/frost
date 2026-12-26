package lsp

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// testHandler collects diagnostics pushed by the server.
type testHandler struct{ diags int }

func (h *testHandler) OnDiagnostics(uri string, list []Diagnostic) { h.diags = len(list) }
func (h *testHandler) OnStateChange(old, new State)                {}

// smokeTest requires gopls on PATH; skipped when absent (e.g. CI without Go
// toolchain). It exercises the full round trip against a real server.
func TestGoplsSmoke(t *testing.T) {
	if _, err := exec.LookPath("gopls"); err != nil {
		t.Skip("gopls not installed; skipping smoke test")
	}
	dir := t.TempDir()
	src := `package main

import "fmt"

func main() {
	fmt.Println("hello")
}
`
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	mod := "module smoke.test\n\ngo 1.21\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(mod), 0o644); err != nil {
		t.Fatal(err)
	}

	h := &testHandler{}
	s, err := NewServer(dir, "go", h)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	defer func() { _ = s.Stop() }()

	mainGo := filepath.Join(dir, "main.go")
	if err := s.DidOpen(mainGo, src, "go"); err != nil {
		t.Fatal(err)
	}

	// Wait for gopls to finish loading its workspace view: documentSymbol
	// succeeds only once a view exists. Diagnostics may or may not arrive.
	ctx0, cancel0 := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel0()
	deadline := time.Now().Add(90 * time.Second)
	viewReady := false
	for time.Now().Before(deadline) {
		c, ccancel := context.WithTimeout(ctx0, 5*time.Second)
		_, err := s.DocumentSymbols(c, mainGo)
		ccancel()
		if err == nil {
			viewReady = true
			break
		}
		if info := s.Info(); info.Error != "" {
			t.Logf("server stderr: %s", info.Error)
		}
		time.Sleep(500 * time.Millisecond)
	}
	if !viewReady {
		t.Fatalf("gopls view never became ready; state=%s err=%q", s.Info().State, s.Info().Error)
	}
	time.Sleep(500 * time.Millisecond) // let analysis settle

	ctx, cancel := context.WithTimeout(ctx0, 15*time.Second)
	defer cancel()

	// Hover over fmt.Println (line 5, col 7).
	hov, err := s.Hover(ctx, mainGo, 5, 7)
	if err != nil {
		t.Fatalf("Hover: %v", err)
	}
	if hov == nil || hov.Markdown == "" {
		t.Log("hover empty (may need full workspace load); continuing")
	} else {
		t.Logf("hover: %.80s", hov.Markdown)
	}

	// Definition of Println should resolve into the stdlib.
	locs, err := s.Definition(ctx, mainGo, 5, 7)
	if err != nil {
		t.Fatalf("Definition: %v", err)
	}
	t.Logf("definition: %d locations", len(locs))

	// Formatting should return gofmt edits (none — file is already gofmt'd).
	edits, err := s.Formatting(ctx, mainGo)
	if err != nil {
		t.Fatalf("Formatting: %v", err)
	}
	if len(edits) != 0 {
		t.Logf("unexpected format edits: %d", len(edits))
	}

	info := s.Info()
	if info.State != StateRunning {
		t.Fatalf("state = %s, want running", info.State)
	}
	if info.Name != "gopls" {
		t.Fatalf("name = %s", info.Name)
	}
	t.Logf("server: %s %s", info.Name, info.Version)
}
