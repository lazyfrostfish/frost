package appui

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func writeRunTestFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func runTab(root, rel, body string) *tab {
	full := filepath.Join(root, filepath.FromSlash(rel))
	name := filepath.Base(full)
	return &tab{path: full, name: name, buf: editor.NewBuffer(body)}
}

func TestFileRunEntryExtensions(t *testing.T) {
	root := t.TempDir()
	rootDir := func(_, _ string) string { return "" }
	folderDir := func(root, file string) string {
		_ = root
		return filepath.Dir(file)
	}
	cases := []struct {
		rel       string
		body      string
		cmdPrefix string
		dir       func(root, file string) string
	}{
		{"main.go", "package main\nfunc main(){}\n", "go run main.go", rootDir},
		{"app.py", "print(1)\n", "python app.py", rootDir},
		{"App.PY", "print(1)\n", "python App.PY", rootDir},
		{"index.js", "console.log(1)\n", "node index.js", rootDir},
		{"mod.mjs", "export {}\n", "node mod.mjs", rootDir},
		{"lib.cjs", "module.exports={}\n", "node lib.cjs", rootDir},
		{"main.rs", "fn main(){}\n", "rustc main.rs", folderDir},
		{"Main.java", "class Main{}\n", "java Main.java", folderDir},
		{"main.c", "int main(){return 0;}\n", "gcc main.c", folderDir},
		{"main.cpp", "int main(){return 0;}\n", "g++ main.cpp", folderDir},
		{"main.cc", "int main(){return 0;}\n", "g++ main.cc", folderDir},
		{"main.cxx", "int main(){return 0;}\n", "g++ main.cxx", folderDir},
		{"run.sh", "#!/bin/sh\necho hi\n", "bash run.sh", rootDir},
		{"run.bash", "#!/bin/bash\necho hi\n", "bash run.bash", rootDir},
		{"run.ps1", "Write-Output hi\n", "pwsh -File run.ps1", rootDir},
		{"index.php", "<?php echo 1;\n", "php index.php", rootDir},
		{"app.rb", "puts 1\n", "ruby app.rb", rootDir},
		{"app.lua", "print(1)\n", "lua app.lua", folderDir},
		{"main.zig", "pub fn main() void {}\n", "zig run main.zig", folderDir},
		{"main.dart", "void main() {}\n", "dart run main.dart", rootDir},
		{"main.swift", "print(1)\n", "swift main.swift", folderDir},
		{"Main.kt", "fun main(){}\n", "kotlinc Main.kt", folderDir},
		{"Player.gd", "extends Node\n", "godot", rootDir},
		{"component.ts", "export {}\n", "npx tsx component.ts", folderDir},
	}
	for _, tc := range cases {
		tb := runTab(root, tc.rel, tc.body)
		e, dir, ok := fileRunEntry(tb, root)
		if !ok {
			t.Fatalf("%s: not runnable", tc.rel)
		}
		if !strings.HasPrefix(e.Command, tc.cmdPrefix) {
			t.Fatalf("%s: command = %q, want prefix %q", tc.rel, e.Command, tc.cmdPrefix)
		}
		if e.Target != filepath.Base(tc.rel) {
			t.Fatalf("%s: target = %q, want %q", tc.rel, e.Target, filepath.Base(tc.rel))
		}
		if wantDir := tc.dir(root, tb.path); dir != wantDir {
			t.Fatalf("%s: dir = %q, want %q (cmd %q)", tc.rel, dir, wantDir, e.Command)
		}
	}
}

func TestFileRunEntryRustCargoProject(t *testing.T) {
	root := t.TempDir()
	writeRunTestFile(t, filepath.Join(root, "Cargo.toml"), "[package]\nname = \"x\"\n")
	tb := runTab(root, "src/main.rs", "fn main(){}\n")
	e, dir, ok := fileRunEntry(tb, root)
	if !ok || e.Command != "cargo run" || dir != "" {
		t.Fatalf("cargo entry = %+v dir=%q ok=%v", e, dir, ok)
	}
}

func TestFileRunEntryGodotProject(t *testing.T) {
	root := t.TempDir()
	writeRunTestFile(t, filepath.Join(root, "project.godot"), "[application]\n")
	tb := runTab(root, "Player.gd", "extends Node\n")
	e, _, ok := fileRunEntry(tb, root)
	if !ok || e.Command != "godot --path ." {
		t.Fatalf("godot entry = %+v ok=%v", e, ok)
	}
}

func TestFileRunEntryWindowsCAndRustBinary(t *testing.T) {
	root := t.TempDir()
	tb := runTab(root, "hello.c", "int main(){return 0;}\n")
	e, _, ok := fileRunEntry(tb, root)
	if !ok {
		t.Fatal("hello.c should be runnable")
	}
	if runtime.GOOS == "windows" {
		if !strings.Contains(e.Command, "hello.exe") || strings.Contains(e.Command, "./hello") {
			t.Fatalf("windows C command = %q", e.Command)
		}
	} else {
		if !strings.Contains(e.Command, "hello") || strings.Contains(e.Command, ".exe") {
			t.Fatalf("posix C command = %q", e.Command)
		}
	}
	rs := runTab(root, "lib.rs", "fn main(){}\n")
	re, _, ok := fileRunEntry(rs, root)
	if !ok {
		t.Fatal("lib.rs should be runnable")
	}
	if runtime.GOOS == "windows" && !strings.Contains(re.Command, "lib.exe") {
		t.Fatalf("windows rust command = %q", re.Command)
	}
}

func TestFileRunEntryGoNonMainPackages(t *testing.T) {
	root := t.TempDir()
	for name, body := range map[string]string{
		"lib.go":          "package foo\n\nfunc F() {}\n",
		"noPackage.go":    "// just a comment\n",
		"empty.go":        "",
		"blockComment.go": "/*\npackage main\n*/\npackage foo\n",
	} {
		tb := runTab(root, name, body)
		if _, _, ok := fileRunEntry(tb, root); ok {
			t.Errorf("%s: non-main Go file should not be runnable", name)
		}
	}
	// A block comment before package main is still package main.
	tb := runTab(root, "ok.go", "/* license\n   header */\npackage main\n\nfunc main() {}\n")
	if _, _, ok := fileRunEntry(tb, root); !ok {
		t.Error("package main after block comment should be runnable")
	}
	// A Go file with nil buffer cannot be proven main.
	nilBuf := &tab{path: filepath.Join(root, "x.go"), name: "x.go"}
	if _, _, ok := fileRunEntry(nilBuf, root); ok {
		t.Error("nil buffer Go file should not be runnable")
	}
}

func TestFileRunEntrySubdirNestedModule(t *testing.T) {
	root := t.TempDir()
	mod := filepath.Join(root, "tools", "cli")
	writeRunTestFile(t, filepath.Join(mod, "go.mod"), "module example.com/cli\n\ngo 1.21\n")
	writeRunTestFile(t, filepath.Join(mod, "main.go"), "package main\nfunc main(){}\n")
	tb := runTab(mod, "main.go", "package main\nfunc main(){}\n")
	e, dir, ok := fileRunEntry(tb, root)
	if !ok {
		t.Fatal("nested module main.go should be runnable")
	}
	if dir != mod {
		t.Fatalf("dir = %q, want nested module dir %q", dir, mod)
	}
	if e.Command != "go run main.go" {
		t.Fatalf("command = %q, want relative to module root", e.Command)
	}
}

func TestFileRunEntrySubdirModuleOutsideProject(t *testing.T) {
	// The go.mod sits ABOVE the project root: running must stay in the
	// project root with a project-relative path, not switch into the
	// parent module directory.
	parent := t.TempDir()
	writeRunTestFile(t, filepath.Join(parent, "go.mod"), "module example.com/parent\n")
	proj := filepath.Join(parent, "app")
	writeRunTestFile(t, filepath.Join(proj, "cmd", "tool", "main.go"), "package main\nfunc main(){}\n")
	tb := runTab(proj, "cmd/tool/main.go", "package main\nfunc main(){}\n")
	e, dir, ok := fileRunEntry(tb, proj)
	if !ok {
		t.Fatal("main.go in subdir should be runnable")
	}
	if dir != "" {
		t.Fatalf("dir = %q, want empty (stay in project root)", dir)
	}
	if e.Command != "go run "+filepath.Join("cmd", "tool", "main.go") {
		t.Fatalf("command = %q, want project-relative path", e.Command)
	}
}

func TestFileRunEntryRejectsInvalidInputs(t *testing.T) {
	root := t.TempDir()
	if _, _, ok := fileRunEntry(nil, root); ok {
		t.Fatal("nil tab should not be runnable")
	}
	noPath := &tab{name: "main.go", buf: editor.NewBuffer("package main\n")}
	if _, _, ok := fileRunEntry(noPath, root); ok {
		t.Fatal("tab without path should not be runnable")
	}
	large := &tab{path: filepath.Join(root, "main.go"), name: "main.go", large: true, buf: editor.NewBuffer("package main\n")}
	if _, _, ok := fileRunEntry(large, root); ok {
		t.Fatal("large tab should not be runnable")
	}
	unknown := runTab(root, "notes.unknown", "x\n")
	if _, _, ok := fileRunEntry(unknown, root); ok {
		t.Fatal("unknown extension should not be runnable")
	}
}

func TestFileRunEntryQuotesPathsWithSpaces(t *testing.T) {
	root := t.TempDir()
	tb := runTab(root, "my tool.py", "print(1)\n")
	e, _, ok := fileRunEntry(tb, root)
	if !ok {
		t.Fatal("python file in path with spaces should be runnable")
	}
	if !strings.HasPrefix(e.Command, "python ") || !strings.Contains(e.Command, `"my tool.py"`) {
		t.Fatalf("command = %q, want quoted path", e.Command)
	}
}

func TestShellQuoteAndPathHelpers(t *testing.T) {
	if got := shellQuote("plain"); got != "plain" {
		t.Errorf("shellQuote plain = %q", got)
	}
	if got := shellQuote(""); got != `""` {
		t.Errorf("shellQuote empty = %q", got)
	}
	if got := shellQuote(`a "b" c`); got != `"a \"b\" c"` {
		t.Errorf("shellQuote quotes = %q", got)
	}
	if got := shellQuote("a&b|c"); got != `"a&b|c"` {
		t.Errorf("shellQuote metachars = %q", got)
	}
	root := filepath.Join(t.TempDir(), "proj")
	if got := relPathForRun(root, filepath.Join(root, "sub", "x.go")); got != filepath.Join("sub", "x.go") {
		t.Errorf("relPathForRun inside = %q", got)
	}
	if got := relPathForRun(root, filepath.Join(filepath.Dir(root), "other.go")); !strings.HasSuffix(got, "other.go") || !filepath.IsAbs(got) {
		t.Errorf("relPathForRun outside = %q, want absolute file path", got)
	}
	if got := relPathForRun("", "/abs/file.go"); got != "/abs/file.go" {
		t.Errorf("relPathForRun empty root = %q", got)
	}
	if got := folderOf("/a/b/c.go"); got != filepath.Dir("/a/b/c.go") {
		t.Errorf("folderOf = %q", got)
	}
	if got := folderOf(""); got != "" {
		t.Errorf("folderOf empty = %q", got)
	}
	if got := fileExt("a.b.c"); got != ".c" {
		t.Errorf("fileExt = %q", got)
	}
	if got := fileExt("noext"); got != "" {
		t.Errorf("fileExt noext = %q", got)
	}
	if !sameOrUnderPath("C:/A/b", "c:/a") || !sameOrUnderPath("C:/A", "C:/A") {
		t.Error("sameOrUnderPath should match case-insensitively (on any platform)")
	}
	if sameOrUnderPath("C:/AB", "C:/A") {
		t.Error("sameOrUnderPath should respect path boundaries")
	}
	if sameOrUnderPath("", "C:/A") || sameOrUnderPath("C:/A", "") {
		t.Error("sameOrUnderPath with empty input should be false")
	}
	if runtime.GOOS != "windows" && !strings.HasPrefix(exeName("foo"), "./") {
		t.Errorf("exeName = %q", exeName("foo"))
	}
	if exeName("./foo") != "./foo" {
		t.Errorf("exeName should not double-prefix")
	}
}

func TestRunGlyphHitEdgeCases(t *testing.T) {
	tb := &tab{name: "main.go", st: &editor.State{}}
	if runGlyphHit(editor.InputEvent{}, nil) {
		t.Fatal("nil tab should never hit")
	}
	if runGlyphHit(editor.InputEvent{}, &tab{name: "main.go"}) {
		t.Fatal("nil editor state should never hit")
	}
	// Negative coordinates, non-primary button and double click are rejected.
	if runGlyphHit(editor.InputEvent{Kind: editor.InputPointerDown, X: -1, Y: 5}, tb) {
		t.Fatal("negative X should miss")
	}
	if runGlyphHit(editor.InputEvent{Kind: editor.InputPointerDown, X: 5, Y: -1}, tb) {
		t.Fatal("negative Y should miss")
	}
	if runGlyphHit(editor.InputEvent{Kind: editor.InputPointerDown, X: 5, Y: 5, Button: 2}, tb) {
		t.Fatal("non-primary button should miss")
	}
	if runGlyphHit(editor.InputEvent{Kind: editor.InputPointerDown, X: 5, Y: 5, Clicks: 2}, tb) {
		t.Fatal("double click should miss")
	}
	// Solid hit and boundary follow the shared glyph geometry: the hit rect is
	// [hitX0, hitX1] x [top-2, top+lh+2], clamped to the gutter when set.
	lh := runGlyphLineHeight(tb)
	_, _, w, _, top, _ := runGlyphGeometry(ui.Rect{}, 0, tb.st.ScrollY(), lh, tb.st.GutterWidth())
	hitX0 := float32(2)
	hitX1 := float32(4) + w + 4
	if gw := tb.st.GutterWidth(); gw > 0 {
		if lim := gw + 4; lim < hitX1 {
			hitX1 = lim
		}
	}
	if !runGlyphHit(editor.InputEvent{X: hitX0, Y: top}, tb) {
		t.Fatalf("left edge (%v) of the hit rect should hit", hitX0)
	}
	if !runGlyphHit(editor.InputEvent{X: hitX1, Y: top + lh/2}, tb) {
		t.Fatalf("right edge (%v) of the hit rect should hit", hitX1)
	}
	if runGlyphHit(editor.InputEvent{X: hitX1 + 1, Y: top + lh/2}, tb) {
		t.Fatal("just beyond the hit rect should miss")
	}
	if runGlyphHit(editor.InputEvent{X: 5, Y: top + lh + 3}, tb) {
		t.Fatal("below the row should miss")
	}
	// A scrolled glyph: on a long buffer the first row moves off the top
	// and the hit rect goes with it (a press where it was no longer hits).
	scrolled := &tab{name: "main.go", st: &editor.State{Buffer: editor.NewBuffer(strings.Repeat("line\n", 80))}}
	scrolled.st.SetScrollY(20)
	if runGlyphHit(editor.InputEvent{X: 8, Y: 5}, scrolled) {
		t.Fatal("scrolled-away glyph should not be hit at y=5")
	}
	// A zero gutter width still uses the default rect.
	if !runGlyphHit(editor.InputEvent{X: 8, Y: 10}, &tab{name: "main.go", st: &editor.State{}}) {
		t.Fatal("default geometry should still hit at (8,10)")
	}
}
