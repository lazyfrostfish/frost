package appui

import (
	"orbit/assets"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
)

var (
	iconMu    sync.Mutex
	iconCache = map[string]*ui.SVG{}
	// expuiCache maps an ExpUI base path plus variant to the embedded file
	// that exists, so the per-row icon lookup never touches the FS twice.
	expuiCache = map[string]string{}
)

// ico returns the parsed SVG of the icon name, parsed once. Names starting
// with "expui/" address the bundled JetBrains ExpUI icon sets (for example
// "expui/fileTypes/go_dark"), everything else is a Lucide-style icon of
// assets/icons.
//
// The parse happens outside the lock so the start-up preloader and a view
// build can parse different icons at the same time.
func ico(name string) *ui.SVG {
	iconMu.Lock()
	v, ok := iconCache[name]
	iconMu.Unlock()
	if ok {
		return v
	}
	key := name
	var b []byte
	var err error
	if strings.HasPrefix(name, "expui/") {
		b, err = assets.FS.ReadFile(name + ".svg")
		if err != nil {
			key = "expui/fileTypes/unknown_dark"
			b = mustAsset(key + ".svg")
		}
	} else {
		b, err = assets.FS.ReadFile("icons/" + name + ".svg")
		if err != nil {
			key = "file"
			b = mustAsset("icons/file.svg")
		}
	}
	tp := time.Now()
	parsed := ui.MustParseSVG(normalizeIconStroke(key, b))
	trace("ico %s parsed in %.1fms (%d bytes)", key, float64(time.Since(tp).Microseconds())/1000, len(b))
	iconMu.Lock()
	if cur, ok := iconCache[key]; ok {
		iconMu.Unlock()
		return cur
	}
	iconCache[key] = parsed
	iconMu.Unlock()
	return parsed
}

// normalizeIconStroke makes Lucide-style chrome icons sit closer to the
// JetBrains ExpUI weight at 16 DIP. ExpUI icons keep their baked strokes.
func normalizeIconStroke(name string, b []byte) []byte {
	if strings.HasPrefix(name, "expui/") {
		return b
	}
	return []byte(strings.ReplaceAll(string(b), `stroke-width="2"`, `stroke-width="1.5"`))
}

// expuiBase resolves an ExpUI icon path without the theme variant, such as
// "nodes/folder" or "openidea/fileTypes/go", to the embedded variant that
// matches the active theme (the _dark file for dark palettes). Icons that
// only ship one variant fall back to it.
func expuiBase(base string) string {
	dark := isDarkTheme()
	ck := base + "|d"
	if !dark {
		ck = base + "|l"
	}
	iconMu.Lock()
	if p, ok := expuiCache[ck]; ok {
		iconMu.Unlock()
		return p
	}
	iconMu.Unlock()
	candidates := []string{base, base + "_dark"}
	if dark {
		candidates = []string{base + "_dark", base}
	}
	found := "expui/fileTypes/unknown_dark"
	for _, c := range candidates {
		if _, err := assets.FS.ReadFile("expui/" + c + ".svg"); err == nil {
			found = "expui/" + c
			break
		}
	}
	iconMu.Lock()
	expuiCache[ck] = found
	iconMu.Unlock()
	return found
}

// isDarkTheme reports whether the active palette is dark so ExpUI icons
// pick their dark or light variant.
func isDarkTheme() bool {
	p, ok := themePalettes[appliedThemeName]
	return !ok || !p.light
}

// logo returns the Orbit app mark.
func logo() *ui.SVG { return ico("orbit-app") }
