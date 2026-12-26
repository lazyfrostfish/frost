package appui

import (
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// fontFamiliesSig caches the system + bundled font families. Querying the
// system's fonts can take tens of milliseconds, so it runs once off the UI
// thread and the combobox populates as the list arrives.
var (
	fontFamiliesSig  = ui.NewSignalFunc([]ui.FontFamily(nil), nil)
	fontFamiliesOnce sync.Once
)

func loadFontFamilies() {
	fontFamiliesOnce.Do(func() {
		safeGo("appui goroutine", func() {
			list := ui.FontFamilies()
			postUI(func() {
				fontFamiliesSig.Set(list)
			})
		})
	})
}

// fontFamilyNames returns the cached family names, optionally limited to
// monospaced faces (plus any currently selected family so it stays visible).
func fontFamilyNames(monoOnly bool, keep string) []string {
	loadFontFamilies()
	var out []string
	for _, f := range fontFamiliesSig.Peek() {
		if f.Name == "" {
			continue
		}
		if monoOnly && !f.Monospaced && !strings.EqualFold(f.Name, keep) {
			continue
		}
		out = append(out, f.Name)
	}
	// Ensure the selected/default families exist in the list even before
	// the system list arrives.
	for _, name := range []string{keep, "JetBrains Mono", fontMaple, "JetBrainsMono Nerd Font", "Inter"} {
		if name == "" || (monoOnly && name == "Inter") {
			continue
		}
		found := false
		for _, n := range out {
			if strings.EqualFold(n, name) {
				found = true
				break
			}
		}
		if !found {
			out = append([]string{name}, out...)
		}
	}
	return out
}

// fontPicker renders a searchable font family combobox bound to sig. With
// monoOnly only monospaced families are listed. The user may also type a
// family name manually.
func fontPicker(sig *ui.Signal[string], monoOnly bool, def string) ui.Element {
	cb := ui.ComboboxBase(sig)
	cb.Input.Label("字体").
		Placeholder(def).
		Style(s.Width(190), s.Height(30), s.MinHeight(0), s.PaddingX(9), s.PaddingY(0), s.Radius(6),
			s.Background(cInput), s.BorderWidth(1), s.BorderColor(cBorder), s.FontSize(12), s.TextColor(cText))
	cb.Popup(func(panel ui.Element) {
		panel.Style(s.Width(270), s.MaxHeight(320), s.Padding(4), s.Radius(9), s.Background(cPopup),
			s.BorderWidth(1), s.BorderColor(cBorder), s.Shadow(popupShadow), s.Overflow(s.Clip))
		list := func() []string {
			q := strings.ToLower(strings.TrimSpace(cb.Filter()))
			keep := sig.Get()
			fontFamiliesSig.Get()
			names := fontFamilyNames(monoOnly, keep)
			out := make([]string, 0, len(names))
			for _, name := range names {
				if q != "" && !strings.Contains(strings.ToLower(name), q) {
					continue
				}
				out = append(out, name)
				if len(out) >= 120 {
					break
				}
			}
			return out
		}
		ui.For(list, func(name string) string { return name }, func(name string) {
			cb.Item(name).
				Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(30), s.PaddingLeft(9), s.PaddingRight(9),
					s.Gap(8), s.Align(s.Center), s.Radius(5), s.Background(s.Transparent), s.BorderWidth(0),
					s.Cursor(s.CursorPointer), s.Checked(s.Background(cSelected)), s.Hover(s.Background(cHover))).
				Children(func() {
					iconElDyn("type", 13, func() s.Color {
						if strings.EqualFold(name, sig.Get()) {
							return cAccent
						}
						return cTextMuted
					})
					ui.Text(name).Style(s.Grow(1), s.MinWidth(0), s.FontSize(12), s.TextColor(cText),
						s.NoWrap(true), s.Ellipsis("…"))
					if strings.EqualFold(name, def) {
						ui.Text("默认").Style(s.FontSize(10), s.TextColor(cTextFaint), s.Shrink(0))
					}
					ui.Show(func() bool { return strings.EqualFold(name, sig.Get()) }, func() {
						iconEl("check", 12, cAccent)
					})
				})
		})
		ui.Show(func() bool { return len(list()) == 0 }, func() {
			ui.Text("没有匹配的字体，可直接输入字体名称").
				Style(s.FontSize(11.5), s.TextColor(cTextMuted), s.Padding(10, 10))
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 4})
	return cb.Input.Element
}
