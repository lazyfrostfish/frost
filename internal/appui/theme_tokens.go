package appui

import s "github.com/egoist/mygo/style"

// godotDarkPalette follows the Godot 4 editor's default dark theme: the
// slate-blue chrome built from the 0.21/0.24/0.29 base colour and the
// #1D2229 editor surface, with Godot's #70BAFF accent.
func godotDarkPalette() palette {
	return palette{
		light:         false,
		frame:         s.Hex("#1D2229"),
		island:        s.Hex("#252B34"),
		elev:          s.Hex("#2F3743"),
		popup:         s.Hex("#252B34"),
		input:         s.Hex("#171B21"),
		hover:         s.Hex("#303743"),
		hoverStrong:   s.Hex("#3A4350"),
		selected:      s.RGBA(112, 186, 255, 0.20),
		selectedInact: s.Hex("#2C343F"),
		accent:        s.Hex("#70BAFF"),
		accentHover:   s.Hex("#8FCBFF"),
		accentPress:   s.Hex("#4C9FE8"),
		border:        s.RGBA(255, 255, 255, 0.08),
		borderStrong:  s.Hex("#3D4A5C"),
		borderSubtle:  s.RGBA(255, 255, 255, 0.05),
		textStrong:    s.Hex("#E8EEF5"),
		text:          s.Hex("#CDCFD2"),
		textSecond:    s.Hex("#A9B4C0"),
		textMuted:     s.Hex("#7D8895"),
		textSubtle:    s.Hex("#687381"),
		textFaint:     s.Hex("#55606C"),
		icon:          s.Hex("#B0BECE"),
		link:          s.Hex("#57B3FF"),
		danger:        s.Hex("#FF786B"),
		warning:       s.Hex("#FFDE66"),
		success:       s.Hex("#73F28C"),
		tabSel:        s.Hex("#2A313B"),
		tabBorder:     s.RGBA(255, 255, 255, 0.10),
		guide:         s.Hex("#2A323D"),
		guideActive:   s.Hex("#3B4757"),
		lineNum:       s.Hex("#66717F"),
		currentLine:   s.Hex("#252B34"),
		windowClose:   s.Hex("#FF786B"),
		scrollThumb:   s.RGBA(255, 255, 255, 0.16),
		white:         s.Hex("#FFFFFF"),
		folder:        s.Hex("#70BAFF"),
		guideLine:     s.RGBA(255, 255, 255, 0.06),
		shadow:        s.RGBA(0, 0, 0, 0.50),
		gitAdded:      s.Hex("#3D7A54"),
		gitModified:   s.Hex("#41669A"),
		gitDeleted:    s.Hex("#A45252"),
	}
}

// godotDarkTokens is the Godot 4 default GDScript/general syntax palette
// (editor/themes/editor_theme_manager.cpp default colours, converted from
// the 0..1 floats to hex): #FF7085 keywords, #FF8CCC control flow,
// #42FFC2 base types, #8FFFD8 engine types, #57B3FF functions,
// #BCE0FF members, #FFEDA1 strings and #A1FFE0 numbers on #1D2229.
func godotDarkTokens() tokenSet {
	return tok().with(func(t *tokenSet) {
		t.keyword = s.Hex("#FF7085")
		t.typ = s.Hex("#42FFC2")
		t.function = s.Hex("#57B3FF")
		t.variable = s.Hex("#CDCFD2")
		t.property = s.Hex("#BCE0FF")
		t.constant = s.Hex("#FF8CCC")
		t.number = s.Hex("#A1FFE0")
		t.str = s.Hex("#FFEDA1")
		t.escape = s.Hex("#FF8CCC")
		t.regexp = s.Hex("#FFEDA1")
		t.comment = s.Hex("#7B838D")
		t.operator = s.Hex("#ABC9FF")
		t.punct = s.Hex("#ABC9FF")
		t.tag = s.Hex("#FF7085")
		t.attribute = s.Hex("#FFEDA1")
		t.meta = s.Hex("#FF8CCC")
		t.heading = s.Hex("#57B3FF")
		t.link = s.Hex("#57B3FF")
		t.invalid = s.Hex("#FF786B")
	})
}

// orbitDarkPalette is Orbit's own dark scheme: a calm blue-black chrome with
// soft, low-saturation syntax colors meant for long sessions without glare.
func orbitDarkPalette() palette {
	return palette{
		light:         false,
		frame:         s.Hex("#14161B"),
		island:        s.Hex("#1B1E25"),
		elev:          s.Hex("#232832"),
		popup:         s.Hex("#1E222B"),
		input:         s.Hex("#101216"),
		hover:         s.Hex("#222731"),
		hoverStrong:   s.Hex("#2B313E"),
		selected:      s.RGBA(108, 158, 255, 0.17),
		selectedInact: s.Hex("#262C36"),
		accent:        s.Hex("#6C9EFF"),
		accentHover:   s.Hex("#84AEFF"),
		accentPress:   s.Hex("#5A8AE8"),
		border:        s.RGBA(255, 255, 255, 0.07),
		borderStrong:  s.Hex("#2C3240"),
		borderSubtle:  s.RGBA(255, 255, 255, 0.045),
		textStrong:    s.Hex("#E6E9EF"),
		text:          s.Hex("#D8DCE4"),
		textSecond:    s.Hex("#B0B7C4"),
		textMuted:     s.Hex("#7F8795"),
		textSubtle:    s.Hex("#6A7280"),
		textFaint:     s.Hex("#575E6A"),
		icon:          s.Hex("#A4ACBA"),
		link:          s.Hex("#7FB2FF"),
		danger:        s.Hex("#F07E7E"),
		warning:       s.Hex("#E8BD6A"),
		success:       s.Hex("#72B785"),
		tabSel:        s.Hex("#222732"),
		tabBorder:     s.RGBA(255, 255, 255, 0.10),
		guide:         s.Hex("#262B35"),
		guideActive:   s.Hex("#353C4A"),
		lineNum:       s.Hex("#666E7C"),
		currentLine:   s.Hex("#1F242D"),
		windowClose:   s.Hex("#F07E7E"),
		scrollThumb:   s.RGBA(255, 255, 255, 0.15),
		white:         s.Hex("#FFFFFF"),
		folder:        s.Hex("#89ACD8"),
		guideLine:     s.RGBA(255, 255, 255, 0.06),
		shadow:        s.RGBA(0, 0, 0, 0.50),
		gitAdded:      s.Hex("#3D7A54"),
		gitModified:   s.Hex("#41669A"),
		gitDeleted:    s.Hex("#A45252"),
	}
}

// orbitLightPalette is Orbit's own light scheme: warm paper white panels with
// ink-blue accents and muted, readable syntax colors.
func orbitLightPalette() palette {
	return palette{
		light:         true,
		frame:         s.Hex("#F2F4F7"),
		island:        s.Hex("#FFFFFF"),
		elev:          s.Hex("#E9EDF3"),
		popup:         s.Hex("#FFFFFF"),
		input:         s.Hex("#FFFFFF"),
		hover:         s.Hex("#EDF1F6"),
		hoverStrong:   s.Hex("#E1E7EF"),
		selected:      s.RGBA(58, 124, 226, 0.13),
		selectedInact: s.Hex("#E7ECF3"),
		accent:        s.Hex("#3A7CE2"),
		accentHover:   s.Hex("#4D8CEB"),
		accentPress:   s.Hex("#2D67C4"),
		border:        s.RGBA(0, 0, 0, 0.08),
		borderStrong:  s.Hex("#D2D8E1"),
		borderSubtle:  s.RGBA(0, 0, 0, 0.05),
		textStrong:    s.Hex("#20242B"),
		text:          s.Hex("#2B3038"),
		textSecond:    s.Hex("#4E5663"),
		textMuted:     s.Hex("#737B88"),
		textSubtle:    s.Hex("#858D99"),
		textFaint:     s.Hex("#9AA1AC"),
		icon:          s.Hex("#68707D"),
		link:          s.Hex("#2C6FD8"),
		danger:        s.Hex("#D9534F"),
		warning:       s.Hex("#B27A1A"),
		success:       s.Hex("#3F8F5C"),
		tabSel:        s.Hex("#EEF2F7"),
		tabBorder:     s.RGBA(0, 0, 0, 0.10),
		guide:         s.Hex("#E5E9EF"),
		guideActive:   s.Hex("#CDD4DE"),
		lineNum:       s.Hex("#9CA3AE"),
		currentLine:   s.Hex("#F6F8FB"),
		windowClose:   s.Hex("#E5534B"),
		scrollThumb:   s.RGBA(0, 0, 0, 0.18),
		white:         s.Hex("#FFFFFF"),
		folder:        s.Hex("#6E97C6"),
		guideLine:     s.RGBA(0, 0, 0, 0.06),
		shadow:        s.RGBA(15, 23, 42, 0.18),
		gitAdded:      s.Hex("#458A55"),
		gitModified:   s.Hex("#5278B0"),
		gitDeleted:    s.Hex("#B85050"),
	}
}

// tok is a compact builder for tokenSet so each theme reads as a color table.
type tokBuilder struct{ t tokenSet }

func tok() tokBuilder { return tokBuilder{} }

func (b tokBuilder) with(fn func(*tokenSet)) tokenSet {
	fn(&b.t)
	return b.t
}

// assignThemeTokens installs every theme's real editor syntax colors, bracket
// colors and Git gutter colors. Themes that only tweak chrome (darker, flat,
// mix, night-flat) inherit One Dark Pro's syntax scheme; colorblind and
// tritanopia variants are derived from GitHub's published scale substitutions
// (green becomes blue, red becomes orange for colour-blindness).
func assignThemeTokens(m map[string]palette) {
	for name, p := range m {
		switch name {
		case "orbit-dark":
			p.token = orbitDarkTokens()
			p.brackets = [4]s.Color{s.Hex("#E0B972"), s.Hex("#C39BFF"), s.Hex("#7FAEFF"), s.Hex("#7ED6B0")}
		case "orbit-light":
			p.token = orbitLightTokens()
			p.brackets = [4]s.Color{s.Hex("#A8671E"), s.Hex("#7A45B8"), s.Hex("#2D6CC9"), s.Hex("#2E7D4F")}
		case "islands-light":
			p.token = islandsLightTokens()
			p.brackets = [4]s.Color{s.Hex("#8A6D00"), s.Hex("#C2185B"), s.Hex("#1565C0"), s.Hex("#2E7D32")}
		case "islands-dark":
			p.token = islandsDarkTokens()
			p.brackets = [4]s.Color{s.Hex("#D5B778"), s.Hex("#C77DBB"), s.Hex("#56A8F5"), s.Hex("#6AAB73")}
		case "high-contrast":
			p.token = highContrastTokens(p.light)
			p.brackets = [4]s.Color{s.Hex("#FFD75F"), s.Hex("#FF9BD2"), s.Hex("#7FC6FF"), s.Hex("#8CFF9B")}
		case "solarized-light":
			p.token = solarizedTokens(true)
			p.brackets = [4]s.Color{s.Hex("#B58900"), s.Hex("#D33682"), s.Hex("#268BD2"), s.Hex("#859900")}
		case "solarized-dark":
			p.token = solarizedTokens(false)
			p.brackets = [4]s.Color{s.Hex("#B58900"), s.Hex("#D33682"), s.Hex("#268BD2"), s.Hex("#859900")}
		case "github-dark":
			p.token = githubDarkTokens()
			p.brackets = [4]s.Color{s.Hex("#FFA657"), s.Hex("#D2A8FF"), s.Hex("#79C0FF"), s.Hex("#7EE787")}
			p.gitAdded, p.gitModified, p.gitDeleted = s.Hex("#2E7D46"), s.Hex("#3A6AA8"), s.Hex("#A34A4A")
		case "github-dark-dimmed":
			p.token = githubDimmedTokens()
			p.brackets = [4]s.Color{s.Hex("#F69D50"), s.Hex("#DCBDFB"), s.Hex("#6CB6FF"), s.Hex("#8DDB8C")}
			p.gitAdded, p.gitModified, p.gitDeleted = s.Hex("#347D4A"), s.Hex("#3F6D9E"), s.Hex("#A34A4A")
		case "github-dark-high-contrast":
			p.token = githubDarkHighContrastTokens()
			p.brackets = [4]s.Color{s.Hex("#FFB757"), s.Hex("#DBB7FF"), s.Hex("#91CBFF"), s.Hex("#72F088")}
			p.gitAdded, p.gitModified, p.gitDeleted = s.Hex("#2E7D46"), s.Hex("#3A6AA8"), s.Hex("#A34A4A")
		case "github-dark-colorblind":
			base := githubDarkTokens()
			p.token = withToken(base, func(t *tokenSet) {
				t.keyword, t.operator = s.Hex("#FFA657"), s.Hex("#FFA657")
				t.typ, t.property, t.tag = s.Hex("#79C0FF"), s.Hex("#79C0FF"), s.Hex("#79C0FF")
			})
			p.brackets = [4]s.Color{s.Hex("#FFA657"), s.Hex("#D2A8FF"), s.Hex("#79C0FF"), s.Hex("#A5D6FF")}
		case "github-dark-tritanopia":
			base := githubDarkTokens()
			p.token = withToken(base, func(t *tokenSet) {
				t.keyword, t.operator = s.Hex("#FF9A8A"), s.Hex("#FF9A8A")
				t.typ, t.property, t.tag = s.Hex("#B7A6FF"), s.Hex("#B7A6FF"), s.Hex("#B7A6FF")
				t.function, t.meta = s.Hex("#E3B7FF"), s.Hex("#E3B7FF")
			})
			p.brackets = [4]s.Color{s.Hex("#FF9A8A"), s.Hex("#D2A8FF"), s.Hex("#B7A6FF"), s.Hex("#FFD580")}
		case "github-light":
			p.token = githubLightTokens()
			p.brackets = [4]s.Color{s.Hex("#953800"), s.Hex("#8250DF"), s.Hex("#0550AE"), s.Hex("#116329")}
			p.gitAdded, p.gitModified, p.gitDeleted = s.Hex("#2E8A4E"), s.Hex("#4A6FA8"), s.Hex("#B85050")
		case "github-light-colorblind":
			base := githubLightTokens()
			p.token = withToken(base, func(t *tokenSet) {
				t.typ, t.property, t.tag = s.Hex("#0550AE"), s.Hex("#0550AE"), s.Hex("#0550AE")
				t.keyword, t.operator = s.Hex("#953800"), s.Hex("#953800")
			})
		case "github-light-high-contrast":
			p.token = githubLightHighContrastTokens()
			p.brackets = [4]s.Color{s.Hex("#702C00"), s.Hex("#622CBC"), s.Hex("#023B95"), s.Hex("#024C1A")}
		case "github-light-tritanopia":
			base := githubLightTokens()
			p.token = withToken(base, func(t *tokenSet) {
				t.keyword, t.operator = s.Hex("#B35900"), s.Hex("#B35900")
				t.typ, t.property, t.tag = s.Hex("#6F42C1"), s.Hex("#6F42C1"), s.Hex("#6F42C1")
			})
		case "one-dark-pro", "one-dark-pro-darker", "one-dark-pro-flat", "one-dark-pro-mix", "one-dark-pro-night-flat":
			p.token = oneDarkTokens()
			p.brackets = [4]s.Color{s.Hex("#E5C07B"), s.Hex("#E06C9F"), s.Hex("#61AFEF"), s.Hex("#98C379")}
			p.gitAdded, p.gitModified, p.gitDeleted = s.Hex("#4A7A54"), s.Hex("#4A6A9E"), s.Hex("#A25555")
		case "godot-dark":
			p.token = godotDarkTokens()
			p.brackets = [4]s.Color{s.Hex("#FF7085"), s.Hex("#42FFC2"), s.Hex("#57B3FF"), s.Hex("#FF8CCC")}
			p.gitAdded, p.gitModified, p.gitDeleted = s.Hex("#4E9A63"), s.Hex("#4A82B8"), s.Hex("#B75A55")
		case "vscode":
			p.token = vscodeDarkTokens()
			p.brackets = [4]s.Color{s.Hex("#C586C0"), s.Hex("#569CD6"), s.Hex("#4EC9B0"), s.Hex("#CE9178")}
			p.gitAdded, p.gitModified, p.gitDeleted = s.Hex("#4A7A54"), s.Hex("#4A6A9E"), s.Hex("#A25555")
		case "xcode-dark":
			p.token = xcodeDarkTokens()
			p.brackets = [4]s.Color{s.Hex("#FF7AB2"), s.Hex("#6BDFFF"), s.Hex("#78C2B3"), s.Hex("#D9C97C")}
			p.gitAdded, p.gitModified, p.gitDeleted = s.Hex("#3D8F63"), s.Hex("#4A84C4"), s.Hex("#C7554B")
		case "xcode-light":
			p.token = xcodeLightTokens()
			p.brackets = [4]s.Color{s.Hex("#AD3DA4"), s.Hex("#0B4F79"), s.Hex("#3E8087"), s.Hex("#272AD8")}
			p.gitAdded, p.gitModified, p.gitDeleted = s.Hex("#2E8B57"), s.Hex("#3E7BB6"), s.Hex("#C0392B")
		}
		m[name] = p
	}
}

func withToken(t tokenSet, fn func(*tokenSet)) tokenSet {
	fn(&t)
	return t
}

// orbitDarkTokens keeps saturation low and hues well separated.
func orbitDarkTokens() tokenSet {
	return tok().with(func(t *tokenSet) {
		t.keyword = s.Hex("#C39BFF")
		t.typ = s.Hex("#7ED6B0")
		t.function = s.Hex("#7FAEFF")
		t.variable = s.Hex("#D8DCE4")
		t.property = s.Hex("#6FD0DE")
		t.constant = s.Hex("#F0B36A")
		t.number = s.Hex("#F0B36A")
		t.str = s.Hex("#9FD58B")
		t.escape = s.Hex("#F0B36A")
		t.regexp = s.Hex("#E6A9A9")
		t.comment = s.Hex("#6F7785")
		t.operator = s.Hex("#C2C8D4")
		t.punct = s.Hex("#99A2B2")
		t.tag = s.Hex("#E89696")
		t.attribute = s.Hex("#F0CE87")
		t.meta = s.Hex("#B9A8F2")
		t.heading = s.Hex("#7FAEFF")
		t.link = s.Hex("#7FB2FF")
		t.invalid = s.Hex("#F27E7E")
	})
}

func orbitLightTokens() tokenSet {
	return tok().with(func(t *tokenSet) {
		t.keyword = s.Hex("#7A45B8")
		t.typ = s.Hex("#1E7A6B")
		t.function = s.Hex("#2D6CC9")
		t.variable = s.Hex("#2B3038")
		t.property = s.Hex("#1F7F92")
		t.constant = s.Hex("#A8671E")
		t.number = s.Hex("#A8671E")
		t.str = s.Hex("#2F7F50")
		t.escape = s.Hex("#A8671E")
		t.regexp = s.Hex("#B45C6A")
		t.comment = s.Hex("#8B929E")
		t.operator = s.Hex("#444C59")
		t.punct = s.Hex("#5C6574")
		t.tag = s.Hex("#B04A7A")
		t.attribute = s.Hex("#9A6B2F")
		t.meta = s.Hex("#7E67B5")
		t.heading = s.Hex("#2D6CC9")
		t.link = s.Hex("#2C6FD8")
		t.invalid = s.Hex("#C94A4A")
	})
}

// islandsDarkTokens comes from JetBrains' Islands Dark editor scheme export.
func islandsDarkTokens() tokenSet {
	return tok().with(func(t *tokenSet) {
		t.keyword = s.Hex("#CF8E6D")
		t.typ = s.Hex("#BCBEC4")
		t.function = s.Hex("#56A8F5")
		t.variable = s.Hex("#BCBEC4")
		t.property = s.Hex("#C77DBB")
		t.constant = s.Hex("#C77DBB")
		t.number = s.Hex("#2AACB8")
		t.str = s.Hex("#6AAB73")
		t.escape = s.Hex("#CF8E6D")
		t.regexp = s.Hex("#42C3D4")
		t.comment = s.Hex("#7A7E85")
		t.operator = s.Hex("#BCBEC4")
		t.punct = s.Hex("#BCBEC4")
		t.tag = s.Hex("#D5B778")
		t.attribute = s.Hex("#BCBEC4")
		t.meta = s.Hex("#B3AE60")
		t.heading = s.Hex("#C77DBB")
		t.link = s.Hex("#57AAF7")
		t.invalid = s.Hex("#F75464")
	})
}

// islandsLightTokens comes from JetBrains' Islands Light editor scheme export.
func islandsLightTokens() tokenSet {
	return tok().with(func(t *tokenSet) {
		t.keyword = s.Hex("#0033B3")
		t.typ = s.Hex("#000000")
		t.function = s.Hex("#00627A")
		t.variable = s.Hex("#080808")
		t.property = s.Hex("#871094")
		t.constant = s.Hex("#871094")
		t.number = s.Hex("#1750EB")
		t.str = s.Hex("#067D17")
		t.escape = s.Hex("#0037A6")
		t.regexp = s.Hex("#264EFF")
		t.comment = s.Hex("#8C8C8C")
		t.operator = s.Hex("#080808")
		t.punct = s.Hex("#080808")
		t.tag = s.Hex("#0033B3")
		t.attribute = s.Hex("#174AD4")
		t.meta = s.Hex("#9E880D")
		t.heading = s.Hex("#871094")
		t.link = s.Hex("#00627A")
		t.invalid = s.Hex("#F50000")
	})
}

// highContrastTokens brightens the Islands Dark syntax colors for the
// high-contrast accessibility theme.
func highContrastTokens(light bool) tokenSet {
	if light {
		return tok().with(func(t *tokenSet) {
			t.keyword = s.Hex("#0033B3")
			t.typ = s.Hex("#000000")
			t.function = s.Hex("#005A70")
			t.variable = s.Hex("#000000")
			t.property = s.Hex("#7A0E85")
			t.constant = s.Hex("#7A0E85")
			t.number = s.Hex("#1040C8")
			t.str = s.Hex("#006B14")
			t.escape = s.Hex("#00337F")
			t.regexp = s.Hex("#1B3BE0")
			t.comment = s.Hex("#5E6168")
			t.operator = s.Hex("#000000")
			t.punct = s.Hex("#000000")
			t.tag = s.Hex("#0033B3")
			t.attribute = s.Hex("#1039B8")
			t.meta = s.Hex("#7A6B00")
			t.heading = s.Hex("#7A0E85")
			t.link = s.Hex("#005A70")
			t.invalid = s.Hex("#D00000")
		})
	}
	return tok().with(func(t *tokenSet) {
		t.keyword = s.Hex("#FFB38A")
		t.typ = s.Hex("#F2F2F2")
		t.function = s.Hex("#7FC6FF")
		t.variable = s.Hex("#F2F2F2")
		t.property = s.Hex("#F5A3D8")
		t.constant = s.Hex("#F5A3D8")
		t.number = s.Hex("#5FE3F0")
		t.str = s.Hex("#8CFF9B")
		t.escape = s.Hex("#FFB38A")
		t.regexp = s.Hex("#5FE3F0")
		t.comment = s.Hex("#C0C4CC")
		t.operator = s.Hex("#FFFFFF")
		t.punct = s.Hex("#DDDDDD")
		t.tag = s.Hex("#FFD580")
		t.attribute = s.Hex("#E8E8E8")
		t.meta = s.Hex("#E5D68A")
		t.heading = s.Hex("#7FC6FF")
		t.link = s.Hex("#7FC6FF")
		t.invalid = s.Hex("#FF8080")
	})
}

// solarizedTokens follows the canonical Ethan Schoonover palette as used by
// VS Code's built-in Solarized themes.
func solarizedTokens(light bool) tokenSet {
	variable := s.Hex("#839496")
	comment := s.Hex("#586E75")
	punct := s.Hex("#839496")
	if light {
		variable = s.Hex("#657B83")
		comment = s.Hex("#93A1A1")
		punct = s.Hex("#657B83")
	}
	return tok().with(func(t *tokenSet) {
		t.keyword = s.Hex("#859900")
		t.typ = s.Hex("#CB4B16")
		t.function = s.Hex("#268BD2")
		t.variable = variable
		t.property = s.Hex("#93A1A1")
		if light {
			t.property = s.Hex("#586E75")
		}
		t.constant = s.Hex("#CB4B16")
		t.number = s.Hex("#D33682")
		t.str = s.Hex("#2AA198")
		t.escape = s.Hex("#CB4B16")
		t.regexp = s.Hex("#DC322F")
		t.comment = comment
		t.operator = s.Hex("#859900")
		t.punct = punct
		t.tag = s.Hex("#268BD2")
		t.attribute = s.Hex("#93A1A1")
		if light {
			t.attribute = s.Hex("#586E75")
		}
		t.meta = s.Hex("#B58900")
		t.heading = s.Hex("#268BD2")
		t.link = s.Hex("#268BD2")
		t.invalid = s.Hex("#DC322F")
	})
}

// githubDarkTokens mirrors the current primer/github-vscode-theme dark syntax
// colours from Primer Primitives (dark scale): red.3 keywords, orange.2
// classes/variables, purple.2 functions, blue.2 constants/numbers, blue.1
// strings, green.1 tags/regexps and neutral.9 comments.
func githubDarkTokens() tokenSet {
	return tok().with(func(t *tokenSet) {
		t.keyword = s.Hex("#FF7B72")
		t.typ = s.Hex("#FFA657")
		t.function = s.Hex("#D2A8FF")
		t.variable = s.Hex("#FFA657")
		t.property = s.Hex("#79C0FF")
		t.constant = s.Hex("#79C0FF")
		t.number = s.Hex("#79C0FF")
		t.str = s.Hex("#A5D6FF")
		t.escape = s.Hex("#79C0FF")
		t.regexp = s.Hex("#7EE787")
		t.comment = s.Hex("#9198A1")
		t.operator = s.Hex("#FF7B72")
		t.punct = s.Hex("#E6EDF3")
		t.tag = s.Hex("#7EE787")
		t.attribute = s.Hex("#79C0FF")
		t.meta = s.Hex("#D2A8FF")
		t.heading = s.Hex("#79C0FF")
		t.link = s.Hex("#A5D6FF")
		t.invalid = s.Hex("#FFA198")
	})
}

// githubLightTokens mirrors the current primer/github-vscode-theme light
// syntax colours (light scale): red.5 keywords, orange.6 classes/variables,
// purple.5 functions, blue.6 constants, blue.8 strings, neutral.9 comments.
func githubLightTokens() tokenSet {
	return tok().with(func(t *tokenSet) {
		t.keyword = s.Hex("#CF222E")
		t.typ = s.Hex("#953800")
		t.function = s.Hex("#8250DF")
		t.variable = s.Hex("#953800")
		t.property = s.Hex("#0550AE")
		t.constant = s.Hex("#0550AE")
		t.number = s.Hex("#0550AE")
		t.str = s.Hex("#0A3069")
		t.escape = s.Hex("#0550AE")
		t.regexp = s.Hex("#116329")
		t.comment = s.Hex("#59636E")
		t.operator = s.Hex("#CF222E")
		t.punct = s.Hex("#1F2328")
		t.tag = s.Hex("#116329")
		t.attribute = s.Hex("#0550AE")
		t.meta = s.Hex("#8250DF")
		t.heading = s.Hex("#0550AE")
		t.link = s.Hex("#0A3069")
		t.invalid = s.Hex("#82071E")
	})
}

func githubDimmedTokens() tokenSet {
	return tok().with(func(t *tokenSet) {
		t.keyword = s.Hex("#F47067")
		t.typ = s.Hex("#8DDB8C")
		t.function = s.Hex("#DCBDFB")
		t.variable = s.Hex("#F69D50")
		t.property = s.Hex("#8DDB8C")
		t.constant = s.Hex("#6CB6FF")
		t.number = s.Hex("#6CB6FF")
		t.str = s.Hex("#96D0FF")
		t.escape = s.Hex("#96D0FF")
		t.regexp = s.Hex("#96D0FF")
		t.comment = s.Hex("#768390")
		t.operator = s.Hex("#F47067")
		t.punct = s.Hex("#ADBAC7")
		t.tag = s.Hex("#8DDB8C")
		t.attribute = s.Hex("#6CB6FF")
		t.meta = s.Hex("#DCBDFB")
		t.heading = s.Hex("#6CB6FF")
		t.link = s.Hex("#96D0FF")
		t.invalid = s.Hex("#FF938A")
	})
}

func githubDarkHighContrastTokens() tokenSet {
	return tok().with(func(t *tokenSet) {
		t.keyword = s.Hex("#FF9492")
		t.typ = s.Hex("#72F088")
		t.function = s.Hex("#DBB7FF")
		t.variable = s.Hex("#FFB757")
		t.property = s.Hex("#72F088")
		t.constant = s.Hex("#91CBFF")
		t.number = s.Hex("#91CBFF")
		t.str = s.Hex("#ADDCFF")
		t.escape = s.Hex("#ADDCFF")
		t.regexp = s.Hex("#ADDCFF")
		t.comment = s.Hex("#BDC4CC")
		t.operator = s.Hex("#FF9492")
		t.punct = s.Hex("#F0F3F6")
		t.tag = s.Hex("#72F088")
		t.attribute = s.Hex("#91CBFF")
		t.meta = s.Hex("#DBB7FF")
		t.heading = s.Hex("#91CBFF")
		t.link = s.Hex("#ADDCFF")
		t.invalid = s.Hex("#FFB1AF")
	})
}

func githubLightHighContrastTokens() tokenSet {
	return tok().with(func(t *tokenSet) {
		t.keyword = s.Hex("#A0111F")
		t.typ = s.Hex("#024C1A")
		t.function = s.Hex("#622CBC")
		t.variable = s.Hex("#702C00")
		t.property = s.Hex("#024C1A")
		t.constant = s.Hex("#023B95")
		t.number = s.Hex("#023B95")
		t.str = s.Hex("#032563")
		t.escape = s.Hex("#032563")
		t.regexp = s.Hex("#032563")
		t.comment = s.Hex("#66707B")
		t.operator = s.Hex("#A0111F")
		t.punct = s.Hex("#0E1116")
		t.tag = s.Hex("#024C1A")
		t.attribute = s.Hex("#023B95")
		t.meta = s.Hex("#622CBC")
		t.heading = s.Hex("#023B95")
		t.link = s.Hex("#032563")
		t.invalid = s.Hex("#6E011A")
	})
}

// oneDarkTokens is the One Dark Pro palette shared by all its variants.
func oneDarkTokens() tokenSet {
	return tok().with(func(t *tokenSet) {
		t.keyword = s.Hex("#C678DD")
		t.typ = s.Hex("#E5C07B")
		t.function = s.Hex("#61AFEF")
		t.variable = s.Hex("#E06C75")
		t.property = s.Hex("#E06C75")
		t.constant = s.Hex("#D19A66")
		t.number = s.Hex("#D19A66")
		t.str = s.Hex("#98C379")
		t.escape = s.Hex("#56B6C2")
		t.regexp = s.Hex("#56B6C2")
		t.comment = s.Hex("#5C6370")
		t.operator = s.Hex("#56B6C2")
		t.punct = s.Hex("#ABB2BF")
		t.tag = s.Hex("#E06C75")
		t.attribute = s.Hex("#D19A66")
		t.meta = s.Hex("#E5C07B")
		t.heading = s.Hex("#E06C75")
		t.link = s.Hex("#C678DD")
		t.invalid = s.Hex("#FFFFFF")
	})
}

// vscodeDarkTokens is the Visual Studio Code Dark+ palette.
func vscodeDarkTokens() tokenSet {
	return tok().with(func(t *tokenSet) {
		t.keyword = s.Hex("#569CD6")
		t.typ = s.Hex("#4EC9B0")
		t.function = s.Hex("#DCDCAA")
		t.variable = s.Hex("#9CDCFE")
		t.property = s.Hex("#9CDCFE")
		t.constant = s.Hex("#4FC1FF")
		t.number = s.Hex("#B5CEA8")
		t.str = s.Hex("#CE9178")
		t.escape = s.Hex("#D7BA7D")
		t.regexp = s.Hex("#D16969")
		t.comment = s.Hex("#6A9955")
		t.operator = s.Hex("#D4D4D4")
		t.punct = s.Hex("#D4D4D4")
		t.tag = s.Hex("#569CD6")
		t.attribute = s.Hex("#9CDCFE")
		t.meta = s.Hex("#569CD6")
		t.heading = s.Hex("#569CD6")
		t.link = s.Hex("#3794FF")
		t.invalid = s.Hex("#F44747")
	})
}

// xcodeDarkTokens follows Xcode's modern Default (Dark) theme (Xcode 14+):
// pink keywords, coral strings, teal functions, cyan types/variables, amber
// numbers, violet constants and cool grey comments.
func xcodeDarkTokens() tokenSet {
	return tok().with(func(t *tokenSet) {
		t.keyword = s.Hex("#FF7AB2")
		t.typ = s.Hex("#6BDFFF")
		t.function = s.Hex("#78C2B3")
		t.variable = s.Hex("#4EB0CC")
		t.property = s.Hex("#4EB0CC")
		t.constant = s.Hex("#B281EB")
		t.number = s.Hex("#D9C97C")
		t.str = s.Hex("#FF8170")
		t.escape = s.Hex("#D9C97C")
		t.regexp = s.Hex("#FF8170")
		t.comment = s.Hex("#7F8C98")
		t.operator = s.Hex("#DFDFE0")
		t.punct = s.Hex("#DFDFE0")
		t.tag = s.Hex("#FF7AB2")
		t.attribute = s.Hex("#FFA14F")
		t.meta = s.Hex("#FFA14F")
		t.heading = s.Hex("#FF7AB2")
		t.link = s.Hex("#6BDFFF")
		t.invalid = s.Hex("#FF8170")
	})
}

// xcodeLightTokens follows Xcode's modern Default (Light) theme.
func xcodeLightTokens() tokenSet {
	return tok().with(func(t *tokenSet) {
		t.keyword = s.Hex("#AD3DA4")
		t.typ = s.Hex("#0B4F79")
		t.function = s.Hex("#3E8087")
		t.variable = s.Hex("#0F68A0")
		t.property = s.Hex("#0F68A0")
		t.constant = s.Hex("#804FB8")
		t.number = s.Hex("#272AD8")
		t.str = s.Hex("#D12F1B")
		t.escape = s.Hex("#78492A")
		t.regexp = s.Hex("#D12F1B")
		t.comment = s.Hex("#707F8C")
		t.operator = s.Hex("#262626")
		t.punct = s.Hex("#262626")
		t.tag = s.Hex("#AD3DA4")
		t.attribute = s.Hex("#78492A")
		t.meta = s.Hex("#78492A")
		t.heading = s.Hex("#AD3DA4")
		t.link = s.Hex("#0B4F79")
		t.invalid = s.Hex("#D12F1B")
	})
}
