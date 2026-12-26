package appui

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func newHelixTest(text string) (*editor.State, *helixState) {
	vimRegisters = map[rune]vimRegister{}
	st := &editor.State{Buffer: editor.NewBuffer(text)}
	st.SetSelections(editor.Selection{Anchor: 0, Head: 0})
	return st, &helixState{mode: helixNormal}
}

func TestHelixSelectionOperators(t *testing.T) {
	st, h := newHelixTest("alpha beta")
	st.Select(0, 5)
	h.text(st, "d")
	if got := st.Buffer.String(); got != " beta" {
		t.Fatalf("delete selection = %q", got)
	}
	if reg := vimRegisters[0]; reg.text != "alpha" {
		t.Fatalf("register = %q", reg.text)
	}
	st.Select(0, 0)
	h.text(st, "P")
	if got := st.Buffer.String(); got != "alpha beta" {
		t.Fatalf("paste before = %q", got)
	}
}

func TestHelixLineDeleteAndCollapse(t *testing.T) {
	st, h := newHelixTest("one\ntwo")
	h.text(st, "x")
	h.text(st, "d")
	if got := st.Buffer.String(); got != "two" {
		t.Fatalf("xd = %q", got)
	}
	st, h = newHelixTest("abcdef")
	st.Select(0, 4)
	h.text(st, ";")
	if sel := st.Selection(); !sel.Empty() {
		t.Fatalf("; should collapse selection: %+v", sel)
	}
	if h.mode != helixNormal {
		t.Fatalf("; mode = %v", h.mode)
	}
}

func TestHelixInsertAndEscape(t *testing.T) {
	st, h := newHelixTest("abc")
	h.text(st, "i")
	if h.mode != helixInsert {
		t.Fatalf("i mode = %v", h.mode)
	}
	// Insert mode passes text through to the editor.
	if handled := h.input(st, editor.InputEvent{Kind: editor.InputText, Text: "X"}); handled {
		t.Fatal("insert text should not be consumed")
	}
	st.Insert("X")
	if handled := h.input(st, editor.InputEvent{Kind: editor.InputKeyDown, Key: ui.KeyEscape}); !handled {
		t.Fatal("escape should be consumed in insert mode")
	}
	if h.mode != helixNormal {
		t.Fatalf("after escape mode = %v", h.mode)
	}
	if got := st.Buffer.String(); got != "Xabc" {
		t.Fatalf("insert = %q", got)
	}
}

func TestHelixSelectMode(t *testing.T) {
	st, h := newHelixTest("abc")
	h.text(st, "v")
	if h.mode != helixSelect {
		t.Fatalf("v mode = %v", h.mode)
	}
	if sel := st.Selection(); sel.Start() != 0 || sel.End() != 1 {
		t.Fatalf("select mode initial selection = %+v", sel)
	}
	h.text(st, "l")
	if sel := st.Selection(); sel.Start() != 0 || sel.End() != 2 {
		t.Fatalf("select l = %+v", sel)
	}
	h.text(st, ";")
	if h.mode != helixNormal {
		t.Fatalf("; mode = %v", h.mode)
	}
}

func TestHelixReplaceAndCase(t *testing.T) {
	st, h := newHelixTest("abc")
	h.text(st, "rZ")
	if got := st.Buffer.String(); got != "Zbc" {
		t.Fatalf("rZ = %q", got)
	}
	st, h = newHelixTest("aBc")
	st.Select(0, 3)
	h.text(st, "~")
	if got := st.Buffer.String(); got != "AbC" {
		t.Fatalf("~ = %q", got)
	}
}

func TestHelixGotoAndUndo(t *testing.T) {
	st, h := newHelixTest("one\ntwo")
	st.Select(6, 6) // line 2 col 0
	h.text(st, "gg")
	if pos := st.CursorPos(); pos.Line != 0 || pos.Col != 0 {
		t.Fatalf("gg pos = %+v", pos)
	}
	st, h = newHelixTest("abc")
	st.Select(0, 1)
	h.text(st, "d")
	if got := st.Buffer.String(); got != "bc" {
		t.Fatalf("delete = %q", got)
	}
	h.text(st, "u")
	if got := st.Buffer.String(); got != "abc" {
		t.Fatalf("u = %q", got)
	}
	h.text(st, "U")
	if got := st.Buffer.String(); got != "bc" {
		t.Fatalf("U = %q", got)
	}
}

func TestNeovimProfileLeaderAndGoto(t *testing.T) {
	st, v := newVimTest("abc")
	v.profile = vimProfileNeovim
	// gd should be consumed by the neovim profile without panicking with
	// no app attached.
	v.text(st, "gd")
	// leader f opens quick open; with no palette host it is a safe no-op.
	v.text(st, " f")
	if v.pending != "" {
		t.Fatalf("leader mapping left pending %q", v.pending)
	}
}
