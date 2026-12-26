package appui

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// sliceSignal is a signal over a slice that wakes its readers when the
// slice is replaced (a copy on write, not an append into the same array).
func sliceSignal[T any](v []T) *ui.Signal[[]T] {
	return ui.NewSignalFunc(v, func(a, b []T) bool {
		return len(a) == len(b) && (len(a) == 0 || &a[0] == &b[0])
	})
}

// appendCopy returns src with v added, in a fresh array so that signals
// over it see a new value.
func appendCopy[T any](src []T, v T) []T {
	out := make([]T, len(src)+1)
	copy(out, src)
	out[len(src)] = v
	return out
}

func nowStamp() string {
	return time.Now().Format("15:04:05")
}

func copyText(s string) {
	ui.Current().WriteClipboard(s)
}

// reveal opens the system file manager at path.
func reveal(path string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", "/select,", path)
	case "darwin":
		cmd = exec.Command("open", "-R", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	_ = cmd.Start()
}

// imageEl renders a colored icon with its own SVG colors. ExpUI icons use
// JetBrains baked palette, so they must not go through ui.Icon (which
// monochromes the SVG with the text color).
func imageEl(name string, size float32) ui.Element {
	return ui.Image(ico(name)).Style(s.Width(size), s.Height(size))
}

// iconEl draws an icon. ExpUI paths render in their own colors, Lucide
// names stay monochrome and take the given color.
func iconEl(name string, size float32, color s.Color) ui.Element {
	if strings.HasPrefix(name, "expui/") {
		return imageEl(name, size)
	}
	return ui.Icon(ico(name)).Style(s.Width(size), s.Height(size), s.TextColor(color))
}

// iconElDyn is iconEl with a color read at style time, so a signal change
// recolors the icon without rebuilding its parent.
func iconElDyn(name string, size float32, color func() s.Color) ui.Element {
	if strings.HasPrefix(name, "expui/") {
		return imageEl(name, size)
	}
	return ui.Icon(ico(name)).Style(s.Width(size), s.Height(size), s.Dynamic(func() s.Attr {
		return s.TextColor(color())
	}))
}

// expuiAlias maps tool-window stripe and chrome icon names to the ExpUI
// sets, matching the icon mapping of the OpenIDEA reference app.
var expuiAlias = map[string]string{
	"folder":           "toolwindows/project@20x20",
	"git-branch":       "toolwindows/vcs@20x20",
	"list-tree":        "toolwindows/structure@20x20",
	"more-horizontal":  "general/moreHorizontal@20x20",
	"play":             "toolwindows/run@20x20",
	"square-terminal":  "toolwindows/terminal@20x20",
	"circle-x":         "toolwindows/problems@20x20",
	"bell":             "toolwindows/notifications@20x20",
	"search":           "general/search@20x20",
	"settings":         "general/settings@20x20",
	"refresh-cw":       "general/refresh",
	"x":                "general/close",
	"plus":             "general/add",
	"minus":            "general/remove",
	"chevron-down":     "general/chevronDown",
	"chevron-up":       "general/chevronUp",
	"chevron-left":     "general/chevronLeft",
	"chevron-right":    "general/chevronRight",
	"lock":             "general/locked",
	"terminal":         "toolwindows/terminal@20x20",
	"panel-left":       "general/layout",
	"bug":              "toolwindows/debug@20x20",
	"trash-2":          "general/delete",
	"folder-open":      "toolwindows/project@20x20",
	"file-plus":        "general/add",
	"sparkles":         "openidea/toolwindows/agents",
	"info":             "openidea/general/help",
	"folder-fill":      "nodes/folder",
	"folder-open-fill": "nodes/folder",
}

// chromeIcon resolves an icon name to an ExpUI icon when one exists in
// the alias table, leaving the Lucide name untouched otherwise.
func chromeIcon(name string) string {
	if base, ok := expuiAlias[name]; ok {
		return expuiBase(base)
	}
	return name
}

// stripeButton is a flat, square icon button of the tool window stripes.
func (a *App) stripeButton(name string, active func() bool, tooltip string, onClick func()) ui.Element {
	return ui.ButtonBase().
		Label(tooltip).
		Tooltip(tooltip).
		OnClick(onClick).
		Style(s.Width(32), s.Height(32), s.Radius(radiusMD),
			s.Dynamic(func() s.Attr {
				if active() {
					return s.Background(cElev)
				}
				return s.Background(s.Transparent)
			}),
			s.Hover(s.Background(cHover)),
			s.Pressed(s.Background(cHoverStrong)),
			uiMotionFast).
		Children(func() {
			iconElDyn(chromeIcon(name), 20, func() s.Color {
				if active() {
					return cTextStrong
				}
				return cIcon
			})
		})
}

// toolButton is a 26 DIP square icon button used in panel headers and the
// title bar.
func toolButton(name string, tooltip string, disabled bool, onClick func()) ui.Element {
	iconColor := cIcon
	if disabled {
		iconColor = cTextMuted
	}
	el := iconButtonBase(tooltip, 26, 26, radiusSM, onClick, func() {
		iconEl(chromeIcon(name), 16, iconColor)
	})
	if disabled {
		el = el.Disabled(true)
	}
	return el
}

// pill is a small rounded label, as the counters of the status bar.
func pill(text func() string, color s.Color) ui.Element {
	return ui.Box().
		Style(s.Padding(0, 6), s.Height(20), s.Radius(5), s.Align(s.Center), s.Background(color)).
		Children(func() {
			ui.Text(text).Style(s.FontSize(11), s.TextColor(cText))
		})
}

// separator is a one DIP vertical line.
func separator() ui.Element {
	return ui.Box().Style(s.Width(1), s.Height(16), s.Background(cBorderStrong))
}

var _ = fmt.Sprint
