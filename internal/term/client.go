package term

import "github.com/egoist/mygo/ui"

// Widget implements ui.TextInputClient so that keys the platform turns into
// text (layout characters, IME commits) reach the shell. The terminal keeps
// no editable text of its own: everything committed is sent to the PTY.

// TextForRange always reports an empty text: the shell owns the content.
func (w *Widget) TextForRange(ui.TextInputRange) (string, ui.TextInputRange) {
	return "", ui.TextInputRange{}
}

// Selection puts the caret at the start of the empty text.
func (w *Widget) Selection() ui.TextInputSelection {
	return ui.TextInputSelection{}
}

// MarkedRange reports no composition in progress.
func (w *Widget) MarkedRange() (ui.TextInputRange, bool) {
	return ui.TextInputRange{}, false
}

// ReplaceText sends committed text (a typed character, a paste, an IME
// result) to the shell.
func (w *Widget) ReplaceText(_ *ui.TextInputRange, text string) {
	if text != "" {
		w.send([]byte(text))
	}
}

// SetMarkedText ignores the composition preview: the input method's own
// window shows it, and the result arrives through ReplaceText.
func (w *Widget) SetMarkedText(*ui.TextInputRange, string, ui.TextInputRange) {}

// UnmarkText ends the ignored composition.
func (w *Widget) UnmarkText() {}

// BoundsForRange anchors the IME candidate window at the terminal cursor.
func (w *Widget) BoundsForRange(r ui.TextInputRange) (ui.Rect, ui.TextInputRange, bool) {
	w.mu.Lock()
	cw, lh := w.cellW, w.lineH
	w.mu.Unlock()
	if cw <= 0 || lh <= 0 {
		return ui.Rect{}, ui.TextInputRange{}, false
	}
	w.scr.mu.Lock()
	cx, cy := w.scr.cx, w.scr.cy
	w.scr.mu.Unlock()
	return ui.Rect{X: float32(cx) * cw, Y: float32(cy) * lh, W: 2, H: lh}, ui.TextInputRange{}, true
}

// IndexForPoint has no text to index into.
func (w *Widget) IndexForPoint(ui.Point) (int, bool) {
	return 0, false
}
