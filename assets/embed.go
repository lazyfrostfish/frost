// Package assets embeds the fonts, icons, ExpUI file-type icons and logo
// the native Orbit UI draws.
package assets

import "embed"

// FS holds fonts/*.ttf, icons/*.svg, the app icons under icons/app.*, logo/*.svg
// and the JetBrains ExpUI subsets under expui/.
//
//go:embed fonts icons logo expui
var FS embed.FS
