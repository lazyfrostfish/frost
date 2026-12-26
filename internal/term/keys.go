package term

import "github.com/egoist/mygo/ui"

// isTypingKey reports whether the key produces text on its own (letters,
// digits, punctuation and space, with Shift at most). Those go through the
// text input client so the layout and input methods decide the characters.
func isTypingKey(ev ui.KeyEvent) bool {
	if ev.Mods&^(ui.Shift) != 0 {
		return false
	}
	_, ok := typedChar(ev)
	return ok
}

// keySequence maps a key event to its xterm escape sequence or control byte.
func keySequence(ev ui.KeyEvent) (string, bool) {
	// Ctrl+letter → control characters; Alt prefixes ESC.
	ctrl := ev.Mods&ui.Ctrl != 0
	alt := ev.Mods&ui.Alt != 0
	shift := ev.Mods&ui.Shift != 0

	prefix := ""
	if alt {
		prefix = "\x1b"
	}

	switch ev.Key {
	case ui.KeyEnter:
		return prefix + "\r", true
	case ui.KeyTab:
		if shift {
			return prefix + "\x1b[Z", true
		}
		return prefix + "\t", true
	case ui.KeyBackspace:
		return prefix + "\x7f", true
	case ui.KeyEscape:
		return prefix + "\x1b", true
	case ui.KeyUp:
		return prefix + "\x1b[A", true
	case ui.KeyDown:
		return prefix + "\x1b[B", true
	case ui.KeyRight:
		return prefix + "\x1b[C", true
	case ui.KeyLeft:
		return prefix + "\x1b[D", true
	case ui.KeyHome:
		return prefix + "\x1b[H", true
	case ui.KeyEnd:
		return prefix + "\x1b[F", true
	case ui.KeyPageUp:
		return prefix + "\x1b[5~", true
	case ui.KeyPageDown:
		return prefix + "\x1b[6~", true
	case ui.KeyDelete:
		return prefix + "\x1b[3~", true
	case ui.KeyInsert:
		return prefix + "\x1b[2~", true
	case ui.KeyF1:
		return prefix + "\x1bOP", true
	case ui.KeyF2:
		return prefix + "\x1bOQ", true
	case ui.KeyF3:
		return prefix + "\x1bOR", true
	case ui.KeyF4:
		return prefix + "\x1bOS", true
	case ui.KeyF5:
		return prefix + "\x1b[15~", true
	case ui.KeyF6:
		return prefix + "\x1b[17~", true
	case ui.KeyF7:
		return prefix + "\x1b[18~", true
	case ui.KeyF8:
		return prefix + "\x1b[19~", true
	case ui.KeyF9:
		return prefix + "\x1b[20~", true
	case ui.KeyF10:
		return prefix + "\x1b[21~", true
	case ui.KeyF11:
		return prefix + "\x1b[23~", true
	case ui.KeyF12:
		return prefix + "\x1b[24~", true
	}
	// Ctrl+letter → C0 control (Ctrl+C, Ctrl+D, Ctrl+L…)
	if ctrl && ev.Key >= ui.KeyA && ev.Key <= ui.KeyZ {
		return prefix + string(rune(int(ev.Key)-int(ui.KeyA)+1)), true
	}
	// Ctrl+2 → NUL, Ctrl+4..7 → FS GS RS US, Ctrl+/ → US, Ctrl+~ → US.
	if ctrl {
		switch ev.Key {
		case ui.Key2:
			return prefix + "\x00", true
		case ui.Key4:
			return prefix + "\x1c", true
		case ui.Key5:
			return prefix + "\x1d", true
		case ui.Key6:
			return prefix + "\x1e", true
		case ui.Key7:
			return prefix + "\x1f", true
		case ui.KeySlash:
			return prefix + "\x1f", true
		case ui.KeyBackquote:
			return prefix + "\x1e", true
		case ui.KeySpace:
			return prefix + "\x00", true
		}
	}
	// Printable characters: letters, digits, punctuation, space.
	if ch, ok := typedChar(ev); ok {
		return prefix + ch, true
	}
	return "", false
}

// typedChar renders a printable key as its character, honoring Shift and
// the US-layout punctuation shifted forms.
func typedChar(ev ui.KeyEvent) (string, bool) {
	shift := ev.Mods&ui.Shift != 0
	switch ev.Key {
	case ui.KeySpace:
		return " ", true
	case ui.KeyEnter, ui.KeyTab, ui.KeyBackspace, ui.KeyEscape:
		return "", false // handled as sequences
	}
	if ev.Key >= ui.KeyA && ev.Key <= ui.KeyZ {
		if shift {
			return string(rune('A' + int(ev.Key-ui.KeyA))), true
		}
		return string(rune('a' + int(ev.Key-ui.KeyA))), true
	}
	if ev.Key >= ui.Key0 && ev.Key <= ui.Key9 {
		if !shift {
			return string(rune('0' + int(ev.Key-ui.Key0))), true
		}
		shifted := map[ui.Key]string{
			ui.Key1: "!", ui.Key2: "@", ui.Key3: "#", ui.Key4: "$", ui.Key5: "%",
			ui.Key6: "^", ui.Key7: "&", ui.Key8: "*", ui.Key9: "(", ui.Key0: ")",
		}
		return shifted[ev.Key], true
	}
	punct := map[ui.Key][2]string{
		ui.KeyMinus:        {"-", "_"},
		ui.KeyEqual:        {"=", "+"},
		ui.KeyBracketLeft:  {"[", "{"},
		ui.KeyBracketRight: {"]", "}"},
		ui.KeyBackslash:    {"\\", "|"},
		ui.KeySemicolon:    {";", ":"},
		ui.KeyQuote:        {"'", "\""},
		ui.KeyComma:        {",", "<"},
		ui.KeyPeriod:       {".", ">"},
		ui.KeySlash:        {"/", "?"},
		ui.KeyBackquote:    {"`", "~"},
	}
	if p, ok := punct[ev.Key]; ok {
		if shift {
			return p[1], true
		}
		return p[0], true
	}
	return "", false
}
