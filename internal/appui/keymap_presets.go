package appui

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// keymapPreset is one built-in keymap offered in the settings, the gear
// menu and the welcome page.
type keymapPreset struct {
	ID    string
	Label string
}

var builtInKeymaps = []keymapPreset{
	{"default", "Orbit 默认"},
	{"vscode", "VSCode"},
	{"idea", "IntelliJ IDEA"},
	{"vim", "Vim"},
	{"neovim", "Neovim"},
	{"helix", "Helix"},
}

func keymapOptionIDs() []string {
	ids := make([]string, len(builtInKeymaps))
	for i, k := range builtInKeymaps {
		ids[i] = k.ID
	}
	return ids
}

func keymapLabel(id string) string {
	for _, k := range builtInKeymaps {
		if k.ID == id {
			return k.Label
		}
	}
	return id
}

func validBuiltInKeymap(id string) bool {
	for _, k := range builtInKeymaps {
		if k.ID == id {
			return true
		}
	}
	return false
}

// isModalKeymap reports whether the keymap is handled by a modal input
// state machine instead of a static editor binding overlay.
func isModalKeymap(id string) bool {
	return id == "vim" || id == "neovim" || id == "helix"
}

// primaryMod is the platform's primary modifier for editor bindings, as
// mygo's default editor bindings use it: Command on macOS, Control elsewhere.
func primaryMod() ui.Modifiers {
	if ui.Cmd == ui.Super {
		return ui.Super
	}
	return ui.Ctrl
}

// editorBindingsFor returns the binding overlay for the selected keymap.
// A nil result keeps mygo's own default code-editor bindings. Bindings in
// the returned slice take precedence over the defaults, key by key.
func editorBindingsFor(name string) []editor.Binding {
	if km, ok := lookupCustomKeymap(name); ok {
		return km.Bindings
	}
	ctrl, alt, sh := primaryMod(), ui.Alt, ui.Shift
	bind := func(mods ui.Modifiers, key ui.Key, cmd editor.Command) editor.Binding {
		return editor.Binding{Mods: mods, Key: key, Command: cmd}
	}
	switch name {
	case "vscode":
		return []editor.Binding{
			bind(ctrl, ui.KeyD, editor.SelectNext),
			bind(ctrl|sh, ui.KeyL, editor.SelectAllMatches),
			bind(ctrl|sh, ui.KeyK, editor.DeleteLine),
			bind(alt, ui.KeyUp, editor.MoveLinesUp),
			bind(alt, ui.KeyDown, editor.MoveLinesDown),
			bind(alt|sh, ui.KeyUp, editor.DuplicateLinesUp),
			bind(alt|sh, ui.KeyDown, editor.DuplicateLinesDown),
			bind(ctrl, ui.KeySlash, editor.ToggleComment),
			bind(ctrl, ui.KeyH, editor.FindReplace),
			bind(ctrl, ui.KeyF, editor.Find),
			bind(ctrl, ui.KeyG, editor.GoToLine),
			bind(ctrl|alt, ui.KeyUp, editor.AddCursorAbove),
			bind(ctrl|alt, ui.KeyDown, editor.AddCursorBelow),
			bind(alt, ui.KeyZ, editor.ToggleSoftWrap),
		}
	case "idea":
		return []editor.Binding{
			bind(ctrl, ui.KeyD, editor.DuplicateLinesDown),
			bind(ctrl, ui.KeyY, editor.DeleteLine),
			bind(ctrl, ui.KeyW, editor.SelectLarger),
			bind(ctrl|sh, ui.KeyW, editor.SelectSmaller),
			bind(alt, ui.KeyJ, editor.SelectNext),
			bind(ctrl|sh|alt, ui.KeyJ, editor.SelectAllMatches),
			bind(ctrl, ui.KeyR, editor.FindReplace),
			bind(ctrl, ui.KeyF, editor.Find),
			bind(ctrl, ui.KeyG, editor.GoToLine),
			bind(alt|sh, ui.KeyUp, editor.MoveLinesUp),
			bind(alt|sh, ui.KeyDown, editor.MoveLinesDown),
			bind(ctrl, ui.KeySlash, editor.ToggleComment),
			bind(ctrl|sh, ui.KeySlash, editor.ToggleBlockComment),
			bind(alt, ui.KeyEnter, editor.ShowCompletions),
			bind(ctrl|alt, ui.KeyUp, editor.AddCursorAbove),
			bind(ctrl|alt, ui.KeyDown, editor.AddCursorBelow),
		}
	case "vim", "neovim", "helix":
		// Modal Normal/Insert layers are handled by vim.go (Vim / Neovim)
		// and helix.go (Helix); keep the default control shortcuts (save,
		// find, etc).
		return nil
	}
	return nil
}
