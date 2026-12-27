package appui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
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

func TestRunGlyphGeometryCentresOnFirstRow(t *testing.T) {
	r := ui.Rect{X: 0, Y: 0, W: 400, H: 300}
	// 13px font at line height 1.6 = 20.8 DIPs.
	lh := float32(13 * 1.6)
	x, y, w, h, top, visible := runGlyphGeometry(r, 0, 0, lh, 40)
	if !visible {
		t.Fatal("glyph should be visible at scroll 0")
	}
	if x != 4 || top != 0 {
		t.Fatalf("x=%v top=%v, want 4/0", x, top)
	}
	if h < 9 || h > 14 {
		t.Fatalf("h=%v out of range", h)
	}
	if w != h*0.82 {
		t.Fatalf("w=%v, want %v", w, h*0.82)
	}
	if got, want := y, (lh-h)/2; got != want {
		t.Fatalf("y=%v, want %v", got, want)
	}
	// The glyph must stay inside the gutter.
	if x+w > 40 {
		t.Fatalf("glyph x+w=%v overflows gutter", x+w)
	}
}

func TestRunGlyphGeometryHidesWhenScrolledAway(t *testing.T) {
	r := ui.Rect{X: 0, Y: 0, W: 400, H: 300}
	_, _, _, _, top, visible := runGlyphGeometry(r, 0, 500, 20, 40)
	if visible {
		t.Fatal("glyph should be hidden once line 0 scrolled far above")
	}
	if top != -500 {
		t.Fatalf("top=%v, want -500", top)
	}
}

func TestRunGlyphGeometryFollowsFontSize(t *testing.T) {
	r := ui.Rect{X: 0, Y: 0, W: 400, H: 300}
	_, _, wSmall, _, _, _ := runGlyphGeometry(r, 0, 0, 14, 40)
	_, _, wLarge, _, _, _ := runGlyphGeometry(r, 0, 0, 32, 40)
	if wLarge <= wSmall {
		t.Fatalf("larger font should make a larger glyph: small=%v large=%v", wSmall, wLarge)
	}
}

func TestRunGlyphLineHeight(t *testing.T) {
	st := &editor.State{Font: editor.Font{Size: 16}, LineHeight: 1.8}
	tb := &tab{name: "main.go", st: st}
	if got, want := runGlyphLineHeight(tb), float32(16*1.8); got != want {
		t.Fatalf("line height = %v, want %v", got, want)
	}
	// Defaults when the state has no font yet.
	def := runGlyphLineHeight(&tab{name: "main.go", st: &editor.State{}})
	if def < 14 {
		t.Fatalf("default line height %v should be at least 14", def)
	}
}

func TestRunGlyphHitFollowsScroll(t *testing.T) {
	long := "package main\n" + strings.Repeat("// line\n", 60)
	st := &editor.State{Buffer: editor.NewBuffer(long), Font: editor.Font{Size: 16}, LineHeight: 1.8}
	tb := &tab{name: "main.go", st: st}
	lh := runGlyphLineHeight(tb)
	st.SetScrollY(float64(3 * lh))
	if st.ScrollY() <= 0 {
		t.Skip("editor did not scroll without a viewport")
	}
	// Scrolled: line 0's glyph has moved above the viewport, so pressing
	// where it used to be must not hit the (now off-screen) glyph.
	if runGlyphHit(editor.InputEvent{Kind: editor.InputPointerDown, X: 8, Y: 10}, tb) {
		t.Fatal("scrolling line 0 away should move the hit target with it")
	}
	// At scroll 0 the first row is hit.
	st.SetScrollY(0)
	if !runGlyphHit(editor.InputEvent{Kind: editor.InputPointerDown, X: 8, Y: lh / 2}, tb) {
		t.Fatal("row 0 should be hit while not scrolled")
	}
	// A click in the text area never runs the file.
	if runGlyphHit(editor.InputEvent{Kind: editor.InputPointerDown, X: 60, Y: lh / 2}, tb) {
		t.Fatal("text area click must not hit the run glyph")
	}
}

func TestRunGutterLineFindsMain(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want int
	}{
		{"main.go", "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(1)\n}\n", 4},
		{"main.go", "package main\n\n// func main() {}\nfunc main() {}\n", 3},
		{"app.py", "import sys\n\ndef helper():\n    pass\n\ndef main():\n    pass\n\nif __name__ == \"__main__\":\n    main()\n", 8},
		{"app.py", "def helper():\n    pass\n\ndef main():\n    pass\n", 3},
		{"main.rs", "use std::io;\n\nfn main() {\n}\n", 2},
		{"Main.java", "class Main {\n  public static void main(String[] args) {\n  }\n}\n", 1},
		{"main.c", "int add(int a, int b);\n\nint main(void) {\n  return 0;\n}\n", 2},
		{"tool.py", "print(1)\n", 0}, // top-level script: glyph stays on line 0
	}
	for _, tc := range cases {
		tb := &tab{name: tc.name, buf: editor.NewBuffer(tc.src)}
		if got := runGutterLine(tb); got != tc.want {
			t.Errorf("%s: runGutterLine = %d, want %d", tc.name, got, tc.want)
		}
	}
	if got := runGutterLine(nil); got != 0 {
		t.Errorf("nil tab = %d, want 0", got)
	}
}

func TestRunGlyphHitFollowsMainLine(t *testing.T) {
	src := "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"hi\")\n}\n"
	st := &editor.State{Buffer: editor.NewBuffer(src), Font: editor.Font{Size: 16}, LineHeight: 1.8}
	tb := &tab{name: "main.go", buf: editor.NewBuffer(src), st: st}
	lh := runGlyphLineHeight(tb)
	mainTop := float32(st.LineTop(4))
	if mainTop <= 0 {
		t.Skip("LineTop unavailable without a laid-out editor")
	}
	// Line 0 has no glyph now: clicking it must not trigger the run glyph.
	if runGlyphHit(editor.InputEvent{Kind: editor.InputPointerDown, X: 8, Y: 4}, tb) {
		t.Fatal("line 0 should not hit when main is on line 4")
	}
	// The row of func main() is the hit target.
	if !runGlyphHit(editor.InputEvent{Kind: editor.InputPointerDown, X: 8, Y: mainTop + lh/2}, tb) {
		t.Fatalf("main line (top=%v lh=%v) should be hit", mainTop, lh)
	}
}

func TestRunStatusFor(t *testing.T) {
	// Running, plain fallback: stdin hint.
	st, hint := runStatusFor(true, 0, false)
	if st.label != "运行中" || st.dot != cWarning {
		t.Fatalf("running status = %+v", st)
	}
	if !strings.Contains(hint, "标准输入") {
		t.Fatalf("running fallback hint = %q", hint)
	}
	// Running, PTY console: click-to-type hint.
	_, hint = runStatusFor(true, 0, true)
	if !strings.Contains(hint, "键入") {
		t.Fatalf("running live hint = %q", hint)
	}
	// Exited with 0: success dot, "已退出".
	st, hint = runStatusFor(false, 0, false)
	if st.label != "已退出" || st.dot != cSuccess || st.color != cTextSecond {
		t.Fatalf("exit 0 status = %+v", st)
	}
	// Exited non-zero: danger colour on both dot and label text.
	st, hint = runStatusFor(false, 2, true)
	if st.label != "退出码 2" || st.dot != cDanger || st.color != cDanger {
		t.Fatalf("exit 2 status = %+v", st)
	}
	if hint == "" || !strings.Contains(hint, "重新运行") {
		t.Fatalf("exited live hint = %q", hint)
	}
	// Exit 0 with a live console says how to run again too.
	_, hint = runStatusFor(false, 0, true)
	if !strings.Contains(hint, "重新运行") {
		t.Fatalf("exited live hint = %q", hint)
	}
}
