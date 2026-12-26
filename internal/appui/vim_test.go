package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestWordRange(t *testing.T) {
	text := "hello world_go x"
	start, end, ok := wordRange(text, 1, false)
	if !ok || text[start:end] != "hello" {
		t.Fatalf("iw at 1 = %d..%d %q", start, end, text[start:end])
	}
	start, end, ok = wordRange(text, 7, false)
	if !ok || text[start:end] != "world_go" {
		t.Fatalf("iw at 7 = %d..%d %q", start, end, text[start:end])
	}
	start, end, ok = wordRange(text, 1, true)
	if !ok || text[start:end] != "hello " {
		t.Fatalf("aw at 1 = %d..%d %q", start, end, text[start:end])
	}
}

func TestQuoteRange(t *testing.T) {
	text := `fmt.Println("hello, world")`
	start, end, ok := quoteRange(text, 14, '"', false)
	if !ok || text[start:end] != "hello, world" {
		t.Fatalf("inner quote = %d..%d %q", start, end, text[start:end])
	}
	start, end, ok = quoteRange(text, 14, '"', true)
	if !ok || text[start:end] != `"hello, world"` {
		t.Fatalf("around quote = %d..%d %q", start, end, text[start:end])
	}
}

func TestBracketRange(t *testing.T) {
	text := "foo(bar(baz), qux) end"
	start, end, ok := bracketRange(text, 9, '(', ')', false)
	if !ok || text[start:end] != "baz" {
		t.Fatalf("inner bracket = %d..%d %q", start, end, text[start:end])
	}
	start, end, ok = bracketRange(text, 5, '(', ')', false)
	if !ok || text[start:end] != "bar(baz), qux" {
		t.Fatalf("outer bracket = %d..%d %q", start, end, text[start:end])
	}
}

func newVimTest(text string) (*editor.State, *vimState) {
	vimRegisters = map[rune]vimRegister{}
	st := &editor.State{Buffer: editor.NewBuffer(text)}
	st.SetSelections(editor.Selection{Anchor: 0, Head: 0})
	return st, &vimState{mode: vimNormal}
}

func TestRegistersYankPaste(t *testing.T) {
	st, v := newVimTest("alpha\nbeta")
	v.text(st, "yy")
	v.text(st, "j")
	v.text(st, "p")
	if got := st.Buffer.String(); got != "alpha\nbeta\nalpha" {
		t.Fatalf("yy j p = %q", got)
	}
	st, v = newVimTest("abc")
	v.text(st, "x")
	v.text(st, "p")
	if got := st.Buffer.String(); got != "bac" {
		t.Fatalf("x p = %q", got)
	}
	st, v = newVimTest("one\ntwo")
	v.text(st, `"ayy`)
	v.text(st, "j")
	v.text(st, `"ap`)
	if got := st.Buffer.String(); got != "one\ntwo\none" {
		t.Fatalf(`"ayy "ap = %q`, got)
	}
}

func TestDotRepeat(t *testing.T) {
	st, v := newVimTest("abcd")
	v.text(st, "x")
	v.text(st, ".")
	if got := st.Buffer.String(); got != "cd" {
		t.Fatalf("x . = %q", got)
	}
	st, v = newVimTest("one two three")
	st.SetSelections(editor.Selection{Anchor: 4, Head: 4})
	v.text(st, "diw")
	if got := st.Buffer.String(); got != "one  three" {
		t.Fatalf("diw = %q", got)
	}
	if reg := vimRegisters[0]; reg.text != "two" {
		t.Fatalf("diw register = %q", reg.text)
	}
}

func TestDotRepeatInsert(t *testing.T) {
	st, v := newVimTest("ab\ncd")
	v.text(st, "i")
	if handled := v.input(st, editor.InputEvent{Kind: editor.InputText, Text: "XY"}); handled {
		t.Fatal("insert text should not be consumed")
	}
	st.Insert("XY")
	if handled := v.input(st, editor.InputEvent{Kind: editor.InputKeyDown, Key: ui.KeyEscape}); !handled {
		t.Fatal("escape should be consumed")
	}
	if v.lastInsertEntry != 'i' || v.lastInsertText != "XY" {
		t.Fatalf("captured insert = %q %q mode=%v", v.lastInsertEntry, v.lastInsertText, v.mode)
	}
	v.text(st, ".")
	if got := st.Buffer.String(); got != "XYXYab\ncd" {
		t.Fatalf("iXY esc . = %q", got)
	}
}

func TestMacroRecordPlayback(t *testing.T) {
	st, v := newVimTest("abc\ndef\nghi")
	v.text(st, "qa")
	v.text(st, "xj")
	v.text(st, "q")
	if got := st.Buffer.String(); got != "bc\ndef\nghi" {
		t.Fatalf("qa x j q = %q", got)
	}
	v.text(st, "@a")
	if got := st.Buffer.String(); got != "bc\nef\nghi" {
		t.Fatalf("@a = %q", got)
	}
	v.text(st, "@@")
	if got := st.Buffer.String(); got != "bc\nef\nhi" {
		t.Fatalf("@@ = %q", got)
	}
}

func TestMacroInsert(t *testing.T) {
	st, v := newVimTest("ab\ncd")
	v.text(st, "qa")
	v.text(st, "i")
	v.input(st, editor.InputEvent{Kind: editor.InputText, Text: "XY"})
	st.Insert("XY")
	v.input(st, editor.InputEvent{Kind: editor.InputKeyDown, Key: ui.KeyEscape})
	v.text(st, "q")
	if got := st.Buffer.String(); got != "XYab\ncd" {
		t.Fatalf("recorded insert = %q", got)
	}
	v.text(st, "@a")
	if got := st.Buffer.String(); got != "XYXYab\ncd" {
		t.Fatalf("@a insert = %q", got)
	}
}

func TestMacroInsertKeys(t *testing.T) {
	st, v := newVimTest("ab")
	v.text(st, "qa")
	v.text(st, "i")
	v.input(st, editor.InputEvent{Kind: editor.InputText, Text: "XY"})
	st.Insert("XY")
	v.input(st, editor.InputEvent{Kind: editor.InputText, Text: "Z"})
	st.Insert("Z")
	v.input(st, editor.InputEvent{Kind: editor.InputKeyDown, Key: ui.KeyBackspace})
	st.Run(editor.Backspace)
	v.input(st, editor.InputEvent{Kind: editor.InputKeyDown, Key: ui.KeyEnter})
	st.Insert("\n")
	v.input(st, editor.InputEvent{Kind: editor.InputText, Text: "!"})
	st.Insert("!")
	v.input(st, editor.InputEvent{Kind: editor.InputKeyDown, Key: ui.KeyEscape})
	v.text(st, "q")
	if got := st.Buffer.String(); got != "XY\n!ab" {
		t.Fatalf("recorded insert keys = %q", got)
	}
	v.text(st, "@a")
	if got := st.Buffer.String(); got != "XY\n!XY\n!ab" {
		t.Fatalf("@a insert keys = %q", got)
	}
}

func TestMacroRecursiveGuard(t *testing.T) {
	st, v := newVimTest("abc")
	v.macros = map[rune][]vimMacroEvent{
		'a': {{kind: macroRune, r: '@'}, {kind: macroRune, r: 'a'}},
	}
	v.text(st, "@a")
	if got := st.Buffer.String(); got != "abc" {
		t.Fatalf("recursive macro = %q", got)
	}
	if v.playing || v.macroDepth != 0 {
		t.Fatalf("playback state leaked: playing=%v depth=%d", v.playing, v.macroDepth)
	}
}

func TestReplaceChar(t *testing.T) {
	st, v := newVimTest("abc")
	v.text(st, "rX")
	if got := st.Buffer.String(); got != "Xbc" {
		t.Fatalf("rX = %q", got)
	}
	v.text(st, "l.")
	if got := st.Buffer.String(); got != "XXc" {
		t.Fatalf("rX l . = %q", got)
	}
	st, v = newVimTest("αβ")
	v.text(st, "rz")
	if got := st.Buffer.String(); got != "zβ" {
		t.Fatalf("rz multibyte = %q", got)
	}
	st, v = newVimTest("a")
	v.text(st, "lrQ")
	if got := st.Buffer.String(); got != "a" {
		t.Fatalf("rQ past line end = %q", got)
	}
}

func TestReplaceTilde(t *testing.T) {
	st, v := newVimTest("aBc")
	v.text(st, "~")
	if got := st.Buffer.String(); got != "ABc" {
		t.Fatalf("~ = %q", got)
	}
	v.text(st, "~")
	if got := st.Buffer.String(); got != "Abc" {
		t.Fatalf("~~ = %q", got)
	}
}
