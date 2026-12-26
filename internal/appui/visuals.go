package appui

import (
	"fmt"
	"math"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ---- shared gradients (package variables: ui.GradientFill compares them by
// identity, so they must not be rebuilt on each render) ----

var (
	heroGradient = ui.LinearGradient{
		Angle: 115, Oklab: true,
		Stops: []ui.GradientStop{
			{At: 0, Color: s.Hex("#0D1738")},
			{At: 0.5, Color: s.Hex("#162766")},
			{At: 1, Color: s.Hex("#2B1E63")},
		},
	}
	heroGlowViolet = ui.RadialGradient{
		Radius: 250,
		Stops: []ui.GradientStop{
			{At: 0, Color: s.RGBA(167, 139, 250, 0.30)},
			{At: 0.55, Color: s.RGBA(139, 92, 246, 0.10)},
			{At: 1, Color: s.RGBA(139, 92, 246, 0)},
		},
	}
	heroGlowCyan = ui.RadialGradient{
		Radius: 220,
		Stops: []ui.GradientStop{
			{At: 0, Color: s.RGBA(56, 189, 248, 0.18)},
			{At: 1, Color: s.RGBA(56, 189, 248, 0)},
		},
	}
	brandGradient = ui.LinearGradient{
		Angle: 135, Oklab: true,
		From: s.Hex("#4F7DFF"), To: s.Hex("#8B5CF6"),
	}
	primaryGradient = ui.LinearGradient{
		Angle: 100, Oklab: true,
		From: s.Hex("#5B8CFF"), To: s.Hex("#7C5CFF"),
	}
	planetHaloGradient = ui.RadialGradient{
		Radius: 66,
		Stops: []ui.GradientStop{
			{At: 0, Color: s.RGBA(96, 165, 250, 0.55)},
			{At: 0.5, Color: s.RGBA(129, 140, 248, 0.22)},
			{At: 1, Color: s.RGBA(129, 140, 248, 0)},
		},
	}
	planetGradient = ui.RadialGradient{
		Center: ui.Point{X: 0.32, Y: 0.28}, Radius: 64, Oklab: true,
		Stops: []ui.GradientStop{
			{At: 0, Color: s.Hex("#E6F1FF")},
			{At: 0.26, Color: s.Hex("#8FBAFF")},
			{At: 0.62, Color: s.Hex("#4C7DFF")},
			{At: 1, Color: s.Hex("#1E39B4")},
		},
	}
	previewSelectedGradient = ui.LinearGradient{
		Angle: 90, Oklab: true,
		From: s.RGBA(53, 116, 240, 0.28), To: s.RGBA(139, 92, 246, 0.26),
	}
)

var monogramGradients = []ui.LinearGradient{
	{Angle: 135, Oklab: true, From: s.Hex("#5B8CFF"), To: s.Hex("#3158E0")},
	{Angle: 135, Oklab: true, From: s.Hex("#A077FF"), To: s.Hex("#6D3FE0")},
	{Angle: 135, Oklab: true, From: s.Hex("#2DD4BF"), To: s.Hex("#0F8F86")},
	{Angle: 135, Oklab: true, From: s.Hex("#FBBF24"), To: s.Hex("#D97706")},
	{Angle: 135, Oklab: true, From: s.Hex("#FB7185"), To: s.Hex("#E11D48")},
	{Angle: 135, Oklab: true, From: s.Hex("#38BDF8"), To: s.Hex("#0284C7")},
	{Angle: 135, Oklab: true, From: s.Hex("#4ADE80"), To: s.Hex("#16A34A")},
	{Angle: 135, Oklab: true, From: s.Hex("#FB923C"), To: s.Hex("#EA580C")},
}

// Colors used on the always-dark hero card.
var (
	heroTitleColor = s.Hex("#FFFFFF")
	heroTextColor  = s.RGBA(255, 255, 255, 0.76)
	heroFaintColor = s.RGBA(255, 255, 255, 0.56)
	heroLineColor  = s.RGBA(255, 255, 255, 0.18)
)

// ---- motion ----

var (
	motionFast = ui.Animate(&ui.Transition{
		Animation: ui.Animation{Duration: 120 * time.Millisecond},
		Colors:    true,
	})
	dialogMotion = ui.Animate(&ui.Transition{
		Animation: ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut},
		Colors:    true, Opacity: true, Radius: true, Shadow: true,
		ExitDuration: 130 * time.Millisecond, ExitEase: ui.EaseIn, ExitDelay: 10 * time.Millisecond,
	})
)

// ---- surfaces ----

// panelCard is a raised settings card inside a welcome island.
func panelCard(build func()) ui.Element {
	return ui.Column().
		Style(s.Width(s.Fill), s.Background(cFrame), s.BorderWidth(1), s.BorderColor(cBorderSubtle),
			s.Radius(12), s.Padding(18), s.Gap(0)).
		Children(build)
}

// dialogBackdrop is the dimming layer behind modal dialogs.
func dialogBackdropColor() s.Color {
	if isDarkTheme() {
		return s.RGBA(0, 0, 0, 0.56)
	}
	return s.RGBA(15, 23, 42, 0.38)
}

// dialogPanel applies Orbit's modal sheet look to a DialogBase panel.
func dialogPanel(backdrop, panel ui.Element, width float32) {
	backdrop.Style(s.Background(dialogBackdropColor()))
	panel.Style(
		s.Width(width),
		s.Padding(22),
		s.Gap(16),
		s.Radius(16),
		s.Background(cPopup),
		s.BorderWidth(1),
		s.BorderColor(cBorderStrong),
		s.Shadow(s.BoxShadow{X: 0, Y: 20, Blur: 56, Spread: -6, Color: s.RGBA(0, 0, 0, 0.55)}),
		dialogMotion,
		s.Enter(s.Opacity(0), s.Y(12), s.Scale(0.975)),
		s.Exit(s.Opacity(0), s.Y(4), s.Scale(0.965)),
	)
}

// dialogHeader is the icon tile, title and subtitle shared by dialogs.
func dialogHeader(icon, title, subtitle string, danger bool) ui.Element {
	iconColor := cAccent
	tileBg := cSelected
	if danger {
		iconColor = cDanger
		tileBg = s.RGBA(224, 82, 82, 0.16)
	}
	return ui.Row().Style(s.Gap(13), s.Align(s.Center)).Children(func() {
		ui.Box().
			Style(s.Width(40), s.Height(40), s.Radius(11), s.Background(tileBg),
				s.Align(s.Center), s.Justify(s.Center), s.BorderWidth(1), s.BorderColor(cBorderSubtle)).
			Children(func() {
				iconEl(icon, 19, iconColor)
			})
		ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
			ui.Text(title).
				Style(s.FontSize(16), s.FontWeight(s.Semibold), s.TextColor(cTextStrong), s.LetterSpacing(-0.1))
			ui.Text(subtitle).
				Style(s.FontSize(11.5), s.TextColor(cTextMuted), s.NoWrap(true), s.Ellipsis("…"))
		})
	})
}

// dialogFoot is the right-aligned button row at the bottom of a dialog.
func dialogFoot(build func()) ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.Align(s.Center), s.MarginTop(2)).Children(build)
}

// dialogFieldLabel is a small label above an input.
func dialogFieldLabel(label string) ui.Element {
	return ui.Text(label).
		Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(cTextSecond), s.MarginBottom(6))
}

// buttonPrimary is the accent call-to-action button of dialogs and pages.
func buttonPrimary(label string, onClick func()) ui.Element {
	return ui.Box().
		Style(s.Height(34), s.PaddingX(18), s.Radius(8), s.Background(cAccent),
			s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(cAccentHover)), s.Pressed(s.Background(cAccentPress)),
			s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 8, Color: s.RGBA(53, 116, 240, 0.32)}),
			motionFast).
		OnClick(onClick).
		Children(func() {
			ui.Text(label).Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(cWhite))
		})
}

// buttonSecondary is the neutral button used beside buttonPrimary.
func buttonSecondary(icon, label string, onClick func()) ui.Element {
	el := ui.Box().
		Style(s.Height(34), s.PaddingX(14), s.Radius(8), s.Background(cElev),
			s.BorderWidth(1), s.BorderColor(cBorder),
			s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(cHover)), s.Pressed(s.Background(cHoverStrong)), motionFast).
		OnClick(onClick)
	if icon != "" {
		el.Children(func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				iconEl(icon, 13, cTextSecond)
				ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(cText))
			})
		})
	} else {
		el.Children(func() {
			ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(cText))
		})
	}
	return el
}

// buttonDanger is the destructive confirmation button.
func buttonDanger(label string, onClick func()) ui.Element {
	return ui.Box().
		Style(s.Height(34), s.PaddingX(18), s.Radius(8), s.Background(cDanger),
			s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
			s.Hover(s.Opacity(0.9)), s.Pressed(s.Opacity(0.82)), motionFast).
		OnClick(onClick).
		Children(func() {
			ui.Text(label).Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(cWhite))
		})
}

// checkRow is a full-width toggle row with a custom check box.
func checkRow(sig *ui.Signal[bool], title, hint string) ui.Element {
	return ui.Row().
		Style(s.Width(s.Fill), s.Padding(11, 12), s.Radius(10), s.Background(cInput),
			s.BorderWidth(1), s.BorderColor(cBorderSubtle), s.Gap(11), s.Align(s.Center),
			s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), motionFast).
		OnClick(func() { sig.Set(!sig.Peek()) }).
		Children(func() {
			ui.Box().
				Style(s.Width(18), s.Height(18), s.Radius(5), s.Align(s.Center), s.Justify(s.Center),
					s.Dynamic(func() s.Attr {
						if sig.Get() {
							return s.Background(cAccent)
						}
						return s.Background(s.Transparent)
					}),
					s.BorderWidth(1.5),
					s.Dynamic(func() s.Attr {
						if sig.Get() {
							return s.BorderColor(cAccent)
						}
						return s.BorderColor(cBorderStrong)
					}),
					motionFast).
				Children(func() {
					iconElDyn("check", 12, func() s.Color {
						if sig.Get() {
							return cWhite
						}
						return s.Transparent
					})
				})
			ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
				ui.Text(title).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(cText))
				if hint != "" {
					ui.Text(hint).Style(s.FontSize(11), s.TextColor(cTextFaint))
				}
			})
		})
}

// ---- controls ----

type segOption[T comparable] struct {
	value T
	label string
}

// segControl is a segmented pill control bound to a signal.
func segControl[T comparable](sel *ui.Signal[T], opts []segOption[T]) ui.Element {
	const h float32 = 32
	return ui.Row().
		Style(s.Height(h), s.Padding(3), s.Gap(2), s.Radius(9), s.Background(cInput),
			s.BorderWidth(1), s.BorderColor(cBorder), s.Align(s.Center)).
		Children(func() {
			for _, o := range opts {
				o := o
				ui.Box().
					Style(s.Height(h-6), s.PaddingX(12), s.Radius(6),
						s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
						s.Dynamic(func() s.Attr {
							if sel.Get() == o.value {
								return s.Background(cSelected)
							}
							return s.Background(s.Transparent)
						}),
						s.Hover(s.Background(cHover)), motionFast).
					OnClick(func() { sel.Set(o.value) }).
					Children(func() {
						ui.Text(o.label).
							Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.NoWrap(true),
								s.Dynamic(func() s.Attr {
									if sel.Get() == o.value {
										return s.TextColor(cTextStrong)
									}
									return s.TextColor(cTextMuted)
								}))
					})
			}
		})
}

// numericStepper is a compact minus / value / plus control.
func numericStepper(sig *ui.Signal[float64], lo, hi, step float64, format string) ui.Element {
	adjust := func(d float64) {
		v := sig.Peek() + d*step
		v = math.Max(lo, math.Min(hi, v))
		v = math.Round(v*1000) / 1000
		sig.Set(v)
	}
	stepBtn := func(icon string, onClick func()) ui.Element {
		return ui.Box().
			Style(s.Width(28), s.Height(30), s.Radius(7), s.Align(s.Center), s.Justify(s.Center),
				s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)),
				s.Pressed(s.Background(cHoverStrong)), motionFast).
			OnClick(onClick).
			Children(func() { iconEl(icon, 12, cTextSecond) })
	}
	return ui.Row().
		Style(s.Height(32), s.Radius(8), s.Background(cInput), s.BorderWidth(1), s.BorderColor(cBorder),
			s.Align(s.Center)).
		Children(func() {
			stepBtn("minus", func() { adjust(-1) })
			ui.Box().
				Style(s.Width(54), s.Height(30), s.Align(s.Center), s.Justify(s.Center)).
				Children(func() {
					ui.Text(func() string {
						return fmt.Sprintf(format, sig.Get())
					}).Style(s.FontSize(11.5), s.Font(fontMono), s.TextColor(cTextStrong))
				})
			stepBtn("plus", func() { adjust(1) })
		})
}

// keyCap renders one keyboard key like a keycap chip.
func keyCap(label string) ui.Element {
	return ui.Box().
		Style(s.MinWidth(22), s.Height(21), s.PaddingX(6), s.Radius(5), s.Background(cInput),
			s.BorderWidth(1), s.BorderColor(cBorderStrong), s.Align(s.Center), s.Justify(s.Center),
			s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 0, Color: s.RGBA(0, 0, 0, 0.28)})).
		Children(func() {
			ui.Text(label).
				Style(s.FontSize(10), s.FontWeight(s.Medium), s.Font(fontMono), s.TextColor(cTextSecond))
		})
}

// keyCaps splits "Ctrl+Shift+P" into keycap chips.
func keyCaps(combo string) ui.Element {
	parts := strings.Split(combo, "+")
	return ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
		for _, p := range parts {
			keyCap(p)
		}
	})
}
