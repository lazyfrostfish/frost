package appui

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// helixModeSig drives the status-bar mode chip while the Helix keymap is
// active.
var helixModeSig = ui.NewSignal("NORMAL")

type helixMode uint8

const (
	helixNormal helixMode = iota
	helixInsert
	helixSelect
)

// helixState is a tab's selection-first Helix / Kakoune style state:
// motions create or extend selections, operators act on the selection, and
// insert mode delegates text editing to the editor.
type helixState struct {
	mode    helixMode
	pending string
	app     *App
}

func helixStateFor(t *tab) *helixState {
	if t.helix == nil {
		t.helix = &helixState{mode: helixNormal}
	}
	return t.helix
}

func (h *helixState) modeName() string {
	switch h.mode {
	case helixInsert:
		return "INSERT"
	case helixSelect:
		return "SELECT"
	default:
		return "NORMAL"
	}
}

func (h *helixState) setMode(m helixMode) {
	h.mode = m
	h.pending = ""
	helixModeSig.Set(h.modeName())
	refreshVimCursor(h.app)
}

// input implements modalInput.
func (h *helixState) input(st *editor.State, ev editor.InputEvent) bool {
	if st == nil {
		return false
	}
	switch ev.Kind {
	case editor.InputText:
		if h.mode == helixInsert {
			return false
		}
		h.text(st, ev.Text)
		return true
	case editor.InputKeyDown:
		if h.mode == helixInsert {
			if ev.Key == ui.KeyEscape {
				h.collapse(st)
				h.setMode(helixNormal)
				return true
			}
			return false
		}
		return h.key(st, ev)
	default:
		return false
	}
}

func (h *helixState) text(st *editor.State, text string) {
	for _, r := range text {
		h.rune(st, r)
	}
}

func (h *helixState) key(st *editor.State, ev editor.InputEvent) bool {
	if ev.Mods != 0 && ev.Mods != ui.Shift {
		if ev.Key == ui.KeyEscape {
			h.pending = ""
			if h.mode == helixSelect {
				h.setMode(helixNormal)
			}
			return true
		}
		return false
	}
	switch ev.Key {
	case ui.KeyEscape:
		h.pending = ""
		if h.mode == helixSelect {
			h.setMode(helixNormal)
		} else if sel := st.Selection(); !sel.Empty() {
			st.Select(sel.Head, sel.Head)
		}
		return true
	case ui.KeyLeft:
		h.move(st, editor.SelectLeft, editor.MoveLeft, true)
		return true
	case ui.KeyRight:
		h.move(st, editor.SelectRight, editor.MoveRight, false)
		return true
	case ui.KeyUp:
		h.move(st, editor.SelectUp, editor.MoveUp, true)
		return true
	case ui.KeyDown:
		h.move(st, editor.SelectDown, editor.MoveDown, false)
		return true
	case ui.KeyHome:
		h.move(st, editor.SelectLineStart, editor.MoveLineStart, true)
		return true
	case ui.KeyEnd:
		h.move(st, editor.SelectLineEnd, editor.MoveLineEnd, false)
		return true
	case ui.KeyPageUp:
		h.move(st, editor.SelectPageUp, editor.MovePageUp, true)
		return true
	case ui.KeyPageDown:
		h.move(st, editor.SelectPageDown, editor.MovePageDown, false)
		return true
	case ui.KeyEnter, ui.KeyBackspace, ui.KeyDelete, ui.KeyTab:
		h.pending = ""
		return true
	case ui.KeySpace:
		if ev.Mods == 0 {
			h.rune(st, ' ')
			return true
		}
	}
	return false
}

// move applies a movement: Select mode extends the selection, Normal mode
// collapses it first and moves a single caret.
func (h *helixState) move(st *editor.State, selectCmd, moveCmd editor.Command, toStart bool) {
	if h.mode == helixSelect {
		st.Run(selectCmd)
		return
	}
	sel := st.Selection()
	if !sel.Empty() {
		pos := sel.End()
		if toStart {
			pos = sel.Start()
		}
		st.Select(pos, pos)
	}
	st.Run(moveCmd)
}

func (h *helixState) collapse(st *editor.State) {
	sel := st.Selection()
	if !sel.Empty() {
		st.Select(sel.Head, sel.Head)
	}
}

func (h *helixState) rune(st *editor.State, r rune) {
	if h.pending != "" {
		h.pendingRune(st, r)
		return
	}
	// Operators and actions that apply to the current selection in both
	// Normal and Select modes.
	switch r {
	case 'd':
		h.deleteSelection(st)
		return
	case 'c':
		start, _, ok := helixSelectionRange(st)
		h.deleteSelection(st)
		if ok {
			st.Select(start, start)
		}
		h.setMode(helixInsert)
		return
	case 'y':
		h.yankSelection(st)
		return
	case 'p':
		h.paste(st, false)
		return
	case 'P':
		h.paste(st, true)
		return
	case 'i':
		sel := st.Selection()
		pos := sel.Start()
		st.Select(pos, pos)
		h.setMode(helixInsert)
		return
	case 'a':
		sel := st.Selection()
		pos := sel.End()
		if sel.Empty() && st.Buffer != nil {
			text := st.Buffer.String()
			if pos < len(text) {
				pos = nextRuneStart(text, pos)
			}
		}
		st.Select(pos, pos)
		h.setMode(helixInsert)
		return
	case 'I':
		sel := st.Selection()
		line := st.Buffer.Pos(sel.Start()).Line
		pos := lineStartOffset(st.Buffer, line)
		st.Select(pos, pos)
		h.setMode(helixInsert)
		return
	case 'A':
		sel := st.Selection()
		line := st.Buffer.Pos(sel.Head).Line
		pos := lineEndOffset(st.Buffer, line)
		st.Select(pos, pos)
		h.setMode(helixInsert)
		return
	case 'o':
		h.openLine(st, false)
		return
	case 'O':
		h.openLine(st, true)
		return
	case 'u':
		st.Run(editor.Undo)
		return
	case 'U':
		st.Run(editor.Redo)
		return
	case 'R':
		h.replaceWithRegister(st)
		return
	case '~':
		h.transformSelection(st, true)
		return
	case '`':
		h.transformSelection(st, false)
		return
	case '>':
		st.Run(editor.Indent)
		return
	case '<':
		st.Run(editor.Outdent)
		return
	case 'J':
		st.Run(editor.JoinLines)
		return
	case 'x':
		st.Run(editor.SelectLine)
		return
	case '%':
		st.Run(editor.SelectAll)
		return
	case ';':
		h.reduceSelection(st)
		return
	case ',':
		if sels := st.Selections(); len(sels) > 1 {
			st.SetSelections(sels[len(sels)-1])
		}
		return
	case '/', 's':
		st.Run(editor.Find)
		return
	case 'n':
		st.Run(editor.FindNext)
		return
	case 'N':
		st.Run(editor.FindPrevious)
		return
	case ':':
		openPalette()
		return
	case 'v':
		h.enterSelect(st)
		return
	case 'V':
		h.enterSelectLine(st)
		return
	case 'r':
		h.pending = "r"
		return
	case 'g':
		h.pending = "g"
		return
	case 'm':
		h.pending = "m"
		return
	case ' ':
		h.pending = " "
		return
	case 'f', 'F', 't', 'T':
		h.pending = string(r)
		return
	}
	if h.mode == helixSelect {
		h.selectRune(st, r)
		return
	}
	h.normalRune(st, r)
}

func (h *helixState) normalRune(st *editor.State, r rune) {
	switch r {
	case 'h':
		h.move(st, editor.SelectLeft, editor.MoveLeft, true)
	case 'j':
		h.move(st, editor.SelectDown, editor.MoveDown, false)
	case 'k':
		h.move(st, editor.SelectUp, editor.MoveUp, true)
	case 'l':
		h.move(st, editor.SelectRight, editor.MoveRight, false)
	case 'w', 'e':
		st.Run(editor.SelectWordRight)
	case 'b':
		st.Run(editor.SelectWordLeft)
	case 'W', 'E':
		st.Run(editor.SelectSubwordRight)
	case 'B':
		st.Run(editor.SelectSubwordLeft)
	case '0', '^':
		h.move(st, editor.SelectLineStart, editor.MoveLineStart, true)
	case '$':
		h.move(st, editor.SelectLineEnd, editor.MoveLineEnd, false)
	case 'G':
		h.move(st, editor.SelectDocEnd, editor.MoveDocEnd, false)
	case '{':
		h.move(st, editor.SelectParagraphUp, editor.MoveParagraphUp, true)
	case '}':
		h.move(st, editor.SelectParagraphDown, editor.MoveParagraphDown, false)
	}
}

func (h *helixState) selectRune(st *editor.State, r rune) {
	switch r {
	case 'h':
		st.Run(editor.SelectLeft)
	case 'j':
		st.Run(editor.SelectDown)
	case 'k':
		st.Run(editor.SelectUp)
	case 'l':
		st.Run(editor.SelectRight)
	case 'w', 'e':
		st.Run(editor.SelectWordRight)
	case 'b':
		st.Run(editor.SelectWordLeft)
	case 'W', 'E':
		st.Run(editor.SelectSubwordRight)
	case 'B':
		st.Run(editor.SelectSubwordLeft)
	case '0', '^':
		st.Run(editor.SelectLineStart)
	case '$':
		st.Run(editor.SelectLineEnd)
	case 'G':
		st.Run(editor.SelectDocEnd)
	case '{':
		st.Run(editor.SelectParagraphUp)
	case '}':
		st.Run(editor.SelectParagraphDown)
	}
}

func (h *helixState) pendingRune(st *editor.State, r rune) {
	p := h.pending
	h.pending = ""
	switch p {
	case "r":
		h.replaceWithRune(st, r)
	case "g":
		switch r {
		case 'g':
			h.move(st, editor.SelectDocStart, editor.MoveDocStart, true)
		case 'e', 'E':
			h.move(st, editor.SelectDocEnd, editor.MoveDocEnd, false)
		case 'h':
			h.move(st, editor.SelectLineStart, editor.MoveLineStart, true)
		case 'l':
			h.move(st, editor.SelectLineEnd, editor.MoveLineEnd, false)
		case 'd':
			st.Run(editor.GoToDefinition)
		case 'c':
			st.Run(editor.ToggleComment)
		case 'f':
			openQuickOpen()
		case 's':
			if h.app != nil {
				h.app.openWorkspaceSymbols()
			}
		}
	case "m":
		if r == 'm' {
			st.Run(editor.MoveToBracket)
		}
	case " ":
		h.leaderRune(r)
	case "f", "F", "t", "T":
		h.findChar(st, r, p == "f" || p == "t", p == "F" || p == "T", p == "t" || p == "T")
	}
}

func (h *helixState) leaderRune(r rune) {
	a := h.app
	switch r {
	case 'f', 'F':
		openQuickOpen()
	case 'e':
		if a != nil {
			a.showLeft("project")
		}
	case '/':
		if a != nil {
			a.showLeft("search")
		}
	case 'g':
		if a != nil {
			a.showLeft("git")
		}
	case 's':
		if a != nil {
			a.openWorkspaceSymbols()
		}
	case 'd':
		if a != nil {
			a.showProblems()
		}
	case 't':
		if a != nil {
			a.toggleTerminal()
		}
	case 'w':
		if a != nil {
			a.saveActive()
		}
	case 'q':
		if a != nil {
			if len(a.tabs.Peek()) == 0 {
				if a.win != nil {
					a.win.Close()
				}
			} else {
				a.closeTab(a.active.Peek())
			}
		}
	case 'b':
		openPalette()
	case 'c':
		if a != nil {
			a.openCodeActions()
		}
	case 'r':
		if a != nil {
			a.beginRename()
		}
	case 'a':
		if a != nil {
			a.toggleRight("ai")
		}
	}
}

func (h *helixState) enterSelect(st *editor.State) {
	sel := st.Selection()
	if sel.Empty() && st.Buffer != nil {
		text := st.Buffer.String()
		if len(text) > 0 {
			cur := max(0, min(sel.Head, len(text)))
			start, end := cur, cur
			if cur < len(text) {
				end = nextRuneStart(text, cur)
			} else {
				start = prevRuneStart(text, cur)
			}
			st.Select(start, end)
		}
	}
	h.setMode(helixSelect)
}

func (h *helixState) enterSelectLine(st *editor.State) {
	st.Run(editor.SelectLine)
	h.setMode(helixSelect)
}

func (h *helixState) reduceSelection(st *editor.State) {
	sel := st.Selection()
	st.Select(sel.Head, sel.Head)
	h.setMode(helixNormal)
}

// helixSelectionRange returns the byte range an operator acts on. A lone
// caret in Normal mode stands for the character under it, as Helix always
// keeps a one-character selection.
func helixSelectionRange(st *editor.State) (int, int, bool) {
	if st == nil || st.Buffer == nil || st.Buffer.Len() == 0 {
		return 0, 0, false
	}
	sel := st.Selection()
	if !sel.Empty() {
		return sel.Start(), sel.End(), true
	}
	text := st.Buffer.String()
	cur := max(0, min(sel.Head, len(text)))
	if cur >= len(text) {
		if cur == 0 {
			return 0, 0, false
		}
		cur = prevRuneStart(text, cur)
	}
	end := nextRuneStart(text, cur)
	if end <= cur {
		return 0, 0, false
	}
	return cur, end, true
}

func (h *helixState) deleteSelection(st *editor.State) {
	start, end, ok := helixSelectionRange(st)
	if !ok {
		return
	}
	text := st.Buffer.String()
	start = max(0, min(start, len(text)))
	end = max(start, min(end, len(text)))
	if end > start {
		vimRegisters[0] = vimRegister{text: text[start:end], linewise: strings.HasSuffix(text[start:end], "\n")}
	}
	deleteRange(st, start, end)
	st.Select(start, start)
}

func (h *helixState) yankSelection(st *editor.State) {
	start, end, ok := helixSelectionRange(st)
	if !ok {
		return
	}
	text := st.Buffer.String()
	start = max(0, min(start, len(text)))
	end = max(start, min(end, len(text)))
	if end > start {
		vimRegisters[0] = vimRegister{text: text[start:end], linewise: strings.HasSuffix(text[start:end], "\n")}
	}
}

func (h *helixState) paste(st *editor.State, before bool) {
	reg, ok := vimRegisters[0]
	if !ok || reg.text == "" || st.Buffer == nil {
		return
	}
	sel := st.Selection()
	pos := sel.End()
	if before {
		pos = sel.Start()
	} else if sel.Empty() {
		text := st.Buffer.String()
		pos = max(0, min(pos, len(text)))
		if pos < len(text) {
			pos = nextRuneStart(text, pos)
		}
	}
	st.Select(pos, pos)
	st.Insert(reg.text)
	end := pos + len(reg.text)
	st.Select(pos, end)
}

func (h *helixState) replaceWithRune(st *editor.State, r rune) {
	start, end, ok := helixSelectionRange(st)
	if !ok {
		return
	}
	rep := string(r)
	deleteRange(st, start, end)
	st.Select(start, start)
	st.Insert(rep)
	st.Select(start, start+len(rep))
}

func (h *helixState) replaceWithRegister(st *editor.State) {
	reg, ok := vimRegisters[0]
	if !ok || reg.text == "" {
		return
	}
	start, end, ok := helixSelectionRange(st)
	if !ok {
		return
	}
	deleteRange(st, start, end)
	st.Select(start, start)
	st.Insert(reg.text)
	st.Select(start, start+len(reg.text))
}

func (h *helixState) transformSelection(st *editor.State, toggle bool) {
	start, end, ok := helixSelectionRange(st)
	if !ok {
		return
	}
	text := st.Buffer.String()
	part := text[start:end]
	var b strings.Builder
	for _, r := range part {
		switch {
		case !toggle:
			b.WriteRune(unicode.ToLower(r))
		case unicode.IsUpper(r):
			b.WriteRune(unicode.ToLower(r))
		case unicode.IsLower(r):
			b.WriteRune(unicode.ToUpper(r))
		default:
			b.WriteRune(r)
		}
	}
	rep := b.String()
	deleteRange(st, start, end)
	st.Select(start, start)
	st.Insert(rep)
	st.Select(start, start+len(rep))
}

func (h *helixState) openLine(st *editor.State, above bool) {
	if st.Buffer == nil {
		return
	}
	sel := st.Selection()
	line := st.Buffer.Pos(sel.Head).Line
	var pos int
	if above {
		pos = lineStartOffset(st.Buffer, line)
	} else {
		pos = lineEndOffset(st.Buffer, line)
	}
	st.Select(pos, pos)
	if above {
		st.Run(editor.NewlineAbove)
	} else {
		st.Run(editor.NewlineBelow)
	}
	h.setMode(helixInsert)
}

func (h *helixState) findChar(st *editor.State, target rune, forward, backward, till bool) {
	if st.Buffer == nil {
		return
	}
	text := st.Buffer.String()
	if text == "" {
		return
	}
	sel := st.Selection()
	anchor := sel.Anchor
	from := sel.Head
	found := -1
	if forward || !backward {
		for i := max(0, min(from, len(text))); i < len(text); {
			r, sz := utf8.DecodeRuneInString(text[i:])
			if r == target && i >= from {
				found = i
				break
			}
			i += sz
		}
		if found >= 0 {
			head := found
			if !till {
				_, sz := utf8.DecodeRuneInString(text[found:])
				head = found + sz
			}
			st.Select(anchor, head)
		}
		return
	}
	// backward
	i := max(0, min(from, len(text)))
	for i > 0 {
		i = prevRuneStart(text, i)
		r, _ := utf8.DecodeRuneInString(text[i:])
		if r == target {
			found = i
			break
		}
	}
	if found >= 0 {
		head := found
		if till {
			head = nextRuneStart(text, found)
		}
		st.Select(anchor, head)
	}
}
