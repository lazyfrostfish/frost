package appui

import (
	"sync"

	"github.com/egoist/mygo/ui"
)

// fontTerm is the monospace family of the terminal view: JetBrains Mono
// patched with Nerd Font glyphs so that starship's prompt icons render.
const fontTerm = "JetBrainsMono Nerd Font"

// fontMaple is the bundled Maple Mono family: a rounded, ligature-rich
// coding font offered alongside JetBrains Mono.
const fontMaple = "Maple Mono"

var termFontOnce sync.Once

// registerTermFonts registers the bundled Nerd Font faces. It is called
// lazily from ensureTermFonts; registering the same data again is harmless.
func registerTermFonts() {
	_ = ui.RegisterFont(mustAsset("fonts/JetBrainsMonoNerdFont-Regular.ttf"), fontTerm)
	_ = ui.RegisterFont(mustAsset("fonts/JetBrainsMonoNerdFont-Medium.ttf"), fontTerm)
	_ = ui.RegisterFont(mustAsset("fonts/JetBrainsMonoNerdFont-Italic.ttf"), fontTerm)
	_ = ui.RegisterFont(mustAsset("fonts/JetBrainsMonoNerdFont-Bold.ttf"), fontTerm)
	_ = ui.RegisterFont(mustAsset("fonts/JetBrainsMonoNerdFont-BoldItalic.ttf"), fontTerm)
	registerMapleFonts()
}

// ensureTermFonts registers the Nerd Font faces once, before the terminal
// view shapes its first row.
func ensureTermFonts() { termFontOnce.Do(registerTermFonts) }

var mapleFontOnce sync.Once

// registerMapleFonts registers the bundled Maple Mono faces. It is called
// with the Nerd Font registration and again with the extra theme fonts so
// Maple is available even when no terminal has been opened yet.
func registerMapleFonts() {
	mapleFontOnce.Do(func() {
		for _, f := range []string{
			"fonts/MapleMono-Regular.ttf",
			"fonts/MapleMono-Medium.ttf",
			"fonts/MapleMono-SemiBold.ttf",
			"fonts/MapleMono-Bold.ttf",
			"fonts/MapleMono-Italic.ttf",
			"fonts/MapleMono-BoldItalic.ttf",
		} {
			if b, err := assetBytes(f); err == nil {
				_ = ui.RegisterFont(b, fontMaple)
			}
		}
	})
}
