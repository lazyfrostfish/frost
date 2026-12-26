package appui

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

var vimModeSig = ui.NewSignal("NORMAL")

type vimProfile uint8

const (
	vimProfileVim vimProfile = iota
	vimProfileNeovim
)

type vimMode uint8

const (
	vimNormal vimMode = iota
	vimInsert
	vimVisual
	vimVisualLine
)

// vimState is a tab's modal Vim state: Normal, Insert and Visual modes,
// motions, operators and text objects. It intercepts keys before the editor.
type vimRegister struct {
	text     string
	linewise bool
}

type vimMacroKind uint8

const (
	macroRune vimMacroKind = iota
	macroText
	macroKey
)

// vimMacroEvent is one recorded macro step: a normal/visual rune, typed
// insert text, or a key the editor handles in insert/escape position.
type vimMacroEvent struct {
	kind vimMacroKind
	r    rune
	text string
	key  ui.Key
}

// maxMacroDepth bounds recursive macro playback (e.g. a macro calling itself).
const maxMacroDepth = 100

// vimRegisters stores shared yank/delete registers: key 0 is the unnamed
// register, a-z are named registers.
var vimRegisters = map[rune]vimRegister{}

type vimState struct {
	mode    vimMode
	pending string
	profile vimProfile
	app     *App

	// register selection ("a-z) and whether the next command uses it
	register       rune
	registerAppend bool
	regPrefix      bool

	// last change for "." repeat
	lastKeys        string
	lastInsertEntry rune
	lastInsertText  string

	// current insert session capture
	insertEntry rune
	insertBuf   string

	// visual line selection endpoints, inclusive line numbers
	lineAnchor int
	lineHead   int

	// macro recording ("q) and playback ("@)
	recording  bool
	macroReg   rune
	macroBuf   []vimMacroEvent
	macros     map[rune][]vimMacroEvent
	playing    bool
	macroDepth int
	lastMacro  rune
}

func vimStateFor(t *tab) *vimState {
	if t.vim == nil {
		t.vim = &vimState{mode: vimNormal}
	}
	return t.vim
}

func (v *vimState) modeName() string {
	switch v.mode {
	case vimInsert:
		return "INSERT"
	case vimVisual:
		return "VISUAL"
	case vimVisualLine:
		return "VISUAL LINE"
	default:
		return "NORMAL"
	}
}

func (v *vimState) setMode(m vimMode) {
	v.mode = m
	v.pending = ""
	if m != vimVisualLine && m != vimVisual {
		v.lineAnchor, v.lineHead = 0, 0
	}
	if m == vimInsert {
		v.lastKeys = ""
		v.lastInsertEntry = 0
		v.lastInsertText = ""
	}
	vimModeSig.Set(v.modeName())
	refreshVimCursor(v.app)
}

// refreshVimCursor re-shapes the active editor's caret for the current
// modal mode: a block in Normal, a bar in Insert (as Vim and Helix do) and
// an underline in Vim's Visual modes and while an operator is pending,
// over the caret shape chosen in the settings.
func refreshVimCursor(a *App) {
	if a == nil {
		return
	}
	t := a.activeTab()
	if t == nil || t.st == nil {
		return
	}
	shape := cursorShapeFor(setCursorStyle.Peek(), setKeymap.Peek(), t.vim, t.helix)
	if t.st.CursorShape != shape {
		t.st.CursorShape = shape
		t.st.Refresh()
	}
}

// syncModalCursor re-shapes a tab's caret once its modal engine handled an
// input, so a pending operator prefix ("d", "y", "c", ...) shows as an
// underline the moment the key lands, without waiting for a select or edit.
func (a *App) syncModalCursor(t *tab) {
	if t == nil || t.st == nil || a.activeTab() != t {
		return
	}
	shape := cursorShapeFor(setCursorStyle.Peek(), setKeymap.Peek(), t.vim, t.helix)
	if t.st.CursorShape != shape {
		t.st.CursorShape = shape
		t.st.Refresh()
	}
}

func (v *vimState) beginInsert(entry rune) {
	v.insertEntry = entry
	v.insertBuf = ""
}

func (v *vimState) recordChange(keys string) {
	v.lastKeys = keys
	v.lastInsertEntry = 0
	v.lastInsertText = ""
}

func (v *vimState) finishInsert() {
	if v.insertEntry != 0 && v.insertBuf != "" {
		v.lastInsertEntry = v.insertEntry
		v.lastInsertText = v.insertBuf
		v.lastKeys = ""
	}
	v.insertEntry = 0
	v.insertBuf = ""
}

func (v *vimState) startRecording(reg rune) {
	v.recording = true
	v.macroReg = reg
	v.macroBuf = nil
}

func (v *vimState) stopRecording() {
	if !v.recording {
		return
	}
	if v.macros == nil {
		v.macros = map[rune][]vimMacroEvent{}
	}
	v.macros[v.macroReg] = append([]vimMacroEvent(nil), v.macroBuf...)
	v.recording = false
	v.macroReg = 0
	v.macroBuf = nil
}

func (v *vimState) recordMacroEvent(ev vimMacroEvent) {
	if !v.recording || v.playing {
		return
	}
	v.macroBuf = append(v.macroBuf, ev)
}

func (v *vimState) isMacroStop(r rune) bool {
	return v.recording && !v.playing && r == 'q' && v.pending == "" && v.mode != vimInsert
}

func (v *vimState) playMacro(st *editor.State, reg rune) {
	events := v.macros[reg]
	if len(events) == 0 || v.macroDepth >= maxMacroDepth {
		return
	}
	v.macroDepth++
	prevPlaying := v.playing
	v.playing = true
	for _, ev := range events {
		v.feedMacroEvent(st, ev)
	}
	v.playing = prevPlaying
	v.macroDepth--
}

func (v *vimState) feedMacroEvent(st *editor.State, ev vimMacroEvent) {
	switch ev.kind {
	case macroRune:
		v.text(st, string(ev.r))
	case macroText:
		if v.input(st, editor.InputEvent{Kind: editor.InputText, Text: ev.text}) {
			return
		}
		if v.mode == vimInsert {
			pos := st.Cursor()
			st.Select(pos, pos)
			st.Insert(ev.text)
		}
	case macroKey:
		if v.input(st, editor.InputEvent{Kind: editor.InputKeyDown, Key: ev.key}) {
			return
		}
		if v.mode != vimInsert {
			return
		}
		switch ev.key {
		case ui.KeyEnter:
			pos := st.Cursor()
			st.Select(pos, pos)
			st.Insert("\n")
		case ui.KeyBackspace:
			backspaceAtCursor(st)
		}
	}
}

func (v *vimState) input(st *editor.State, ev editor.InputEvent) bool {
	if st == nil {
		return false
	}
	switch ev.Kind {
	case editor.InputText:
		if v.mode == vimInsert {
			if v.insertEntry != 0 {
				v.insertBuf += ev.Text
			}
			v.recordMacroEvent(vimMacroEvent{kind: macroText, text: ev.Text})
			return false
		}
		return v.text(st, ev.Text)
	case editor.InputKeyDown:
		if v.mode == vimInsert {
			if ev.Key == ui.KeyEscape {
				v.recordMacroEvent(vimMacroEvent{kind: macroKey, key: ui.KeyEscape})
				v.finishInsert()
				v.setMode(vimNormal)
				return true
			}
			if ev.Key == ui.KeyEnter && v.insertEntry != 0 {
				v.insertBuf += "\n"
			}
			if ev.Key == ui.KeyBackspace && v.insertEntry != 0 {
				r := []rune(v.insertBuf)
				if len(r) > 0 {
					v.insertBuf = string(r[:len(r)-1])
				}
			}
			if ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeyBackspace) {
				v.recordMacroEvent(vimMacroEvent{kind: macroKey, key: ev.Key})
			}
			return false
		}
		if v.mode == vimVisual || v.mode == vimVisualLine {
			if ev.Key == ui.KeyEscape {
				v.recordMacroEvent(vimMacroEvent{kind: macroKey, key: ui.KeyEscape})
				v.exitVisual(st)
				return true
			}
			if ev.Mods == 0 {
				switch ev.Key {
				case ui.KeyLeft:
					v.visualMotion(st, editor.SelectLeft)
					return true
				case ui.KeyRight:
					v.visualMotion(st, editor.SelectRight)
					return true
				case ui.KeyUp:
					v.visualMotion(st, editor.SelectUp)
					return true
				case ui.KeyDown:
					v.visualMotion(st, editor.SelectDown)
					return true
				case ui.KeyBackspace, ui.KeyDelete, ui.KeyEnter, ui.KeyTab:
					v.pending = ""
					return true
				}
			}
			return false
		}
		if ev.Key == ui.KeyEscape {
			v.recordMacroEvent(vimMacroEvent{kind: macroKey, key: ui.KeyEscape})
			v.pending = ""
			st.Run(editor.Cancel)
			return true
		}
		if ev.Mods == 0 {
			switch ev.Key {
			case ui.KeyBackspace, ui.KeyDelete, ui.KeyEnter, ui.KeyTab:
				// Normal mode never edits directly; use x/dd/i/a/o/O.
				v.pending = ""
				return true
			}
		}
		return false
	default:
		return false
	}
}

func (v *vimState) text(st *editor.State, text string) bool {
	if text == "" {
		return true
	}
	for _, r := range []rune(text) {
		if v.isMacroStop(r) {
			v.stopRecording()
			continue
		}
		v.recordMacroEvent(vimMacroEvent{kind: macroRune, r: r})
		v.dispatchRune(st, r)
	}
	return true
}

func (v *vimState) dispatchRune(st *editor.State, r rune) {
	if v.mode == vimVisual || v.mode == vimVisualLine {
		v.visualRune(st, r)
	} else {
		v.normalRune(st, r)
	}
}

// ---- Normal mode ----

func (v *vimState) normalRune(st *editor.State, r rune) {
	if v.pending != "" {
		v.handlePending(st, r)
		return
	}
	if v.regPrefix {
		v.regPrefix = false
	} else {
		v.register = 0
		v.registerAppend = false
	}
	if v.profile == vimProfileNeovim && r == ' ' {
		v.pending = " "
		return
	}
	switch r {
	case 'h':
		st.Run(editor.MoveLeft)
	case 'j':
		st.Run(editor.MoveDown)
	case 'k':
		st.Run(editor.MoveUp)
	case 'l':
		st.Run(editor.MoveRight)
	case 'w':
		st.Run(editor.MoveWordRight)
	case 'b':
		st.Run(editor.MoveWordLeft)
	case 'e':
		st.Run(editor.MoveWordRight)
	case '0':
		st.Run(editor.MoveLineStart)
	case '^':
		st.Run(editor.MoveLineStart)
	case '$':
		st.Run(editor.MoveLineEnd)
	case 'G':
		st.Run(editor.MoveDocEnd)
	case 'K':
		st.Run(editor.ShowHover)
	case '{':
		st.Run(editor.MoveParagraphUp)
	case '}':
		st.Run(editor.MoveParagraphDown)
	case 'g':
		v.pending = "g"
	case 'd':
		v.pending = "d"
	case 'y':
		v.pending = "y"
	case 'c':
		v.pending = "c"
	case 'f', 'F', 't', 'T':
		v.pending = string(r)
	case '"':
		v.pending = "\""
	case 'x':
		v.deleteChar(st, false)
		v.recordChange("x")
	case 'X':
		v.deleteChar(st, true)
		v.recordChange("X")
	case 's':
		v.deleteChar(st, false)
		v.beginInsert('s')
		v.setMode(vimInsert)
	case 'D':
		st.Run(editor.DeleteToLineEnd)
		v.recordChange("D")
	case 'C':
		st.Run(editor.DeleteToLineEnd)
		v.beginInsert('C')
		v.setMode(vimInsert)
	case 'S':
		v.substituteLine(st)
	case 'Y':
		v.yankLine(st)
	case 'p':
		v.paste(st, false)
		v.recordChange("p")
	case 'P':
		v.paste(st, true)
		v.recordChange("P")
	case 'J':
		st.Run(editor.JoinLines)
		v.recordChange("J")
	case '>':
		st.Run(editor.Indent)
		v.recordChange(">")
	case '<':
		st.Run(editor.Outdent)
		v.recordChange("<")
	case 'u':
		st.Run(editor.Undo)
	case 'q':
		if v.playing {
			return
		}
		if v.recording {
			v.stopRecording()
			return
		}
		v.pending = "q"
	case 'r':
		v.pending = "r"
	case '~':
		v.toggleCase(st)
		v.recordChange("~")
	case '@':
		v.pending = "@"
	case '.':
		v.repeatLast(st)
	case 'i':
		v.beginInsert('i')
		v.setMode(vimInsert)
	case 'a':
		st.Run(editor.MoveRight)
		v.beginInsert('a')
		v.setMode(vimInsert)
	case 'I':
		st.Run(editor.MoveLineStart)
		v.beginInsert('I')
		v.setMode(vimInsert)
	case 'A':
		st.Run(editor.MoveLineEnd)
		v.beginInsert('A')
		v.setMode(vimInsert)
	case 'o':
		st.Run(editor.NewlineBelow)
		v.beginInsert('o')
		v.setMode(vimInsert)
	case 'O':
		st.Run(editor.NewlineAbove)
		v.beginInsert('O')
		v.setMode(vimInsert)
	case '/':
		st.Run(editor.Find)
	case 'n':
		st.Run(editor.FindNext)
	case 'N':
		st.Run(editor.FindPrevious)
	case 'v':
		v.enterVisual(st, false)
	case 'V':
		v.enterVisual(st, true)
	}
}

func (v *vimState) handlePending(st *editor.State, r rune) {
	p := v.pending
	if p == "\"" {
		v.pending = ""
		name := r
		upper := name >= 'A' && name <= 'Z'
		if upper {
			name = name - 'A' + 'a'
		}
		if name == '"' || name == '0' {
			name = 0
		}
		v.register = name
		v.registerAppend = upper
		v.regPrefix = true
		return
	}
	// text objects: d i w etc.
	if (p == "d" || p == "y" || p == "c") && (r == 'i' || r == 'a') {
		v.pending = p + string(r)
		return
	}
	// pending d/y/c + i/a + object
	if len(p) == 2 && (p[0] == 'd' || p[0] == 'y' || p[0] == 'c') && (p[1] == 'i' || p[1] == 'a') {
		v.pending = ""
		around := p[1] == 'a'
		action := rune(p[0])
		full := p + string(r)
		v.textObject(st, r, around, action)
		if action != 'y' {
			if v.mode == vimInsert {
				v.beginInsert(0)
			} else {
				v.recordChange(full)
			}
		}
		if v.register != 0 {
			v.register = 0
			v.registerAppend = false
		}
		return
	}
	v.pending = ""
	if p == " " {
		v.leaderRune(r)
		return
	}
	switch p {
	case "g":
		switch r {
		case 'g':
			st.Run(editor.MoveDocStart)
		case 'd':
			st.Run(editor.GoToDefinition)
		}
	case "q":
		if r >= 'a' && r <= 'z' {
			v.startRecording(r)
		}
	case "@":
		name := r
		if r == '@' {
			name = v.lastMacro
		}
		if name >= 'a' && name <= 'z' {
			v.lastMacro = name
			v.playMacro(st, name)
		}
	case "r":
		v.replaceChar(st, r)
		v.recordChange("r" + string(r))
	case "f", "F", "t", "T":
		findCharInLine(st, r, p == "f" || p == "t", p == "t" || p == "T")
	case "d":
		v.deleteMotion(st, r)
		if v.mode != vimInsert {
			v.recordChange("d" + string(r))
		}
	case "y":
		v.yankMotion(st, r)
	case "c":
		v.changeMotion(st, r)
	}
}

// leaderRune handles the Neovim preset's Space leader mappings.
func (v *vimState) leaderRune(r rune) {
	if v.profile != vimProfileNeovim {
		return
	}
	switch r {
	case 'f':
		openQuickOpen()
	case 'e':
		if v.app != nil {
			v.app.showLeft("project")
		}
	case 's', '/':
		if v.app != nil {
			v.app.showLeft("search")
		}
	case 'g':
		if v.app != nil {
			v.app.showLeft("git")
		}
	case 'w':
		if v.app != nil {
			v.app.saveActive()
		}
	case 'q':
		if v.app != nil {
			if len(v.app.tabs.Peek()) == 0 {
				if v.app.win != nil {
					v.app.win.Close()
				}
			} else {
				v.app.closeTab(v.app.active.Peek())
			}
		}
	case 't':
		if v.app != nil {
			v.app.toggleTerminal()
		}
	case 'd':
		if v.app != nil {
			v.app.showProblems()
		}
	case 'c':
		if v.app != nil {
			v.app.openCodeActions()
		}
	case 'r':
		if v.app != nil {
			v.app.beginRename()
		}
	case 'p', 'b':
		openPalette()
	}
}

func (v *vimState) deleteMotion(st *editor.State, r rune) {
	cur := st.Cursor()
	cp := st.CursorPos()
	switch r {
	case 'd':
		v.deleteLinesRange(st, cp.Line, cp.Line)
	case 'w':
		st.Run(editor.SelectWordRight)
		sel := st.Selection()
		v.deleteRange(st, sel.Start(), sel.End())
	case 'b':
		st.Run(editor.SelectWordLeft)
		sel := st.Selection()
		v.deleteRange(st, sel.Start(), sel.End())
	case 'e':
		_, end, ok := wordRange(st.Buffer.String(), cur, false)
		if ok {
			v.deleteRange(st, cur, end)
		}
	case '0', '^':
		lineStart := lineStartOffset(st.Buffer, cp.Line)
		v.deleteRange(st, lineStart, cur)
	case '$':
		lineEnd := lineEndOffset(st.Buffer, cp.Line)
		v.deleteRange(st, cur, lineEnd)
	case 'G':
		v.deleteRange(st, cur, st.Buffer.Len())
	case 'j', 'k':
		line := cp.Line
		if r == 'j' {
			line2 := min(line+1, st.Buffer.LineCount()-1)
			v.deleteLinesRange(st, line, line2)
		} else if line > 0 {
			v.deleteLinesRange(st, line-1, line)
		}
	}
}

func (v *vimState) yankMotion(st *editor.State, r rune) {
	cur := st.Cursor()
	cp := st.CursorPos()
	buf := st.Buffer.String()
	clamp := func(a, b int) (int, int) {
		a = max(0, min(a, len(buf)))
		b = max(a, min(b, len(buf)))
		return a, b
	}
	switch r {
	case 'y':
		v.yankLine(st)
	case 'w':
		st.Run(editor.SelectWordRight)
		sel := st.Selection()
		a, b := clamp(sel.Start(), sel.End())
		v.storeRegister(buf[a:b], false)
		st.Run(editor.Copy)
		st.SetSelections(editor.Selection{Anchor: sel.Start(), Head: sel.Start()})
	case 'e':
		_, end, ok := wordRange(buf, cur, false)
		if ok {
			a, b := clamp(cur, end)
			v.storeRegister(buf[a:b], false)
			st.Select(cur, end)
			st.Run(editor.Copy)
			st.SetSelections(editor.Selection{Anchor: cur, Head: cur})
		}
	case '0', '^':
		start := lineStartOffset(st.Buffer, cp.Line)
		a, b := clamp(start, cur)
		v.storeRegister(buf[a:b], false)
		st.Select(start, cur)
		st.Run(editor.Copy)
		st.SetSelections(editor.Selection{Anchor: cur, Head: cur})
	case '$':
		end := lineEndOffset(st.Buffer, cp.Line)
		a, b := clamp(cur, end)
		v.storeRegister(buf[a:b], false)
		st.Select(cur, end)
		st.Run(editor.Copy)
		st.SetSelections(editor.Selection{Anchor: cur, Head: cur})
	}
}

func (v *vimState) changeMotion(st *editor.State, r rune) {
	cur := st.Cursor()
	cp := st.CursorPos()
	switch r {
	case 'c':
		v.substituteLine(st)
		return
	case 'w':
		_, end, ok := wordRange(st.Buffer.String(), cur, false)
		if ok {
			v.deleteRange(st, cur, end)
		}
	case 'e':
		_, end, ok := wordRange(st.Buffer.String(), cur, false)
		if ok {
			v.deleteRange(st, cur, end)
		}
	case '$':
		end := lineEndOffset(st.Buffer, cp.Line)
		v.deleteRange(st, cur, end)
	}
	v.beginInsert(0)
	v.setMode(vimInsert)
}

func (v *vimState) textObject(st *editor.State, obj rune, around bool, action rune) {
	start, end, ok := textObjectRange(st, obj, around)
	if !ok || end <= start {
		return
	}
	cur := st.Cursor()
	switch action {
	case 'd':
		v.deleteRange(st, start, end)
	case 'y':
		text := st.Buffer.String()
		a, b := max(0, min(start, len(text))), min(end, len(text))
		v.storeRegister(text[a:b], false)
		st.Select(start, end)
		st.Run(editor.Copy)
		st.SetSelections(editor.Selection{Anchor: cur, Head: cur})
	case 'c':
		v.deleteRange(st, start, end)
		v.beginInsert(0)
		v.setMode(vimInsert)
	}
}

func (v *vimState) substituteLine(st *editor.State) {
	if st.Buffer == nil {
		return
	}
	cp := st.CursorPos()
	start := lineStartOffset(st.Buffer, cp.Line)
	end := lineEndOffset(st.Buffer, cp.Line)
	v.deleteRange(st, start, end)
	st.SetSelections(editor.Selection{Anchor: start, Head: start})
	v.beginInsert(0)
	v.setMode(vimInsert)
}

func (v *vimState) yankLine(st *editor.State) {
	if st.Buffer == nil {
		return
	}
	cur := st.Cursor()
	cp := st.CursorPos()
	start, end := lineRange(st.Buffer, cp.Line)
	text := strings.TrimSuffix(st.Buffer.String()[start:end], "\n")
	v.storeRegister(text, true)
	st.Select(start, end)
	st.Run(editor.Copy)
	st.SetSelections(editor.Selection{Anchor: cur, Head: cur})
}

func (v *vimState) storeRegister(text string, linewise bool) {
	name := v.register
	appendMode := v.registerAppend
	v.register = 0
	v.registerAppend = false
	v.regPrefix = false
	if text == "" {
		return
	}
	if name == 0 {
		vimRegisters[0] = vimRegister{text: text, linewise: linewise}
		return
	}
	if appendMode {
		old := vimRegisters[name]
		if old.text == "" {
			vimRegisters[name] = vimRegister{text: text, linewise: linewise}
			return
		}
		if old.linewise || linewise {
			if !strings.HasSuffix(old.text, "\n") {
				old.text += "\n"
			}
			old.text += text
			old.linewise = true
		} else {
			old.text += text
		}
		vimRegisters[name] = old
		return
	}
	vimRegisters[name] = vimRegister{text: text, linewise: linewise}
}

func (v *vimState) readRegister() (vimRegister, bool) {
	name := v.register
	v.register = 0
	v.registerAppend = false
	v.regPrefix = false
	if name == 0 {
		r, ok := vimRegisters[0]
		return r, ok && r.text != ""
	}
	r, ok := vimRegisters[name]
	return r, ok && r.text != ""
}

func (v *vimState) deleteRange(st *editor.State, start, end int) {
	if st.Buffer == nil || end <= start {
		return
	}
	text := st.Buffer.String()
	start = max(0, min(start, len(text)))
	end = max(start, min(end, len(text)))
	if end <= start {
		return
	}
	v.storeRegister(text[start:end], false)
	deleteRange(st, start, end)
}

func (v *vimState) deleteLinesRange(st *editor.State, first, last int) {
	if st.Buffer == nil {
		return
	}
	n := st.Buffer.LineCount()
	if first < 0 {
		first = 0
	}
	if last >= n {
		last = n - 1
	}
	if last < first {
		return
	}
	start, _ := lineRange(st.Buffer, first)
	_, end := lineRange(st.Buffer, last)
	text := strings.TrimSuffix(st.Buffer.String()[start:end], "\n")
	v.storeRegister(text, true)
	deleteRange(st, start, end)
}

func (v *vimState) deleteChar(st *editor.State, backward bool) {
	if st.Buffer == nil {
		return
	}
	s := st.Buffer.String()
	cur := st.Cursor()
	cp := st.CursorPos()
	var start, end int
	if backward {
		ls := lineStartOffset(st.Buffer, cp.Line)
		if cur <= ls {
			return
		}
		start = prevRuneStart(s, cur)
		end = cur
	} else {
		le := lineEndOffset(st.Buffer, cp.Line)
		if cur >= le {
			return
		}
		start = cur
		end = nextRuneStart(s, cur)
	}
	v.deleteRange(st, start, end)
}

func (v *vimState) replaceChar(st *editor.State, r rune) {
	if st.Buffer == nil {
		return
	}
	cur := st.Cursor()
	cp := st.CursorPos()
	if cur >= lineEndOffset(st.Buffer, cp.Line) {
		return
	}
	s := st.Buffer.String()
	end := nextRuneStart(s, cur)
	if end <= cur {
		return
	}
	deleteRange(st, cur, end)
	st.Insert(string(r))
	st.SetSelections(editor.Selection{Anchor: cur, Head: cur})
}

func (v *vimState) toggleCase(st *editor.State) {
	if st.Buffer == nil {
		return
	}
	cur := st.Cursor()
	cp := st.CursorPos()
	if cur >= lineEndOffset(st.Buffer, cp.Line) {
		return
	}
	r, _ := utf8.DecodeRuneInString(st.Buffer.String()[cur:])
	swapped := r
	switch {
	case unicode.IsUpper(r):
		swapped = unicode.ToLower(r)
	case unicode.IsLower(r):
		swapped = unicode.ToUpper(r)
	}
	if swapped != r {
		v.replaceChar(st, swapped)
	}
	st.Run(editor.MoveRight)
}

func backspaceAtCursor(st *editor.State) {
	if st.Buffer == nil {
		return
	}
	cur := st.Cursor()
	if cur <= 0 {
		return
	}
	start := prevRuneStart(st.Buffer.String(), cur)
	deleteRange(st, start, cur)
	st.SetSelections(editor.Selection{Anchor: start, Head: start})
}

func (v *vimState) paste(st *editor.State, before bool) {
	if st.Buffer == nil {
		return
	}
	reg, ok := v.readRegister()
	if !ok || reg.text == "" {
		return
	}
	text := reg.text
	cur := st.Cursor()
	cp := st.CursorPos()
	if reg.linewise {
		if before {
			start := lineStartOffset(st.Buffer, cp.Line)
			st.Select(start, start)
			st.Insert(text + "\n")
			st.SetSelections(editor.Selection{Anchor: start, Head: start})
		} else {
			end := lineEndOffset(st.Buffer, cp.Line)
			st.Select(end, end)
			st.Insert("\n" + text)
			st.SetSelections(editor.Selection{Anchor: end + 1, Head: end + 1})
		}
		return
	}
	pos := cur
	if !before {
		s := st.Buffer.String()
		le := lineEndOffset(st.Buffer, cp.Line)
		if cur < le {
			pos = nextRuneStart(s, cur)
		}
	}
	st.Select(pos, pos)
	st.Insert(text)
	ns := st.Buffer.String()
	endPos := max(0, min(pos+len(text), len(ns)))
	cpos := endPos
	if cpos > 0 {
		cpos = prevRuneStart(ns, cpos)
	}
	st.SetSelections(editor.Selection{Anchor: cpos, Head: cpos})
}

func (v *vimState) repeatLast(st *editor.State) {
	if st.Buffer == nil {
		return
	}
	if v.lastInsertEntry != 0 {
		entry := v.lastInsertEntry
		text := v.lastInsertText
		switch entry {
		case 's':
			v.deleteChar(st, false)
		case 'C':
			st.Run(editor.DeleteToLineEnd)
		case 'a':
			st.Run(editor.MoveRight)
		case 'I':
			st.Run(editor.MoveLineStart)
		case 'A':
			st.Run(editor.MoveLineEnd)
		case 'o':
			st.Run(editor.NewlineBelow)
		case 'O':
			st.Run(editor.NewlineAbove)
		}
		if text != "" {
			pos := st.Cursor()
			st.Select(pos, pos)
			st.Insert(text)
		}
		v.setMode(vimNormal)
		return
	}
	if v.lastKeys == "" || v.lastKeys == "." {
		return
	}
	keys := v.lastKeys
	for _, r := range keys {
		v.normalRune(st, r)
	}
}

// ---- Visual mode ----

func (v *vimState) enterVisual(st *editor.State, linewise bool) {
	cur := st.Cursor()
	v.pending = ""
	if linewise {
		v.mode = vimVisualLine
		line := st.CursorPos().Line
		v.lineAnchor, v.lineHead = line, line
		v.applyLineSelection(st)
	} else {
		v.mode = vimVisual
		st.SetSelections(editor.Selection{Anchor: cur, Head: cur})
	}
	vimModeSig.Set(v.modeName())
}

func (v *vimState) exitVisual(st *editor.State) {
	sel := st.Selection()
	head := sel.Head
	if v.mode == vimVisualLine {
		// keep the caret at the start of the selection like Vim
		head = sel.Start()
	}
	st.SetSelections(editor.Selection{Anchor: head, Head: head})
	v.setMode(vimNormal)
}

func (v *vimState) visualMotion(st *editor.State, cmd editor.Command) {
	if v.mode == vimVisualLine {
		line := v.lineHead
		switch cmd {
		case editor.SelectUp:
			line--
		case editor.SelectDown:
			line++
		default:
			return
		}
		if st.Buffer == nil {
			return
		}
		n := st.Buffer.LineCount()
		if line < 0 {
			line = 0
		}
		if line >= n {
			line = n - 1
		}
		v.lineHead = line
		v.applyLineSelection(st)
		return
	}
	st.Run(cmd)
}

func (v *vimState) visualRune(st *editor.State, r rune) {
	if v.pending == "g" {
		v.pending = ""
		if r == 'g' {
			if v.mode == vimVisualLine {
				v.lineHead = 0
				v.applyLineSelection(st)
			} else {
				v.visualMotion(st, editor.SelectDocStart)
			}
		}
		return
	}
	if v.mode == vimVisualLine {
		switch r {
		case 'j':
			v.visualMotion(st, editor.SelectDown)
			return
		case 'k':
			v.visualMotion(st, editor.SelectUp)
			return
		case 'g':
			v.pending = "g"
			return
		case 'G':
			if st.Buffer != nil {
				v.lineHead = st.Buffer.LineCount() - 1
				v.applyLineSelection(st)
			}
			return
		}
	}
	switch r {
	case 'h':
		v.visualMotion(st, editor.SelectLeft)
	case 'j':
		v.visualMotion(st, editor.SelectDown)
	case 'k':
		v.visualMotion(st, editor.SelectUp)
	case 'l':
		v.visualMotion(st, editor.SelectRight)
	case 'w':
		v.visualMotion(st, editor.SelectWordRight)
	case 'b':
		v.visualMotion(st, editor.SelectWordLeft)
	case 'e':
		v.visualMotion(st, editor.SelectWordRight)
	case '0', '^':
		v.visualMotion(st, editor.SelectLineStart)
	case '$':
		v.visualMotion(st, editor.SelectLineEnd)
	case 'G':
		v.visualMotion(st, editor.SelectDocEnd)
	case 'g':
		v.pending = "g"
	case 'd', 'x':
		sel := st.Selection()
		if v.mode == vimVisualLine {
			if !sel.Empty() {
				text := st.Buffer.String()
				a, b := max(0, min(sel.Start(), len(text))), min(sel.End(), len(text))
				v.storeRegister(strings.TrimSuffix(text[a:b], "\n"), true)
				deleteRange(st, sel.Start(), sel.End())
			}
			v.setMode(vimNormal)
		} else {
			if !sel.Empty() {
				v.deleteRange(st, sel.Start(), sel.End())
			}
			v.setMode(vimNormal)
		}
	case 'c', 's':
		sel := st.Selection()
		if !sel.Empty() {
			if v.mode == vimVisualLine {
				text := st.Buffer.String()
				a, b := max(0, min(sel.Start(), len(text))), min(sel.End(), len(text))
				v.storeRegister(strings.TrimSuffix(text[a:b], "\n"), true)
				deleteRange(st, sel.Start(), sel.End())
			} else {
				v.deleteRange(st, sel.Start(), sel.End())
			}
		}
		v.beginInsert(0)
		v.setMode(vimInsert)
	case 'y':
		sel := st.Selection()
		if !sel.Empty() {
			text := st.Buffer.String()
			a, b := max(0, min(sel.Start(), len(text))), min(sel.End(), len(text))
			if v.mode == vimVisualLine {
				v.storeRegister(strings.TrimSuffix(text[a:b], "\n"), true)
			} else {
				v.storeRegister(text[a:b], false)
			}
			st.Run(editor.Copy)
		}
		start := sel.Start()
		st.SetSelections(editor.Selection{Anchor: start, Head: start})
		v.setMode(vimNormal)
	case '>':
		st.Run(editor.Indent)
		v.exitVisual(st)
	case '<':
		st.Run(editor.Outdent)
		v.exitVisual(st)
	case 'o':
		if v.mode == vimVisualLine {
			v.lineAnchor, v.lineHead = v.lineHead, v.lineAnchor
			v.applyLineSelection(st)
		} else {
			sel := st.Selection()
			st.SetSelections(editor.Selection{Anchor: sel.Head, Head: sel.Anchor})
		}
	case 'v':
		if v.mode == vimVisualLine {
			v.mode = vimVisual
			vimModeSig.Set(v.modeName())
		} else {
			v.exitVisual(st)
		}
	case 'V':
		if v.mode == vimVisualLine {
			v.exitVisual(st)
			return
		}
		sel := st.Selection()
		a, b := st.Buffer.Pos(sel.Start()), st.Buffer.Pos(max(sel.End()-1, sel.Start()))
		v.mode = vimVisualLine
		v.lineAnchor, v.lineHead = a.Line, b.Line
		v.applyLineSelection(st)
		vimModeSig.Set(v.modeName())
	}
}

func (v *vimState) applyLineSelection(st *editor.State) {
	if st.Buffer == nil {
		return
	}
	lo, hi := v.lineAnchor, v.lineHead
	if lo > hi {
		lo, hi = hi, lo
	}
	n := st.Buffer.LineCount()
	if n == 0 {
		return
	}
	if lo < 0 {
		lo = 0
	}
	if hi >= n {
		hi = n - 1
	}
	start, _ := lineRange(st.Buffer, lo)
	_, end := lineRange(st.Buffer, hi)
	st.SetSelections(editor.Selection{Anchor: start, Head: end})
}

// ---- helpers ----

func deleteRange(st *editor.State, start, end int) {
	if end <= start || st.Buffer == nil {
		return
	}
	start = max(0, min(start, st.Buffer.Len()))
	end = max(start, min(end, st.Buffer.Len()))
	st.Select(start, end)
	st.Run(editor.Delete)
	st.SetSelections(editor.Selection{Anchor: start, Head: start})
}

func deleteLinesRange(st *editor.State, first, last int) {
	if st.Buffer == nil {
		return
	}
	n := st.Buffer.LineCount()
	if first < 0 {
		first = 0
	}
	if last >= n {
		last = n - 1
	}
	start, _ := lineRange(st.Buffer, first)
	_, end := lineRange(st.Buffer, last)
	deleteRange(st, start, end)
}

func lineStartOffset(b *editor.Buffer, line int) int {
	if b == nil {
		return 0
	}
	if line < 0 {
		line = 0
	}
	if line >= b.LineCount() {
		return b.Len()
	}
	return b.Offset(editor.Pos{Line: line, Col: 0})
}

func lineEndOffset(b *editor.Buffer, line int) int {
	if b == nil {
		return 0
	}
	if line < 0 {
		return 0
	}
	if line >= b.LineCount() {
		return b.Len()
	}
	return b.Offset(editor.Pos{Line: line, Col: len(b.Line(line))})
}

func lineRange(b *editor.Buffer, line int) (int, int) {
	if b == nil {
		return 0, 0
	}
	n := b.LineCount()
	if n == 0 {
		return 0, 0
	}
	if line < 0 {
		line = 0
	}
	if line >= n {
		line = n - 1
	}
	start := lineStartOffset(b, line)
	var end int
	if line+1 < n {
		end = lineStartOffset(b, line+1)
	} else {
		end = b.Len()
	}
	return start, end
}

func findCharInLine(st *editor.State, target rune, forward, till bool) {
	if st.Buffer == nil {
		return
	}
	p := st.CursorPos()
	line := st.Buffer.Line(p.Line)
	col := p.Col
	if col < 0 {
		col = 0
	}
	if col > len(line) {
		col = len(line)
	}
	found := -1
	if forward {
		for i := col; i < len(line); {
			r, sz := utf8.DecodeRuneInString(line[i:])
			if i > col && r == target {
				found = i
				break
			}
			i += sz
		}
		if found >= 0 && till {
			found = prevRuneStart(line, found)
		}
	} else {
		// collect rune starts before col
		var starts []int
		for i := 0; i < len(line); {
			r, sz := utf8.DecodeRuneInString(line[i:])
			if i < col && r == target {
				starts = append(starts, i)
			}
			i += sz
		}
		if len(starts) > 0 {
			found = starts[len(starts)-1]
			if till {
				found = nextRuneStart(line, found)
			}
		}
	}
	if found >= 0 {
		st.GoTo(editor.Pos{Line: p.Line, Col: found})
	}
}

func prevRuneStart(s string, i int) int {
	if i <= 0 {
		return 0
	}
	i--
	for i > 0 && !utf8.RuneStart(s[i]) {
		i--
	}
	return i
}

func nextRuneStart(s string, i int) int {
	if i >= len(s) {
		return len(s)
	}
	_, sz := utf8.DecodeRuneInString(s[i:])
	return min(len(s), i+sz)
}

func runeClass(r rune) int {
	if unicode.IsSpace(r) {
		return 0
	}
	if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
		return 1
	}
	return 2
}

func wordRange(text string, cur int, around bool) (int, int, bool) {
	if text == "" {
		return 0, 0, false
	}
	if cur < 0 {
		cur = 0
	}
	if cur > len(text) {
		cur = len(text)
	}
	rs := []rune(text)
	byteAt := make([]int, len(rs)+1)
	i := 0
	for j, r := range rs {
		byteAt[j] = i
		i += utf8.RuneLen(r)
	}
	byteAt[len(rs)] = len(text)
	ridx := 0
	for ridx < len(rs) && byteAt[ridx+1] <= cur {
		ridx++
	}
	if ridx >= len(rs) {
		ridx = len(rs) - 1
	}
	if byteAt[ridx] > cur && ridx > 0 {
		ridx--
	}
	cls := runeClass(rs[ridx])
	start, end := ridx, ridx+1
	for start > 0 && runeClass(rs[start-1]) == cls {
		start--
	}
	for end < len(rs) && runeClass(rs[end]) == cls {
		end++
	}
	if around {
		if cls != 0 {
			e2 := end
			for e2 < len(rs) && runeClass(rs[e2]) == 0 {
				e2++
			}
			if e2 > end {
				end = e2
			} else {
				for start > 0 && runeClass(rs[start-1]) == 0 {
					start--
				}
			}
		} else {
			// include the word following the whitespace
			e2 := end
			for e2 < len(rs) && runeClass(rs[e2]) == 0 {
				e2++
			}
			for e2 < len(rs) && runeClass(rs[e2]) != 0 {
				e2++
			}
			end = e2
		}
	}
	return byteAt[start], byteAt[end], true
}

func quoteRange(text string, cur int, quote rune, around bool) (int, int, bool) {
	if cur < 0 {
		cur = 0
	}
	if cur > len(text) {
		cur = len(text)
	}
	lineStart := strings.LastIndex(text[:cur], "\n") + 1
	lineEnd := strings.Index(text[cur:], "\n")
	if lineEnd < 0 {
		lineEnd = len(text)
	} else {
		lineEnd += cur
	}
	var pos []int
	for i := lineStart; i < lineEnd; {
		r, sz := utf8.DecodeRuneInString(text[i:])
		if r == quote {
			if i == 0 || text[i-1] != '\\' {
				pos = append(pos, i)
			}
		}
		i += sz
	}
	for k := 0; k+1 < len(pos); k += 2 {
		a, b := pos[k], pos[k+1]
		if cur >= a && cur <= b+1 {
			if around {
				return a, b + 1, true
			}
			return a + 1, b, true
		}
	}
	return 0, 0, false
}

func bracketRange(text string, cur int, open, close byte, around bool) (int, int, bool) {
	if cur < 0 {
		cur = 0
	}
	if cur > len(text) {
		cur = len(text)
	}
	openIdx := -1
	if cur < len(text) && text[cur] == open {
		openIdx = cur
	} else {
		depth := 0
		for i := min(cur, len(text)) - 1; i >= 0; i-- {
			if text[i] == close {
				depth++
			} else if text[i] == open {
				if depth == 0 {
					openIdx = i
					break
				}
				depth--
			}
		}
	}
	if openIdx < 0 {
		return 0, 0, false
	}
	depth := 0
	closeIdx := -1
	for i := openIdx + 1; i < len(text); i++ {
		if text[i] == open {
			depth++
		} else if text[i] == close {
			if depth == 0 {
				closeIdx = i
				break
			}
			depth--
		}
	}
	if closeIdx < 0 {
		return 0, 0, false
	}
	if around {
		return openIdx, closeIdx + 1, true
	}
	return openIdx + 1, closeIdx, true
}

func textObjectRange(st *editor.State, obj rune, around bool) (int, int, bool) {
	if st.Buffer == nil {
		return 0, 0, false
	}
	text := st.Buffer.String()
	cur := st.Cursor()
	switch obj {
	case 'w':
		return wordRange(text, cur, around)
	case '"', '\'', '`':
		return quoteRange(text, cur, obj, around)
	case '(', ')', 'b':
		return bracketRange(text, cur, '(', ')', around)
	case '{', '}', 'B':
		return bracketRange(text, cur, '{', '}', around)
	case '[', ']':
		return bracketRange(text, cur, '[', ']', around)
	case '<', '>':
		return bracketRange(text, cur, '<', '>', around)
	}
	return 0, 0, false
}
