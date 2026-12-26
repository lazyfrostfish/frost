package appui

import (
	"reflect"
	"testing"
)

func TestClampSettingsDefaultsInvalidValues(t *testing.T) {
	p := clampSettings(persistedSettings{})
	def := settingsDefaults()

	// Every clamped field on a zero value must fall back to its default.
	if p.FontSize != 13 || p.LineHeight != 1.6 || p.TabSize != 4 || p.UIScale != 100 {
		t.Errorf("numeric defaults after clamp = %v %v %v %v", p.FontSize, p.LineHeight, p.TabSize, p.UIScale)
	}
	if p.SettingsW != 1000 || p.SettingsH != 620 {
		t.Errorf("settings size = %v x %v, want default", p.SettingsW, p.SettingsH)
	}
	if p.LineNumbers != "开" || p.Theme != "orbit-dark" || p.Keymap != "default" {
		t.Errorf("enum defaults = %q %q %q", p.LineNumbers, p.Theme, p.Keymap)
	}
	if p.TerminalSize != 12.5 || p.UIFontSize != 13 || p.AutoSaveDelay != 0.8 {
		t.Errorf("terminal/UI defaults = %v %v %v", p.TerminalSize, p.UIFontSize, p.AutoSaveDelay)
	}
	if p.Language != "zh" || p.DefaultShell != "powershell" || p.CursorStyle != "bar" {
		t.Errorf("locale defaults = %q %q %q", p.Language, p.DefaultShell, p.CursorStyle)
	}
	if p.Whitespace != "selection" || p.IndentMode != "auto" || p.WrapIndent != "same" {
		t.Errorf("editor enums = %q %q %q", p.Whitespace, p.IndentMode, p.WrapIndent)
	}
	if p.UIFont != "Inter" || p.EditorFont != "JetBrains Mono" || p.TerminalFont != "JetBrainsMono Nerd Font" {
		t.Errorf("font defaults = %q %q %q", p.UIFont, p.EditorFont, p.TerminalFont)
	}
	// HoverDelay 0 is a valid boundary value (keep default delay), so the
	// zero struct keeps it.
	if p.FontWeight != 400 || p.HoverDelay != 0 || p.MarkdownFontSize != 14 {
		t.Errorf("typography defaults = %v %v %v", p.FontWeight, p.HoverDelay, p.MarkdownFontSize)
	}
	if p.MarkdownWidth != "standard" || p.MarkdownSplitPos != "right" || p.ConsoleTheme != "theme" {
		t.Errorf("markdown defaults = %q %q %q", p.MarkdownWidth, p.MarkdownSplitPos, p.ConsoleTheme)
	}
	// BackgroundOpacity 0 and BackgroundSaturation 0 are valid boundary
	// values; Blur 0 is the default.
	if p.LspTimeout != 120 || p.BackgroundOpacity != 0 || p.BackgroundBlur != 0 || p.BackgroundSaturation != 0 {
		t.Errorf("background defaults = %v %v %v %v", p.LspTimeout, p.BackgroundOpacity, p.BackgroundBlur, p.BackgroundSaturation)
	}
	if p.SurfaceOpacity != 85 || p.PopupOpacity != 95 {
		t.Errorf("surface defaults = %v %v", p.SurfaceOpacity, p.PopupOpacity)
	}
	if p.BackgroundFill != "cover" || p.BackgroundPosition != "center" || p.BackgroundScope != "all" {
		t.Errorf("background placement = %q %q %q", p.BackgroundFill, p.BackgroundPosition, p.BackgroundScope)
	}
	if p.FileEncoding != "UTF-8" || p.ProjectEncoding != "UTF-8" || p.PropertiesEncoding != "ISO-8859-1" {
		t.Errorf("encoding defaults = %q %q %q", p.FileEncoding, p.ProjectEncoding, p.PropertiesEncoding)
	}
	if p.Density != "comfortable" || p.Accent != "" {
		t.Errorf("density/accent = %q %q", p.Density, p.Accent)
	}
	// Defaults must already be clamped, so they are idempotent.
	if again := clampSettings(def); !reflect.DeepEqual(again, def) {
		t.Error("clampSettings(settingsDefaults()) is not idempotent")
	}
}

func TestClampSettingsBoundariesAndValidValues(t *testing.T) {
	// In-range extremes stay untouched.
	in := persistedSettings{
		FontSize: 10, LineHeight: 1.2, TabSize: 2, UIScale: 75,
		SettingsW: 760, SettingsH: 520, TerminalSize: 9, UIFontSize: 10,
		AutoSaveDelay: 0.2, FontWeight: 100, HoverDelay: 0, MarkdownFontSize: 10,
		LspTimeout: 5, BackgroundOpacity: 0, BackgroundBlur: 0, BackgroundSaturation: 0,
		SurfaceOpacity: 10, PopupOpacity: 10,
		LineNumbers: "相对", Theme: "orbit-dark", Keymap: "vim", Density: "compact",
		DefaultShell: "wsl", CursorStyle: "block", Whitespace: "all", IndentMode: "tabs",
		WrapIndent: "deeper", MarkdownWidth: "full", MarkdownSplitPos: "left",
		ConsoleTheme: "godot", BackgroundFill: "contain", BackgroundPosition: "bottom-right",
		BackgroundScope: "editor", Language: "en", FileEncoding: "GBK",
		ProjectEncoding: "GBK", PropertiesEncoding: "GBK", UIFont: "Inter",
		EditorFont: "JetBrains Mono", TerminalFont: "JetBrainsMono Nerd Font",
		Accent: "#3574F0",
	}
	if got := clampSettings(in); !reflect.DeepEqual(got, in) {
		t.Errorf("valid boundary values were modified:\n got %+v\nwant %+v", got, in)
	}

	// Above the upper bound resets to default.
	high := persistedSettings{
		FontSize: 27, LineHeight: 2.5, TabSize: 9, UIScale: 151,
		SettingsW: 1161, SettingsH: 681, TerminalSize: 21, UIFontSize: 21,
		AutoSaveDelay: 10.1, FontWeight: 950, HoverDelay: 3001, MarkdownFontSize: 33,
		LspTimeout: 121, BackgroundOpacity: 101, BackgroundBlur: 81, BackgroundSaturation: 201,
		SurfaceOpacity: 101, PopupOpacity: 101,
	}
	got := clampSettings(high)
	if got.FontSize != 13 || got.LineHeight != 1.6 || got.TabSize != 4 || got.UIScale != 100 {
		t.Errorf("high numeric clamp = %v %v %v %v", got.FontSize, got.LineHeight, got.TabSize, got.UIScale)
	}
	if got.SettingsW != 1000 || got.SettingsH != 620 || got.TerminalSize != 12.5 || got.UIFontSize != 13 {
		t.Errorf("high sizes clamp = %v %v %v %v", got.SettingsW, got.SettingsH, got.TerminalSize, got.UIFontSize)
	}
	if got.AutoSaveDelay != 0.8 || got.FontWeight != 400 || got.HoverDelay != 500 || got.MarkdownFontSize != 14 {
		t.Errorf("high typography clamp = %v %v %v %v", got.AutoSaveDelay, got.FontWeight, got.HoverDelay, got.MarkdownFontSize)
	}
	if got.LspTimeout != 120 || got.BackgroundOpacity != 100 || got.BackgroundBlur != 0 || got.BackgroundSaturation != 100 {
		t.Errorf("high background clamp = %v %v %v %v", got.LspTimeout, got.BackgroundOpacity, got.BackgroundBlur, got.BackgroundSaturation)
	}
	if got.SurfaceOpacity != 85 || got.PopupOpacity != 95 {
		t.Errorf("high opacity clamp = %v %v", got.SurfaceOpacity, got.PopupOpacity)
	}

	// Enum values outside the allowed set fall back to defaults.
	bad := clampSettings(persistedSettings{
		LineNumbers: "bogus", Theme: "nope", Keymap: "bogus", Density: "huge",
		DefaultShell: "fish", CursorStyle: "blocky", Whitespace: "weird",
		IndentMode: "mixed", WrapIndent: "odd", MarkdownWidth: "narrow",
		MarkdownSplitPos: "center", ConsoleTheme: "matrix", BackgroundFill: "tile",
		BackgroundPosition: "middle", BackgroundScope: "window", Accent: "#123456",
		FileEncoding: "BOGUS-ENC", ProjectEncoding: "UTF-7", PropertiesEncoding: "",
		Language: "fr", UIFont: "", EditorFont: "", TerminalFont: "",
	})
	wants := map[string]string{
		"LineNumbers":        "开",
		"Theme":              "orbit-dark",
		"Keymap":             "default",
		"Density":            "comfortable",
		"DefaultShell":       "powershell",
		"CursorStyle":        "bar",
		"Whitespace":         "selection",
		"IndentMode":         "auto",
		"WrapIndent":         "same",
		"MarkdownWidth":      "standard",
		"MarkdownSplitPos":   "right",
		"ConsoleTheme":       "theme",
		"BackgroundFill":     "cover",
		"BackgroundPosition": "center",
		"BackgroundScope":    "all",
		"Accent":             "",
		"FileEncoding":       "UTF-8",
		"ProjectEncoding":    "UTF-8",
		"PropertiesEncoding": "ISO-8859-1",
		"Language":           "zh",
		"UIFont":             "Inter",
		"EditorFont":         "JetBrains Mono",
		"TerminalFont":       "JetBrainsMono Nerd Font",
	}
	gotVals := map[string]string{
		"LineNumbers": bad.LineNumbers, "Theme": bad.Theme, "Keymap": bad.Keymap,
		"Density": bad.Density, "DefaultShell": bad.DefaultShell, "CursorStyle": bad.CursorStyle,
		"Whitespace": bad.Whitespace, "IndentMode": bad.IndentMode, "WrapIndent": bad.WrapIndent,
		"MarkdownWidth": bad.MarkdownWidth, "MarkdownSplitPos": bad.MarkdownSplitPos,
		"ConsoleTheme": bad.ConsoleTheme, "BackgroundFill": bad.BackgroundFill,
		"BackgroundPosition": bad.BackgroundPosition, "BackgroundScope": bad.BackgroundScope,
		"Accent": bad.Accent, "FileEncoding": bad.FileEncoding, "ProjectEncoding": bad.ProjectEncoding,
		"PropertiesEncoding": bad.PropertiesEncoding, "Language": bad.Language,
		"UIFont": bad.UIFont, "EditorFont": bad.EditorFont, "TerminalFont": bad.TerminalFont,
	}
	for k, want := range wants {
		if gotVals[k] != want {
			t.Errorf("%s = %q, want %q", k, gotVals[k], want)
		}
	}
}

func TestClampSettingsPreservesKnownThemesAndAccents(t *testing.T) {
	for _, theme := range []string{"orbit-dark", "orbit-light"} {
		if got := clampSettings(persistedSettings{Theme: theme}); got.Theme != theme {
			t.Errorf("theme %q was replaced with %q", theme, got.Theme)
		}
	}
	for _, accent := range []string{"#3574F0", "#8B5CF6", "#10B981", "#F59E0B", "#EC4899", "#06B6D4", ""} {
		if got := clampSettings(persistedSettings{Accent: accent}); got.Accent != accent {
			t.Errorf("accent %q was replaced with %q", accent, got.Accent)
		}
	}
	if validAccentPreset("#FFFFFF") {
		t.Error("#FFFFFF should not be an accent preset")
	}
}

func TestClampSettingsDialogBounds(t *testing.T) {
	cases := []struct {
		w, h         float32
		wantW, wantH float32
	}{
		{1000, 620, 1000, 620},
		{760, 520, 760, 520},
		{1160, 680, 1160, 680},
		{100, 100, 760, 520},
		{5000, 5000, 1160, 680},
	}
	for _, tc := range cases {
		w, h := clampSettingsDialog(tc.w, tc.h)
		if w != tc.wantW || h != tc.wantH {
			t.Errorf("clampSettingsDialog(%v,%v) = %v,%v want %v,%v", tc.w, tc.h, w, h, tc.wantW, tc.wantH)
		}
	}
}

func TestSettingsDefaultsMatchSignals(t *testing.T) {
	def := settingsDefaults()
	checks := []struct {
		name string
		want any
		got  any
	}{
		{"FontSize", def.FontSize, setFontSize.Peek()},
		{"LineHeight", def.LineHeight, setLineHeight.Peek()},
		{"TabSize", def.TabSize, setTabSize.Peek()},
		{"LineNumbers", def.LineNumbers, setLineNumbers.Peek()},
		{"Theme", def.Theme, setThemeName.Peek()},
		{"Keymap", def.Keymap, setKeymap.Peek()},
		{"UIScale", def.UIScale, setUIScale.Peek()},
		{"UIFont", def.UIFont, setUIFont.Peek()},
		{"UIFontSize", def.UIFontSize, setUIFontSize.Peek()},
		{"Language", def.Language, setLanguage.Peek()},
		{"EditorFont", def.EditorFont, setEditorFont.Peek()},
		{"TerminalFont", def.TerminalFont, setTerminalFont.Peek()},
		{"TerminalSize", def.TerminalSize, setTerminalSize.Peek()},
		{"DefaultShell", def.DefaultShell, setDefaultShell.Peek()},
		{"LspTimeout", def.LspTimeout, setLspTimeout.Peek()},
		{"FileEncoding", def.FileEncoding, setFileEncoding.Peek()},
		{"ProjectEncoding", def.ProjectEncoding, setProjectEncoding.Peek()},
		{"PropertiesEncoding", def.PropertiesEncoding, setPropertiesEncoding.Peek()},
		{"SoftWrapPatterns", def.SoftWrapPatterns, setSoftWrapPatterns.Peek()},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s signal default = %v, settingsDefaults = %v", c.name, c.got, c.want)
		}
	}
}

func TestCurrentSettingsReflectsSignals(t *testing.T) {
	// Save & restore the signals touched here so other tests stay isolated.
	oldFont := setFontSize.Peek()
	oldBom := setUtf8Bom.Peek()
	oldEnc := setProjectEncoding.Peek()
	t.Cleanup(func() {
		setFontSize.Set(oldFont)
		setUtf8Bom.Set(oldBom)
		setProjectEncoding.Set(oldEnc)
	})

	setFontSize.Set(17)
	setUtf8Bom.Set(true)
	cur := currentSettings()
	if cur.FontSize != 17 {
		t.Errorf("currentSettings FontSize = %v, want 17", cur.FontSize)
	}
	if !cur.Utf8Bom {
		t.Error("currentSettings Utf8Bom = false, want true")
	}
	// Clamping the live snapshot keeps valid values in range.
	if clamped := clampSettings(cur); clamped.FontSize != 17 || !clamped.Utf8Bom {
		t.Errorf("clamp(currentSettings) changed valid values: %v %v", clamped.FontSize, clamped.Utf8Bom)
	}
}
