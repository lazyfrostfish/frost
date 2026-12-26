package appui

import (
	"orbit/assets"
	"strings"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// Color palette of the IntelliJ "Islands Dark" look OpenIDEA follows,
// with the other presets selectable from the theme menu. These package
// vars are the active palette: switching a theme rewrites them and bumps
// themeVersion so the mounted view repaints its colors.
var (
	cFrame         s.Color // window base
	cIsland        s.Color // panels, editor island
	cElev          s.Color // hover, active tab, menu
	cPopup         s.Color // popups, toasts
	cInput         s.Color // fields
	cHover         s.Color // secondary hover
	cHoverStrong   s.Color // pressed / strong hover
	cSelected      s.Color // selected row
	cSelectedInact s.Color // inactive selection
	cAccent        s.Color // primary accent
	cAccentHover   s.Color
	cAccentPress   s.Color
	cBorder        s.Color // dividers, outlines
	cBorderStrong  s.Color
	cBorderSubtle  s.Color
	cTextStrong    s.Color // primary text
	cText          s.Color
	cTextSecond    s.Color
	cTextMuted     s.Color
	cTextSubtle    s.Color
	cTextFaint     s.Color
	cIcon          s.Color
	cLink          s.Color
	cDanger        s.Color
	cWarning       s.Color
	cSuccess       s.Color
	cTabSel        s.Color // active tab, slightly above the editor
	cTabBorder     s.Color
	cGuide         s.Color // indent guides
	cGuideActive   s.Color
	cLineNum       s.Color
	cCurrentLine   s.Color // just below the editor island
	cWindowClose   s.Color
	cScrollThumb   s.Color
	cWhite         s.Color
	cFolder        s.Color // explorer folder icons
	cGuideLine     s.Color
)

// monogramColors are the tile colors of project monograms, picked by a
// hash of the project name.
var monogramColors = []s.Color{
	s.Hex("#4f7bd0"), s.Hex("#5f9e6e"), s.Hex("#b4695f"), s.Hex("#8a6bbf"),
	s.Hex("#3f9aa8"), s.Hex("#b08a3e"), s.Hex("#a05f8f"), s.Hex("#4a7a9e"),
}

// popupShadow is the deep soft shadow of a popup, menu or toast.
var popupShadow = s.BoxShadow{X: 0, Y: 8, Blur: 24, Color: s.RGBA(0, 0, 0, 0.45)}

// uiMotion softens hover, focus and selection color changes so rows,
// tabs and buttons feel responsive instead of snapping.
var uiMotion = uiMotionFast

var (
	fontUI   = "Inter"
	fontMono = "JetBrains Mono"
)

// palette is one complete color set. The order of fields mirrors the
// package vars above; light presets use a light mygo theme too.
type palette struct {
	label string
	light bool

	frame, island, elev, popup, input, hover, hoverStrong, selected, selectedInact s.Color
	accent, accentHover, accentPress                                               s.Color
	border, borderStrong, borderSubtle                                             s.Color
	textStrong, text, textSecond, textMuted, textSubtle, textFaint                 s.Color
	icon, link, danger, warning, success                                           s.Color
	tabSel, tabBorder, guide, guideActive, lineNum, currentLine                    s.Color
	windowClose, scrollThumb, white, folder, guideLine                             s.Color
	shadow                                                                         s.Color

	// token holds the theme's editor scheme syntax colors, brackets the four
	// colors cycling through nested brackets and git* the gutter change marks.
	token                             tokenSet
	brackets                          [4]s.Color
	gitAdded, gitModified, gitDeleted s.Color
}

func darkPalette() palette {
	return palette{
		light:         false,
		frame:         s.Hex("#1E1F22"),
		island:        s.Hex("#2B2D30"),
		elev:          s.Hex("#393B40"),
		popup:         s.Hex("#2B2D30"),
		input:         s.Hex("#1E1F22"),
		hover:         s.Hex("#35373B"),
		hoverStrong:   s.Hex("#393B40"),
		selected:      s.RGBA(53, 116, 240, 0.18),
		selectedInact: s.Hex("#35373B"),
		accent:        s.Hex("#3574F0"),
		accentHover:   s.Hex("#4A80F0"),
		accentPress:   s.Hex("#2F63C8"),
		border:        s.RGBA(255, 255, 255, 0.08),
		borderStrong:  s.Hex("#323438"),
		borderSubtle:  s.RGBA(255, 255, 255, 0.05),
		textStrong:    s.Hex("#DFE1E5"),
		text:          s.Hex("#DFE1E5"),
		textSecond:    s.Hex("#B4B8BF"),
		textMuted:     s.Hex("#858A93"),
		textSubtle:    s.Hex("#6F747D"),
		textFaint:     s.Hex("#5E626A"),
		icon:          s.Hex("#A8ACB3"),
		link:          s.Hex("#6BA0F7"),
		danger:        s.Hex("#F75464"),
		warning:       s.Hex("#F2C55C"),
		success:       s.Hex("#57965C"),
		tabSel:        s.Hex("#31333A"),
		tabBorder:     s.RGBA(255, 255, 255, 0.12),
		guide:         s.Hex("#323438"),
		guideActive:   s.Hex("#444850"),
		lineNum:       s.Hex("#5C6069"),
		currentLine:   s.Hex("#26282C"),
		windowClose:   s.Hex("#F75464"),
		scrollThumb:   s.RGBA(255, 255, 255, 0.16),
		white:         s.Hex("#FFFFFF"),
		folder:        s.Hex("#8AA7C7"),
		guideLine:     s.RGBA(255, 255, 255, 0.07),
		shadow:        s.RGBA(0, 0, 0, 0.45),
		gitAdded:      s.Hex("#3F7350"),
		gitModified:   s.Hex("#41608C"),
		gitDeleted:    s.Hex("#9C4444"),
	}
}

func lightPalette() palette {
	return palette{
		light:         true,
		frame:         s.Hex("#F2F3F5"),
		island:        s.Hex("#FFFFFF"),
		elev:          s.Hex("#EEF1F5"),
		popup:         s.Hex("#FFFFFF"),
		input:         s.Hex("#FFFFFF"),
		hover:         s.Hex("#F1F3F6"),
		hoverStrong:   s.Hex("#E7EAF0"),
		selected:      s.RGBA(53, 116, 240, 0.13),
		selectedInact: s.Hex("#E7EAF0"),
		accent:        s.Hex("#3574F0"),
		accentHover:   s.Hex("#4A80F0"),
		accentPress:   s.Hex("#2F63C8"),
		border:        s.RGBA(0, 0, 0, 0.08),
		borderStrong:  s.Hex("#D5D9E0"),
		borderSubtle:  s.RGBA(0, 0, 0, 0.05),
		textStrong:    s.Hex("#1F2328"),
		text:          s.Hex("#1F2328"),
		textSecond:    s.Hex("#4C525C"),
		textMuted:     s.Hex("#727780"),
		textSubtle:    s.Hex("#858A93"),
		textFaint:     s.Hex("#9AA0A8"),
		icon:          s.Hex("#6B7078"),
		link:          s.Hex("#2F6FE0"),
		danger:        s.Hex("#D93A49"),
		warning:       s.Hex("#B07A12"),
		success:       s.Hex("#3F8F4D"),
		tabSel:        s.Hex("#EEF1F5"),
		tabBorder:     s.RGBA(0, 0, 0, 0.10),
		guide:         s.Hex("#E3E6EA"),
		guideActive:   s.Hex("#CBD0D8"),
		lineNum:       s.Hex("#A0A4AB"),
		currentLine:   s.Hex("#F5F7FA"),
		windowClose:   s.Hex("#E5484D"),
		scrollThumb:   s.RGBA(0, 0, 0, 0.18),
		white:         s.Hex("#FFFFFF"),
		folder:        s.Hex("#6E9BC5"),
		guideLine:     s.RGBA(0, 0, 0, 0.07),
		shadow:        s.RGBA(0, 0, 0, 0.18),
		gitAdded:      s.Hex("#458A55"),
		gitModified:   s.Hex("#5278B0"),
		gitDeleted:    s.Hex("#B85050"),
	}
}

func with(p palette, fn func(*palette)) palette {
	fn(&p)
	return p
}

// themePalettes holds every built-in theme. themeOrder is the display
// order of the theme menu.
var themePalettes = buildPalettes()

func buildPalettes() map[string]palette {
	m := map[string]palette{}
	put := func(name, label string, p palette, order *[]string) {
		p.label = label
		m[name] = p
		*order = append(*order, name)
	}
	var order []string
	put("orbit-dark", "Orbit 暗色", orbitDarkPalette(), &order)
	put("orbit-light", "Orbit 浅色", orbitLightPalette(), &order)
	put("islands-light", "Islands 浅色", lightPalette(), &order)
	put("islands-dark", "Islands 深色", darkPalette(), &order)
	put("high-contrast", "高对比度", with(darkPalette(), func(p *palette) {
		p.frame, p.island, p.elev, p.input = s.Hex("#000000"), s.Hex("#0A0A0A"), s.Hex("#202020"), s.Hex("#000000")
		p.hover, p.hoverStrong, p.tabSel = s.Hex("#1A1A1A"), s.Hex("#262626"), s.Hex("#161616")
		p.border, p.borderStrong, p.guide, p.guideLine = s.RGBA(255, 255, 255, 0.30), s.Hex("#595959"), s.Hex("#404040"), s.RGBA(255, 255, 255, 0.16)
		p.textStrong, p.text, p.textSecond = s.Hex("#FFFFFF"), s.Hex("#FFFFFF"), s.Hex("#E0E0E0")
		p.textMuted, p.textFaint, p.link = s.Hex("#B8B8B8"), s.Hex("#8A8A8A"), s.Hex("#72B7FF")
		p.accent, p.accentHover, p.accentPress = s.Hex("#2F7BFF"), s.Hex("#5590FF"), s.Hex("#1F5FCC")
	}), &order)
	put("solarized-light", "Solarized 浅色", with(lightPalette(), func(p *palette) {
		p.frame, p.island, p.elev, p.popup, p.input = s.Hex("#EEE8D5"), s.Hex("#FDF6E3"), s.Hex("#EEE8D5"), s.Hex("#FDF6E3"), s.Hex("#FFFDF5")
		p.hover, p.hoverStrong, p.tabSel = s.Hex("#F5EFDC"), s.Hex("#E4DDC8"), s.Hex("#EEE8D5")
		p.border, p.borderStrong, p.guide = s.RGBA(0, 0, 0, 0.10), s.Hex("#D8D0B8"), s.Hex("#E1DAC4")
		p.textStrong, p.text, p.textSecond = s.Hex("#073642"), s.Hex("#073642"), s.Hex("#586E75")
		p.textMuted, p.textFaint, p.icon = s.Hex("#657B83"), s.Hex("#93A1A1"), s.Hex("#586E75")
		p.accent, p.accentHover, p.accentPress = s.Hex("#268BD2"), s.Hex("#3A9BE0"), s.Hex("#1F73B0")
		p.link, p.success, p.warning, p.danger = s.Hex("#268BD2"), s.Hex("#859900"), s.Hex("#B58900"), s.Hex("#DC322F")
		p.folder, p.currentLine, p.lineNum = s.Hex("#268BD2"), s.Hex("#F7F0DC"), s.Hex("#93A1A1")
	}), &order)
	put("solarized-dark", "Solarized 深色", with(darkPalette(), func(p *palette) {
		p.frame, p.island, p.elev, p.popup, p.input = s.Hex("#002B36"), s.Hex("#073642"), s.Hex("#0D4654"), s.Hex("#073642"), s.Hex("#00252E")
		p.hover, p.hoverStrong, p.tabSel = s.Hex("#0A3F4C"), s.Hex("#0E4B5A"), s.Hex("#0A3A46")
		p.border, p.borderStrong, p.guide, p.guideActive = s.RGBA(255, 255, 255, 0.10), s.Hex("#18505F"), s.Hex("#12424F"), s.Hex("#1D5C6C")
		p.textStrong, p.text, p.textSecond = s.Hex("#FDF6E3"), s.Hex("#EEE8D5"), s.Hex("#B5C2BF")
		p.textMuted, p.textFaint, p.icon = s.Hex("#93A1A1"), s.Hex("#586E75"), s.Hex("#A0B0AD")
		p.accent, p.accentHover, p.accentPress = s.Hex("#268BD2"), s.Hex("#3A9BE0"), s.Hex("#1F73B0")
		p.link, p.success, p.warning, p.danger = s.Hex("#6FC3FF"), s.Hex("#859900"), s.Hex("#B58900"), s.Hex("#DC322F")
		p.folder, p.currentLine, p.lineNum = s.Hex("#5FB3E0"), s.Hex("#0B3A46"), s.Hex("#586E75")
	}), &order)
	put("godot-dark", "Godot", godotDarkPalette(), &order)
	// GitHub Dark: canvas.default #0D1117 is the editor background, with
	// #161B22 panels, #21262D raised controls and Primer's #30363D border.
	put("github-dark", "GitHub Dark", with(darkPalette(), func(p *palette) {
		p.frame, p.island, p.elev, p.popup, p.input = s.Hex("#0D1117"), s.Hex("#161B22"), s.Hex("#21262D"), s.Hex("#161B22"), s.Hex("#0D1117")
		p.hover, p.hoverStrong, p.tabSel, p.currentLine = s.Hex("#21262D"), s.Hex("#30363D"), s.Hex("#161B22"), s.Hex("#161B22")
		p.selected, p.selectedInact = s.RGBA(56, 139, 253, 0.24), s.Hex("#21262D")
		p.border, p.borderStrong, p.guide, p.guideActive, p.guideLine = s.RGBA(240, 246, 252, 0.10), s.Hex("#30363D"), s.Hex("#21262D"), s.Hex("#30363D"), s.RGBA(240, 246, 252, 0.07)
		p.textStrong, p.text, p.textSecond = s.Hex("#F0F6FC"), s.Hex("#E6EDF3"), s.Hex("#B1BAC4")
		p.textMuted, p.textSubtle, p.textFaint, p.icon = s.Hex("#9198A1"), s.Hex("#7D8590"), s.Hex("#656C76"), s.Hex("#9198A1")
		p.accent, p.accentHover, p.accentPress = s.Hex("#388BFD"), s.Hex("#58A6FF"), s.Hex("#1F6FEB")
		p.link, p.success, p.warning, p.danger = s.Hex("#58A6FF"), s.Hex("#3FB950"), s.Hex("#D29922"), s.Hex("#F85149")
		p.folder, p.lineNum, p.tabBorder = s.Hex("#54AEFF"), s.Hex("#656C76"), s.RGBA(240, 246, 252, 0.15)
	}), &order)
	put("github-dark-colorblind", "GitHub Dark Colorblind", with(themePalettesOr("github-dark", m), func(p *palette) {
		p.accent, p.link, p.success, p.warning, p.danger = s.Hex("#2F81F7"), s.Hex("#79C0FF"), s.Hex("#3FB950"), s.Hex("#D29922"), s.Hex("#F85149")
		p.folder = s.Hex("#79C0FF")
	}), &order)
	put("github-dark-dimmed", "GitHub Dark Dimmed", with(themePalettesOr("github-dark", m), func(p *palette) {
		p.frame, p.island, p.elev, p.popup, p.input = s.Hex("#1C2128"), s.Hex("#22272E"), s.Hex("#373E47"), s.Hex("#2D333B"), s.Hex("#1C2128")
		p.hover, p.hoverStrong, p.tabSel, p.currentLine = s.Hex("#2D333B"), s.Hex("#444C56"), s.Hex("#2D333B"), s.Hex("#2D333B")
		p.border, p.borderStrong = s.RGBA(205, 217, 229, 0.10), s.Hex("#444C56")
		p.textStrong, p.text, p.textSecond = s.Hex("#ADBAC7"), s.Hex("#ADBAC7"), s.Hex("#9DA7B2")
		p.textMuted, p.textFaint, p.icon = s.Hex("#768390"), s.Hex("#545D68"), s.Hex("#909DAB")
		p.accent, p.accentHover, p.accentPress, p.link = s.Hex("#539BF5"), s.Hex("#6CB6FF"), s.Hex("#4184E4"), s.Hex("#6CB6FF")
		p.folder = s.Hex("#6CB6FF")
	}), &order)
	put("github-dark-high-contrast", "GitHub Dark High Contrast", with(themePalettesOr("github-dark", m), func(p *palette) {
		p.frame, p.island, p.elev, p.popup, p.input = s.Hex("#0A0C10"), s.Hex("#0A0C10"), s.Hex("#272B33"), s.Hex("#161B22"), s.Hex("#0A0C10")
		p.textStrong, p.text, p.textSecond, p.textMuted, p.textFaint = s.Hex("#F0F3F6"), s.Hex("#F0F3F6"), s.Hex("#D9DEE5"), s.Hex("#9EA7B3"), s.Hex("#7A828E")
		p.border, p.borderStrong, p.guide = s.RGBA(240, 246, 252, 0.22), s.Hex("#7A828E"), s.Hex("#3D444D")
		p.accent, p.accentHover, p.accentPress, p.link = s.Hex("#409EFF"), s.Hex("#58A6FF"), s.Hex("#1F6FEB"), s.Hex("#58A6FF")
		p.folder = s.Hex("#71B7FF")
	}), &order)
	put("github-dark-tritanopia", "GitHub Dark Tritanopia", with(themePalettesOr("github-dark", m), func(p *palette) {
		p.accent, p.accentHover, p.link, p.danger = s.Hex("#F78166"), s.Hex("#FF9A80"), s.Hex("#FF7B72"), s.Hex("#FF6A69")
		p.folder = s.Hex("#FF9A80")
	}), &order)
	put("github-light", "GitHub Light", with(lightPalette(), func(p *palette) {
		p.frame, p.island, p.elev, p.popup, p.input = s.Hex("#F6F8FA"), s.Hex("#FFFFFF"), s.Hex("#E7ECF0"), s.Hex("#FFFFFF"), s.Hex("#FFFFFF")
		p.hover, p.hoverStrong, p.tabSel, p.currentLine = s.Hex("#EAEEF2"), s.Hex("#DDE3EA"), s.Hex("#E7ECF0"), s.Hex("#F6F8FA")
		p.selected, p.selectedInact = s.RGBA(9, 105, 218, 0.12), s.Hex("#E7ECF0")
		p.border, p.borderStrong, p.guide, p.guideActive, p.guideLine = s.RGBA(31, 35, 40, 0.12), s.Hex("#D0D7DE"), s.Hex("#E6EAEF"), s.Hex("#D0D7DE"), s.RGBA(31, 35, 40, 0.07)
		p.textStrong, p.text, p.textSecond = s.Hex("#1F2328"), s.Hex("#1F2328"), s.Hex("#57606A")
		p.textMuted, p.textSubtle, p.textFaint, p.icon = s.Hex("#6E7781"), s.Hex("#8C959F"), s.Hex("#AFB8C1"), s.Hex("#57606A")
		p.accent, p.accentHover, p.accentPress = s.Hex("#0969DA"), s.Hex("#218BFF"), s.Hex("#0550AE")
		p.link, p.success, p.warning, p.danger = s.Hex("#0969DA"), s.Hex("#1A7F37"), s.Hex("#9A6700"), s.Hex("#CF222E")
		p.folder, p.lineNum, p.tabBorder = s.Hex("#54AEFF"), s.Hex("#8C959F"), s.RGBA(31, 35, 40, 0.15)
	}), &order)
	put("github-light-colorblind", "GitHub Light Colorblind", with(themePalettesOr("github-light", m), func(p *palette) {
		p.accent, p.link, p.success, p.warning, p.danger = s.Hex("#0969DA"), s.Hex("#0969DA"), s.Hex("#1A7F37"), s.Hex("#4D2D00"), s.Hex("#CF222E")
		p.folder = s.Hex("#54AEFF")
	}), &order)
	put("github-light-high-contrast", "GitHub Light High Contrast", with(themePalettesOr("github-light", m), func(p *palette) {
		p.frame, p.island = s.Hex("#FFFFFF"), s.Hex("#FFFFFF")
		p.textStrong, p.text, p.textSecond, p.textMuted = s.Hex("#010409"), s.Hex("#010409"), s.Hex("#0E1116"), s.Hex("#4B535D")
		p.border, p.borderStrong, p.guide = s.RGBA(31, 35, 40, 0.24), s.Hex("#8C959F"), s.Hex("#D0D7DE")
		p.accent, p.link, p.folder = s.Hex("#0349B4"), s.Hex("#0349B4"), s.Hex("#0969DA")
	}), &order)
	put("github-light-tritanopia", "GitHub Light Tritanopia", with(themePalettesOr("github-light", m), func(p *palette) {
		p.accent, p.accentHover, p.link, p.danger = s.Hex("#CF222E"), s.Hex("#E5534B"), s.Hex("#CF222E"), s.Hex("#E5534B")
		p.folder = s.Hex("#E5534B")
	}), &order)
	put("one-dark-pro", "One Dark Pro", with(darkPalette(), func(p *palette) {
		p.frame, p.island, p.elev, p.popup, p.input = s.Hex("#21252B"), s.Hex("#282C34"), s.Hex("#3A404C"), s.Hex("#282C34"), s.Hex("#1E2227")
		p.hover, p.hoverStrong, p.tabSel, p.currentLine = s.Hex("#2C313A"), s.Hex("#3A404C"), s.Hex("#2C313A"), s.Hex("#2C313A")
		p.border, p.borderStrong, p.guide, p.guideActive = s.RGBA(255, 255, 255, 0.08), s.Hex("#3A404C"), s.Hex("#343A44"), s.Hex("#4A5260")
		p.textStrong, p.text, p.textSecond = s.Hex("#D7DAE0"), s.Hex("#ABB2BF"), s.Hex("#9DA5B4")
		p.textMuted, p.textFaint, p.icon = s.Hex("#7F848E"), s.Hex("#5C6370"), s.Hex("#9DA5B4")
		p.accent, p.accentHover, p.accentPress = s.Hex("#61AFEF"), s.Hex("#7BC0F5"), s.Hex("#4B91D6")
		p.link, p.success, p.warning, p.danger = s.Hex("#61AFEF"), s.Hex("#98C379"), s.Hex("#E5C07B"), s.Hex("#E06C75")
		p.folder, p.lineNum, p.tabBorder = s.Hex("#61AFEF"), s.Hex("#5C6370"), s.RGBA(255, 255, 255, 0.12)
	}), &order)
	put("one-dark-pro-darker", "One Dark Pro Darker", with(themePalettesOr("one-dark-pro", m), func(p *palette) {
		p.frame, p.island, p.elev, p.input, p.tabSel = s.Hex("#1A1D23"), s.Hex("#21252B"), s.Hex("#333842"), s.Hex("#16191E"), s.Hex("#282C34")
	}), &order)
	put("one-dark-pro-flat", "One Dark Pro Flat", with(themePalettesOr("one-dark-pro", m), func(p *palette) {
		p.frame, p.island, p.elev, p.tabSel, p.currentLine = s.Hex("#282C34"), s.Hex("#282C34"), s.Hex("#3A404C"), s.Hex("#2C313A"), s.Hex("#2C313A")
		p.border, p.borderStrong = s.RGBA(255, 255, 255, 0.06), s.Hex("#3A404C")
	}), &order)
	put("one-dark-pro-mix", "One Dark Pro Mix", with(themePalettesOr("one-dark-pro", m), func(p *palette) {
		p.frame, p.island, p.elev = s.Hex("#1E2227"), s.Hex("#252A32"), s.Hex("#363C48")
	}), &order)
	put("one-dark-pro-night-flat", "One Dark Pro Night Flat", with(themePalettesOr("one-dark-pro", m), func(p *palette) {
		p.frame, p.island, p.input, p.tabSel = s.Hex("#0E1015"), s.Hex("#15181E"), s.Hex("#0A0C11"), s.Hex("#1B1F27")
		p.elev, p.hover, p.hoverStrong = s.Hex("#282D37"), s.Hex("#1A1E25"), s.Hex("#282D37")
		p.border, p.borderStrong = s.RGBA(255, 255, 255, 0.06), s.Hex("#282D37")
	}), &order)
	put("vscode", "VSCode Theme", with(darkPalette(), func(p *palette) {
		p.frame, p.island, p.elev, p.popup, p.input = s.Hex("#181818"), s.Hex("#1F1F1F"), s.Hex("#2D2D2D"), s.Hex("#252526"), s.Hex("#313131")
		p.hover, p.hoverStrong, p.tabSel, p.currentLine = s.Hex("#2A2D2E"), s.Hex("#37373D"), s.Hex("#252526"), s.Hex("#2C2C2C")
		p.selected, p.selectedInact = s.RGBA(4, 57, 94, 0.60), s.Hex("#37373D")
		p.border, p.borderStrong, p.guide, p.guideActive = s.RGBA(255, 255, 255, 0.07), s.Hex("#3C3C3C"), s.Hex("#404040"), s.Hex("#707070")
		p.textStrong, p.text, p.textSecond = s.Hex("#E7E7E7"), s.Hex("#CCCCCC"), s.Hex("#A6A6A6")
		p.textMuted, p.textFaint, p.icon = s.Hex("#858585"), s.Hex("#5A5A5A"), s.Hex("#C5C5C5")
		p.accent, p.accentHover, p.accentPress = s.Hex("#007ACC"), s.Hex("#1A8AD4"), s.Hex("#0062A3")
		p.link, p.success, p.warning, p.danger = s.Hex("#3794FF"), s.Hex("#89D185"), s.Hex("#CCA700"), s.Hex("#F48771")
		p.folder, p.lineNum = s.Hex("#C09553"), s.Hex("#858585")
	}), &order)
	put("xcode-dark", "Xcode Dark", with(darkPalette(), func(p *palette) {
		// Xcode Default (Dark) chrome: dark slate source area with graphite
		// sidebar, blue system accent and a cool neutral border.
		p.frame, p.island, p.elev, p.popup, p.input = s.Hex("#1A1A1E"), s.Hex("#212226"), s.Hex("#2A2C32"), s.Hex("#2F3239"), s.Hex("#1F2227")
		p.hover, p.hoverStrong, p.tabSel, p.currentLine = s.Hex("#2E3037"), s.Hex("#383B44"), s.Hex("#2F3239"), s.Hex("#2F3239")
		p.border, p.borderStrong, p.guide, p.guideActive = s.RGBA(255, 255, 255, 0.08), s.Hex("#454852"), s.Hex("#33363D"), s.Hex("#4A4E58")
		p.textStrong, p.text, p.textSecond = s.Hex("#FFFFFF"), s.Hex("#DFDFE0"), s.Hex("#B8B9BE")
		p.textMuted, p.textFaint, p.icon = s.Hex("#8A8B90"), s.Hex("#5A5C62"), s.Hex("#B8B9BE")
		p.accent, p.accentHover, p.accentPress = s.Hex("#0A84FF"), s.Hex("#409CFF"), s.Hex("#0060DF")
		p.link, p.success, p.warning, p.danger = s.Hex("#6BDFFF"), s.Hex("#32D74B"), s.Hex("#FFD60A"), s.Hex("#FF453A")
		p.folder, p.lineNum, p.selected = s.Hex("#64D2FF"), s.Hex("#747478"), s.RGBA(81, 91, 112, 0.65)
	}), &order)
	put("xcode-light", "Xcode Light", with(lightPalette(), func(p *palette) {
		p.frame, p.island, p.elev, p.popup, p.input = s.Hex("#E0E0E0"), s.Hex("#FFFFFF"), s.Hex("#F5F5F5"), s.Hex("#FFFFFF"), s.Hex("#FFFFFF")
		p.hover, p.hoverStrong, p.tabSel, p.currentLine = s.Hex("#EDEDED"), s.Hex("#E4E4E4"), s.Hex("#ECF5FF"), s.Hex("#ECF5FF")
		p.border, p.borderStrong, p.guide, p.guideActive = s.RGBA(0, 0, 0, 0.12), s.Hex("#D0D0D0"), s.Hex("#E5E5E5"), s.Hex("#C8C8C8")
		p.textStrong, p.text, p.textSecond = s.Hex("#1F1F1F"), s.Hex("#262626"), s.Hex("#4A4A4A")
		p.textMuted, p.textFaint, p.icon = s.Hex("#8A8A8A"), s.Hex("#A6A6A6"), s.Hex("#555555")
		p.accent, p.accentHover, p.accentPress = s.Hex("#007AFF"), s.Hex("#2F90FF"), s.Hex("#0062CC")
		p.link, p.success, p.warning, p.danger = s.Hex("#0B4F79"), s.Hex("#3E8087"), s.Hex("#78492A"), s.Hex("#D12F1B")
		p.folder, p.lineNum, p.selected = s.Hex("#0B79D0"), s.Hex("#A6A6A6"), s.Hex("#B4D8FD")
	}), &order)
	assignThemeTokens(m)
	// keep the menu order stable and explicit
	themeOrder = order
	return m
}

var themeOrder []string

// themePalettesOr fetches an already built palette while buildPalettes is
// still filling the map.
func themePalettesOr(name string, m map[string]palette) palette {
	return m[name]
}

// setThemeName is the persisted theme choice; appliedThemeName is what is
// currently painted, which may differ while hovering a menu item.
var (
	setThemeName     = ui.NewSignal("orbit-dark")
	setKeymap        = ui.NewSignal("default")
	themeVersion     = ui.NewSignal(0)
	chromeThemeTick  = ui.NewSignal(0)
	appliedThemeName = "orbit-dark"
	themeFontsOnce   sync.Once
)

// applyThemeVars copies a palette into the package color vars. It does not
// touch the UI context; installUITheme does that, after the context exists.
func applyThemeVars(name string) bool {
	p, ok := themePalettes[name]
	if !ok {
		return false
	}
	appliedThemeName = name
	cFrame, cIsland, cElev, cPopup, cInput = p.frame, p.island, p.elev, p.popup, p.input
	cHover, cHoverStrong, cSelected, cSelectedInact = p.hover, p.hoverStrong, p.selected, p.selectedInact
	cAccent, cAccentHover, cAccentPress = p.accent, p.accentHover, p.accentPress
	cBorder, cBorderStrong, cBorderSubtle = p.border, p.borderStrong, p.borderSubtle
	cTextStrong, cText, cTextSecond = p.textStrong, p.text, p.textSecond
	cTextMuted, cTextSubtle, cTextFaint = p.textMuted, p.textSubtle, p.textFaint
	cIcon, cLink, cDanger, cWarning, cSuccess = p.icon, p.link, p.danger, p.warning, p.success
	cTabSel, cTabBorder, cGuide, cGuideActive = p.tabSel, p.tabBorder, p.guide, p.guideActive
	cLineNum, cCurrentLine, cWindowClose = p.lineNum, p.currentLine, p.windowClose
	cScrollThumb, cWhite, cFolder, cGuideLine = p.scrollThumb, p.white, p.folder, p.guideLine
	popupShadow = s.BoxShadow{X: 0, Y: 8, Blur: 24, Color: p.shadow}
	if setHighContrast.Peek() {
		applyHighContrastColors(p.light)
	}
	applyAccentOverride()
	applyGlassColors()
	cachedEditorTheme = nil
	return true
}

// applyGlassColors turns the theme surfaces translucent when the glass
// surface option is enabled together with a background image. It runs after
// the palette (and any accent/high-contrast overrides) were installed.
func applyGlassColors() {
	if !setGlassSurface.Peek() || strings.TrimSpace(setBackgroundImage.Peek()) == "" {
		return
	}
	so := float32(setSurfaceOpacity.Peek()) / 100
	if so < 0.1 {
		so = 0.1
	}
	if so > 1 {
		so = 1
	}
	po := float32(setPopupOpacity.Peek()) / 100
	if po < 0.1 {
		po = 0.1
	}
	if po > 1 {
		po = 1
	}
	clampA := func(v float32) float32 {
		if v > 1 {
			return 1
		}
		if v < 0.1 {
			return 0.1
		}
		return v
	}
	cFrame = cFrame.Alpha(so)
	cIsland = cIsland.Alpha(so)
	cElev = cElev.Alpha(clampA(so + 0.06))
	cInput = cInput.Alpha(clampA(so + 0.05))
	cPopup = cPopup.Alpha(po)
	cHover = cHover.Alpha(clampA(so + 0.08))
	cHoverStrong = cHoverStrong.Alpha(clampA(so + 0.14))
	cTabSel = cTabSel.Alpha(clampA(so + 0.03))
	cCurrentLine = cCurrentLine.Alpha(clampA(so + 0.04))
}

// applyAccentOverride replaces the palette accent with the user's chosen
// preset color while keeping its theme-derived base as the fallback.
func applyAccentOverride() {
	hex := setAccentColor.Peek()
	if hex == "" {
		return
	}
	c := s.Hex(hex)
	cAccent = c
	cAccentHover = c.Mix(s.Hex("#FFFFFF"), 0.16)
	cAccentPress = c.Mix(s.Hex("#000000"), 0.18)
}

// applyHighContrastColors boosts borders, guides and secondary text so the
// chrome and editor remain readable when the user enables high contrast.
func applyHighContrastColors(light bool) {
	if light {
		cBorder, cBorderStrong, cBorderSubtle = s.Hex("#5E6168"), s.Hex("#2B2D33"), s.Hex("#8E9198")
		cTextSecond, cTextMuted, cTextSubtle = s.Hex("#2A2C31"), s.Hex("#3A3D44"), s.Hex("#4A4D54")
		cTextFaint, cLineNum = s.Hex("#4A4D54"), s.Hex("#4A4D54")
		cGuide, cGuideActive = s.Hex("#7A7E86"), s.Hex("#3A3D44")
		cHover, cHoverStrong, cSelected = s.Hex("#DFE3EA"), s.Hex("#CBD2DD"), s.Hex("#C4D9F5")
	} else {
		cBorder, cBorderStrong, cBorderSubtle = s.Hex("#6E727B"), s.Hex("#B8BDC7"), s.Hex("#4E525A")
		cTextSecond, cTextMuted, cTextSubtle = s.Hex("#E6E6EA"), s.Hex("#C6C6CC"), s.Hex("#B2B2B9")
		cTextFaint, cLineNum = s.Hex("#9E9EA6"), s.Hex("#C6C6CC")
		cGuide, cGuideActive = s.Hex("#646973"), s.Hex("#A8ADB8")
		cHover, cHoverStrong, cSelected = s.Hex("#363A43"), s.Hex("#424750"), s.Hex("#35558A")
	}
}

// currentUIContext returns the active window context, or nil when called
// outside a window (for example at startup before the view is built).
// ui.Current itself panics outside a window, so callers that may run
// before the window exists must use this instead.
func currentUIContext() *ui.Context {
	defer func() { _ = recover() }()
	return ui.Current()
}

// applySystemTheme picks the light or dark Orbit theme to match the OS
// colour scheme while "跟随系统" is on, without overwriting the saved theme.
func (a *App) applySystemTheme() {
	light := false
	if c := currentUIContext(); c != nil {
		light = !c.Theme().Dark
	}
	target := "orbit-dark"
	if light {
		target = "orbit-light"
	}
	if appliedThemeName != target {
		a.applyTheme(target, true)
		chromeThemeTick.Update(func(v int) int { return v + 1 })
	}
}

// applyAppThemeNamed applies a theme selected by the user and keeps the
// user's preferred bundle in sync.
func (a *App) applySavedThemePreference(name string) {
	a.setThemeSaved(name)
}

// tintColorEdit is the color input handler marker kept for settings pages.

// installUITheme builds the mygo theme for the active palette and installs
// it on the current window context.
func installUITheme() {
	p, ok := themePalettes[appliedThemeName]
	if !ok {
		return
	}
	var base ui.Theme
	if p.light {
		base = *ui.LightTheme()
	} else {
		base = *ui.DarkTheme()
	}
	t := base
	t.Background = cFrame
	t.Surface = cIsland
	t.SurfaceHover = cElev
	t.SurfacePressed = cHoverStrong
	t.Border = cBorder
	t.Text = cTextStrong
	t.TextMuted = cTextSecond
	t.Accent = cAccent
	t.AccentHover = cAccentHover
	t.AccentPressed = cAccentPress
	t.AccentText = s.Hex("#FFFFFF")
	t.Danger = cDanger
	t.Warning = cWarning
	t.Success = cSuccess
	t.Selection = cSelected
	t.Focus = cAccent
	t.BorderStrong = cBorderStrong
	t.Scrollbar = cScrollThumb
	t.Radius = 6
	t.Font = fontUI
	t.FontSize = float32(setUIFontSize.Peek())
	if t.FontSize < 10 || t.FontSize > 20 {
		t.FontSize = 13
	}
	t.FocusRingWidth = 1
	if setHighContrast.Peek() {
		t.FocusRingWidth = 2
	}
	t.FocusRingOffset = 0
	t.Inverse = cPopup
	t.InverseText = cText
	if c := currentUIContext(); c != nil {
		c.SetTheme(&t)
		c.SetMenuPresentation(ui.PopoverMenus)
		c.SetTooltipStyle(s.Of(
			s.Radius(6),
			s.Background(cPopup),
			s.TextColor(cText),
			s.Padding(5, 8),
			s.BorderWidth(1),
			s.BorderColor(cBorder),
			s.Shadow(popupShadow),
		))
	}
}

// registerThemeFonts registers the two regular faces: Inter Regular for the
// UI and JetBrains Mono Regular for code. For project windows it is called
// after OnReadyToShow so font parsing never delays the first frame; welcome
// windows call it before the window because they render text immediately.
// The remaining weights are heavier and load in the background afterwards
// (see registerExtraThemeFonts).
func registerThemeFonts() {
	themeFontsOnce.Do(func() {
		t0 := time.Now()
		_ = ui.RegisterFont(mustAsset("fonts/Inter-Regular.ttf"), fontUI)
		t1 := time.Now()
		_ = ui.RegisterFont(mustAsset("fonts/JetBrainsMono-Regular.ttf"), fontMono)
		registerMapleFonts()
		trace("base fonts registered in %.1fms (ui %.1f, mono %.1f)", float64(time.Since(t0).Microseconds())/1000, float64(t1.Sub(t0).Microseconds())/1000, float64(time.Since(t1).Microseconds())/1000)
	})
}

var themeExtraFontsOnce sync.Once

// registerExtraThemeFonts loads the medium/semibold/bold faces once the
// first frame is visible. Registering a font invalidates text layout, so
// the heavier weights appear without blocking the window from showing.
func registerExtraThemeFonts() {
	themeExtraFontsOnce.Do(func() {
		t0 := time.Now()
		_ = ui.RegisterFont(mustAsset("fonts/Inter-Medium.ttf"), fontUI)
		_ = ui.RegisterFont(mustAsset("fonts/Inter-SemiBold.ttf"), fontUI)
		_ = ui.RegisterFont(mustAsset("fonts/Inter-Bold.ttf"), fontUI)
		_ = ui.RegisterFont(mustAsset("fonts/JetBrainsMono-Medium.ttf"), fontMono)
		_ = ui.RegisterFont(mustAsset("fonts/JetBrainsMono-SemiBold.ttf"), fontMono)
		_ = ui.RegisterFont(mustAsset("fonts/JetBrainsMono-Bold.ttf"), fontMono)
		registerMapleFonts()
		trace("extra fonts registered in %.1fms", float64(time.Since(t0).Microseconds())/1000)
	})
}

// initTheme installs the saved theme. Fonts are registered by Run: before the
// window for the welcome screen, and after OnReadyToShow for project windows.
func initTheme() {
	if !applyThemeVars(setThemeName.Peek()) {
		applyThemeVars("islands-dark")
	}
	installUITheme()
}

// themeMsg returns the token colors for the active palette's light/dark mode.
type tokenSet struct {
	keyword, typ, function, variable, property, constant, number, str, escape, regexp, comment, operator, punct, tag, attribute, meta, heading, link, invalid s.Color
}

func darkTokens() tokenSet {
	return tokenSet{
		keyword: s.Hex("#cf8e6d"), typ: s.Hex("#b5cea8"), function: s.Hex("#56a8f5"), variable: s.Hex("#c4c7cc"),
		property: s.Hex("#c4c7cc"), constant: s.Hex("#c75495"), number: s.Hex("#a5c261"), str: s.Hex("#6aab73"),
		escape: s.Hex("#cf8e6d"), regexp: s.Hex("#6aab73"), comment: s.Hex("#7a7e85"), operator: s.Hex("#c4c7cc"),
		punct: s.Hex("#9aa0a6"), tag: s.Hex("#cf8e6d"), attribute: s.Hex("#c4c7cc"), meta: s.Hex("#9aa0a6"),
		heading: s.Hex("#56a8f5"), link: s.Hex("#56a8f5"), invalid: s.Hex("#e05252"),
	}
}

func lightTokens() tokenSet {
	return tokenSet{
		keyword: s.Hex("#0033B3"), typ: s.Hex("#00627A"), function: s.Hex("#00627A"), variable: s.Hex("#1F2328"),
		property: s.Hex("#1F2328"), constant: s.Hex("#871094"), number: s.Hex("#1750EB"), str: s.Hex("#067D17"),
		escape: s.Hex("#0033B3"), regexp: s.Hex("#067D17"), comment: s.Hex("#8C8C8C"), operator: s.Hex("#1F2328"),
		punct: s.Hex("#5A5A5F"), tag: s.Hex("#0033B3"), attribute: s.Hex("#1F2328"), meta: s.Hex("#5A5A5F"),
		heading: s.Hex("#00627A"), link: s.Hex("#0070E0"), invalid: s.Hex("#D93A49"),
	}
}

// fillEditorTokens installs the syntax colors of the active palette on an
// editor theme.
func fillEditorTokens(t *editor.Theme) {
	p := themePalettes[appliedThemeName]
	if p.light {
		t.Background = cIsland
	} else {
		t.Background = cFrame
	}
	t.Text = cText
	t.LineNumber = cLineNum
	t.ActiveLineNumber = cTextMuted
	t.ActiveLine = cCurrentLine
	t.ActiveLineGutter = cCurrentLine
	t.GutterBorder = cBorder
	t.Selection = cSelected
	t.InactiveSelection = cSelectedInact
	t.Cursor = cAccent
	t.IndentGuide = cGuide
	t.ActiveIndentGuide = cGuideActive
	t.MatchingBracket = cAccent
	t.Error = cDanger
	t.Warning = cWarning
	t.Info = cLink
	t.Hint = cTextMuted
	t.Added = p.gitAdded
	t.Deleted = p.gitDeleted
	t.Modified = p.gitModified
	t.Brackets = p.brackets
	tok := p.token
	if tok == (tokenSet{}) {
		if p.light {
			tok = lightTokens()
		} else {
			tok = darkTokens()
		}
	}
	set := func(k editor.TokenKind, col s.Color, italic bool) {
		t.Tokens[k] = editor.TokenStyle{Color: col, Italic: italic}
	}
	set(editor.TokenKeyword, tok.keyword, false)
	set(editor.TokenType, tok.typ, false)
	set(editor.TokenFunction, tok.function, false)
	set(editor.TokenVariable, tok.variable, false)
	set(editor.TokenProperty, tok.property, false)
	set(editor.TokenConstant, tok.constant, false)
	set(editor.TokenNumber, tok.number, false)
	set(editor.TokenString, tok.str, false)
	set(editor.TokenEscape, tok.escape, false)
	set(editor.TokenRegexp, tok.regexp, false)
	set(editor.TokenComment, tok.comment, setItalicComments.Peek())
	set(editor.TokenOperator, tok.operator, false)
	set(editor.TokenPunctuation, tok.punct, false)
	set(editor.TokenTag, tok.tag, false)
	set(editor.TokenAttribute, tok.attribute, false)
	set(editor.TokenMeta, tok.meta, false)
	set(editor.TokenHeading, tok.heading, false)
	set(editor.TokenLink, tok.link, false)
	set(editor.TokenInvalid, tok.invalid, false)
}

func mustAsset(name string) []byte {
	b, err := assets.FS.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return b
}

// assetBytes reads an embedded asset, reporting a missing file as an error
// instead of panicking (optional bundled fonts).
func assetBytes(name string) ([]byte, error) {
	return assets.FS.ReadFile(name)
}

// applyThemeNow switches the mounted window to name and rebuilds views that
// read colors. Existing editors get the new theme immediately.
func (a *App) applyThemeNow(name string) {
	a.applyTheme(name, true)
}

// previewTheme is the hover preview. While the settings dialog is open the
// mygo widget theme is left alone so its controls keep matching the dialog
// until a choice is committed; the workbench behind still previews live.
func (a *App) previewTheme(name string) {
	a.applyTheme(name, !a.settingsOpen.Peek())
}

func (a *App) applyTheme(name string, install bool) {
	if !applyThemeVars(name) {
		return
	}
	if install {
		installUITheme()
	}
	for _, t := range a.tabs.Peek() {
		if t.st != nil {
			t.st.Theme = editorTheme()
			t.st.Refresh()
		}
	}
	themeVersion.Update(func(v int) int { return v + 1 })
}

// setThemeSaved applies name and persists it as the chosen theme.
func (a *App) setThemeSaved(name string) {
	a.applyThemeNow(name)
	setThemeName.Set(name)
	chromeThemeTick.Update(func(v int) int { return v + 1 })
	// Rebuild the settings dialog with the new palette once a choice is
	// committed; hover previews deliberately skip this so the open theme
	// menu stays anchored.
	a.settingsRefresh.Update(func(v int) int { return v + 1 })
}

// restoreTheme returns to the saved theme after a menu hover preview.
func (a *App) restoreTheme() {
	if appliedThemeName != setThemeName.Peek() {
		a.applyThemeNow(setThemeName.Peek())
	}
}

// unpreviewTheme restores the saved theme shortly after the pointer leaves
// a menu item. If it moves straight onto another item, the scheduled
// restore sees that a new preview took over and does nothing, avoiding a
// double rebuild and flicker while sweeping the menu.
func (a *App) unpreviewTheme(name string) {
	time.AfterFunc(45*time.Millisecond, func() {
		postUI(func() {
			if appliedThemeName == name && setThemeName.Peek() != name {
				a.restoreTheme()
			}
		})
	})
}
