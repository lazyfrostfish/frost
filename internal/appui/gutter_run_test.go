package appui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

func TestFileRunEntryGo(t *testing.T) {
	root := t.TempDir()
	main := filepath.Join(root, "main.go")
	buf := editor.NewBuffer("package main\n\nfunc main() {}\n")
	tb := &tab{path: main, name: "main.go", buf: buf}
	e, dir, ok := fileRunEntry(tb, root)
	if !ok {
		t.Fatal("main.go should be runnable")
	}
	if dir != "" {
		t.Fatalf("dir = %q, want empty (project root)", dir)
	}
	if !strings.HasPrefix(e.Command, "go run ") || !strings.Contains(e.Command, "main.go") {
		t.Fatalf("command = %q, want go run main.go", e.Command)
	}
	if e.Target != "main.go" {
		t.Fatalf("target = %q", e.Target)
	}

	// A library file (non-main package) has no entry point.
	lib := filepath.Join(root, "lib.go")
	libTb := &tab{path: lib, name: "lib.go", buf: editor.NewBuffer("package foo\n")}
	if _, _, ok := fileRunEntry(libTb, root); ok {
		t.Fatal("package foo file should not be directly runnable")
	}
}

func TestFileRunEntrySubdirAndPython(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "cmd", "app")
	main := filepath.Join(sub, "main.go")
	tb := &tab{path: main, name: "main.go", buf: editor.NewBuffer("package main\nfunc main(){}\n")}
	e, dir, ok := fileRunEntry(tb, root)
	if !ok {
		t.Fatal("subdir main.go should run")
	}
	if dir != "" {
		// No go.mod: command runs from project root with relative path.
		if !strings.Contains(e.Command, "cmd") || !strings.Contains(e.Command, "main.go") {
			t.Fatalf("command = %q, want relative path", e.Command)
		}
	}

	py := filepath.Join(root, "tool.py")
	pyTab := &tab{path: py, name: "tool.py", buf: editor.NewBuffer("print(1)\n")}
	e, _, ok = fileRunEntry(pyTab, root)
	if !ok || e.Command != "python tool.py" {
		t.Fatalf("python command = %q ok=%v", e.Command, ok)
	}
}

func TestRunGlyphHit(t *testing.T) {
	tb := &tab{name: "main.go", st: &editor.State{}}
	hit := runGlyphHit(editor.InputEvent{Kind: editor.InputPointerDown, X: 8, Y: 10}, tb)
	if !hit {
		t.Fatal("click near the top-left gutter should hit the run glyph")
	}
	miss := runGlyphHit(editor.InputEvent{Kind: editor.InputPointerDown, X: 80, Y: 10}, tb)
	if miss {
		t.Fatal("click in the text area should not hit the run glyph")
	}
	miss2 := runGlyphHit(editor.InputEvent{Kind: editor.InputPointerDown, X: 8, Y: 200}, tb)
	if miss2 {
		t.Fatal("click far below line 0 should not hit the run glyph")
	}
}
