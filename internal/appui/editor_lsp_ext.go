package appui

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"orbit/internal/core/lsp"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// modalInput is one of the modal keymap engines (Vim/Neovim or Helix).
type modalInput interface {
	input(*editor.State, editor.InputEvent) bool
}

// cursorShapeFor picks an editor's caret shape from the configured shape
// and the active modal keymap's mode, so the caret matches the mode the
// status bar shows: a block in Normal, a bar in Insert, and an underline
// in Vim's Visual and pending-operator modes.
func cursorShapeFor(style, keymap string, v *vimState, h *helixState) editor.CursorShape {
	shape := editor.CursorBar
	switch style {
	case "block":
		shape = editor.CursorBlock
	case "underline":
		shape = editor.CursorUnderline
	}
	switch keymap {
	case "vim", "neovim":
		if v == nil {
			return shape
		}
		switch {
		case v.mode == vimInsert:
			return editor.CursorBar
		case v.mode == vimVisual || v.mode == vimVisualLine:
			return editor.CursorUnderline
		case v.pending != "" && strings.ContainsAny(v.pending[:1], "dycg"):
			return editor.CursorUnderline
		default:
			return editor.CursorBlock
		}
	case "helix":
		if h != nil && h.mode == helixInsert {
			return editor.CursorBar
		}
		return editor.CursorBlock
	}
	return shape
}

// editorInputHandler wraps the editor's input callback: when a modal keymap
// is active the configured bindings go through its state machine first;
// every input the editor itself handles also drives signature-help triggers.
// The caret is re-shaped after each handled key, so it follows the mode
// even when the engine changes it without a select or edit.
func (a *App) editorInputHandler(t *tab, modal modalInput) func(editor.InputEvent) bool {
	return func(ev editor.InputEvent) bool {
		// A click on the run glyph in the gutter runs the file before the
		// editor treats the gutter press as a line selection.
		if t != nil && a.runGutterHandler(t, ev) {
			return true
		}
		// Ctrl + mouse wheel adjusts the editor font size (enabled by
		// default; can be turned off in Settings > Editor).
		if ev.Kind == editor.InputScroll && ev.Mods&ui.Ctrl != 0 && setWheelZoom.Peek() {
			if ev.DY != 0 {
				delta := 1.0
				if ev.DY > 0 {
					delta = -1.0
				}
				next := setFontSize.Peek() + delta
				if next < 10 {
					next = 10
				}
				if next > 26 {
					next = 26
				}
				if next != setFontSize.Peek() {
					setFontSize.Set(next)
					for _, tab := range a.tabs.Peek() {
						a.applyEditorSettings(tab)
					}
					a.persistSettings()
				}
			}
			return true
		}
		if ev.Kind == editor.InputKeyDown && ev.Key == ui.KeyTab && ev.Mods == 0 && !t.large {
			if a.expandLiveTemplateTab(t) {
				return true
			}
		}
		handled := false
		if modal != nil {
			handled = modal.input(t.st, ev)
		}
		if handled {
			if ev.Kind == editor.InputKeyDown && ev.Key == ui.KeyEscape {
				t.sigActive = false
			}
			a.syncModalCursor(t)
			return true
		}
		a.observeSignatureInput(t, ev)
		return false
	}
}

// observeSignatureInput tracks whether the caret sits inside an argument
// list and asks for a signature after short typing pauses.
func (a *App) observeSignatureInput(t *tab, ev editor.InputEvent) {
	if t == nil || t.st == nil {
		return
	}
	if !setSignatureHelp.Peek() {
		a.clearSignature(t)
		return
	}
	switch ev.Kind {
	case editor.InputText:
		if strings.ContainsAny(ev.Text, "(,") {
			t.sigActive = true
		}
		if strings.Contains(ev.Text, ")") {
			a.clearSignature(t)
			return
		}
		if t.sigActive {
			a.scheduleSignature(t)
		}
	case editor.InputKeyDown:
		switch ev.Key {
		case ui.KeyEscape:
			a.clearSignature(t)
		case ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown:
			if t.sigActive {
				a.scheduleSignature(t)
			}
		case ui.KeyBackspace, ui.KeyDelete:
			if t.sigActive {
				a.scheduleSignature(t)
			}
		}
	case editor.InputCommand:
		if t.sigActive {
			a.scheduleSignature(t)
		}
	case editor.InputPointerDown:
		a.clearSignature(t)
	}
}

func (a *App) clearSignature(t *tab) {
	if t == nil {
		return
	}
	t.sigActive = false
	if t.sigTimer != nil {
		t.sigTimer.Stop()
		t.sigTimer = nil
	}
	t.sigSeq++
}

func (a *App) scheduleSignature(t *tab) {
	if t == nil || t.st == nil || !setSignatureHelp.Peek() || !t.sigActive {
		return
	}
	if t.sigTimer != nil {
		t.sigTimer.Stop()
	}
	t.sigTimer = time.AfterFunc(70*time.Millisecond, func() {
		postUI(func() {
			t.sigTimer = nil
			if a.tabOpen(t) && setSignatureHelp.Peek() && t.sigActive {
				a.requestSignature(t)
			}
		})
	})
}

func (a *App) requestSignature(t *tab) {
	if t == nil || t.st == nil || !setSignatureHelp.Peek() || !t.sigActive || lspLangKey(t.lang) == "" {
		return
	}
	line, col := lspLineCol(t.buf.Snapshot(), t.st.Cursor())
	t.sigSeq++
	id := t.sigSeq
	path := t.path
	safeGo("appui goroutine", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		sh, err := a.svc.LSPSignatureHelp(ctx, path, line, col)
		if err != nil {
			return
		}
		txt := formatSignatureHelp(sh)
		if txt == "" {
			return
		}
		postUI(func() {
			if t.sigSeq != id || !a.tabOpen(t) || t.st == nil || !setSignatureHelp.Peek() || !t.sigActive {
				return
			}
			cur := t.st.Cursor()
			t.st.ShowHover(cur, cur, txt, nil)
		})
	})
}

func formatSignatureHelp(sh *lsp.SignatureHelp) string {
	if sh == nil || len(sh.Signatures) == 0 {
		return ""
	}
	idx := sh.ActiveSignature
	if idx < 0 || idx >= len(sh.Signatures) {
		idx = 0
	}
	sig := sh.Signatures[idx]
	var b strings.Builder
	b.WriteString(sig.Label)
	if len(sh.Signatures) > 1 {
		fmt.Fprintf(&b, "\n\n重载 %d/%d", idx+1, len(sh.Signatures))
	}
	if sig.Documentation != "" {
		b.WriteString("\n\n")
		b.WriteString(sig.Documentation)
	}
	if sh.ActiveParameter >= 0 && sh.ActiveParameter < len(sig.Parameters) {
		p := sig.Parameters[sh.ActiveParameter]
		if p.Documentation != "" {
			b.WriteString("\n\n参数 ")
			b.WriteString(p.Label)
			b.WriteString(": ")
			b.WriteString(p.Documentation)
		}
	}
	return strings.TrimSpace(b.String())
}

func (a *App) refreshAllInlays() {
	for _, t := range a.tabs.Peek() {
		a.refreshInlays(t)
	}
}

func (a *App) refreshInlays(t *tab) {
	if t == nil || t.st == nil || t.buf == nil {
		return
	}
	if !setInlayHints.Peek() || lspLangKey(t.lang) == "" {
		t.inlaySeq++
		t.st.SetInlays(nil)
		return
	}
	snap := t.buf.Snapshot()
	a.fetchInlayHints(t, snap.String(), snap.Version())
}

func (a *App) fetchInlayHints(t *tab, text string, version uint64) {
	if t == nil || t.st == nil || lspLangKey(t.lang) == "" {
		return
	}
	if !setInlayHints.Peek() {
		t.inlaySeq++
		t.st.SetInlays(nil)
		return
	}
	t.inlaySeq++
	id := t.inlaySeq
	lastLineStart := strings.LastIndexByte(text, '\n') + 1
	endLine := strings.Count(text, "\n") + 1
	endCol := ui.UTF16Len(text[lastLineStart:]) + 1
	path := t.path
	safeGo("appui goroutine", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		hints, err := a.svc.LSPInlayHints(ctx, path, 1, 1, endLine, endCol)
		if err != nil {
			return
		}
		inlays := make([]editor.Inlay, 0, len(hints))
		for _, h := range hints {
			off := lspOffsetInText(text, h.Line, h.Col)
			if off < 0 {
				continue
			}
			txt := h.Label
			if h.PaddingLeft {
				txt = " " + txt
			}
			if h.PaddingRight {
				txt = txt + " "
			}
			if txt == "" {
				continue
			}
			// gopls kinds: 1 type, 2 parameter.
			inlays = append(inlays, editor.Inlay{
				Offset: off,
				Text:   txt,
				Suffix: h.Kind != 2,
			})
		}
		postUI(func() {
			if t.inlaySeq != id || !a.tabOpen(t) || t.st == nil || !setInlayHints.Peek() {
				return
			}
			if t.buf.Version() != version {
				// Stale offsets: the edit path schedules a fresh request.
				return
			}
			t.st.SetInlays(inlays)
		})
	})
}

// lspOffsetInText converts a 1-based LSP line and UTF-16 column to a byte
// offset in text.
func lspOffsetInText(text string, line, col int) int {
	if line < 1 {
		line = 1
	}
	if col < 1 {
		col = 1
	}
	off := 0
	for l := 1; l < line; l++ {
		i := strings.IndexByte(text[off:], '\n')
		if i < 0 {
			return len(text)
		}
		off += i + 1
	}
	lineEnd := len(text)
	if i := strings.IndexByte(text[off:], '\n'); i >= 0 {
		lineEnd = off + i
	}
	pos := off
	units := col - 1
	for pos < lineEnd && units > 0 {
		r, sz := utf8.DecodeRuneInString(text[pos:lineEnd])
		units -= utf16.RuneLen(r)
		pos += sz
	}
	if pos > lineEnd {
		pos = lineEnd
	}
	return pos
}
