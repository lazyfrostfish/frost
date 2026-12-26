package appui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Layout tokens shared by the workbench chrome and panels. Keeping them in
// one place keeps row heights, spacing and radii consistent as components
// are refined.
const (
	spaceXS float32 = 4
	spaceSM float32 = 8
	spaceMD float32 = 12
	spaceLG float32 = 16

	radiusXS float32 = 5
	radiusSM float32 = 6
	radiusMD float32 = 8
	radiusLG float32 = 10
)

// Density-adjusted chrome metrics. applyDensityVars updates them when the
// user switches between compact, comfortable and spacious layouts.
var (
	explorerRowHeight   float32 = 26
	explorerIndent      float32 = 14
	densityTitleHeight  float32 = 40
	densityStatusHeight float32 = 30
	densityHeaderHeight float32 = 34
)

func applyDensityVars(name string) {
	switch name {
	case "compact":
		explorerRowHeight = 22
		densityTitleHeight = 34
		densityStatusHeight = 26
		densityHeaderHeight = 30
	case "spacious":
		explorerRowHeight = 30
		densityTitleHeight = 46
		densityStatusHeight = 34
		densityHeaderHeight = 38
	default:
		explorerRowHeight = 26
		densityTitleHeight = 40
		densityStatusHeight = 30
		densityHeaderHeight = 34
	}
}

// Motion presets for the interface. Colors and surfaces ease on the short
// preset; panels and overlays use the longer one. All transitions honor
// ui.MotionReduced / the desktop reduce-motion preference.
var (
	uiMotionFast = ui.Animate(&ui.Transition{
		Animation: ui.Animation{Duration: 90 * time.Millisecond, Ease: ui.EaseOut},
		Colors:    true,
	})
	uiMotionPanel = ui.Animate(&ui.Transition{
		Animation: ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut},
		Colors:    true,
		Opacity:   true,
		Radius:    true,
		Shadow:    true,
	})
)

// iconButtonBase is the accessible base of flat icon buttons: it is
// focusable, named for assistive technology, activates on click / Enter /
// Space, and shares the hover, pressed and focus-ring treatment. A disabled
// button keeps the hover/press feedback off (mygo drops those states once
// disabled) and shows its icon/text muted through the Disabled style, so it
// never looks active.
func iconButtonBase(label string, w, h, radius float32, onClick func(), children func()) ui.Element {
	return ui.ButtonBase().
		Label(label).
		Tooltip(label).
		OnClick(onClick).
		Style(s.Width(w), s.Height(h), s.Radius(radius), s.Cursor(s.CursorPointer),
			s.Background(s.Transparent), s.Hover(s.Background(cHover)),
			s.Pressed(s.Background(cHoverStrong)), uiMotionFast,
			s.Disabled(s.Background(s.Transparent), s.TextColor(cTextMuted), s.Opacity(0.38), s.Cursor(s.CursorDefault))).
		Children(children)
}
