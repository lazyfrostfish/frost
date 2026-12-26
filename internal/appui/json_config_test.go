package appui

import (
	"path/filepath"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestApplyThemeOverrides(t *testing.T) {
	base := themePalettes["islands-dark"]
	p := base
	applyThemeOverrides(&p, map[string]string{
		"bg": "#112233", "panel": "#223344", "text": "#eeeeee", "accent": "#ff0000", "folder": "#00ff00",
	})
	if p.frame != s.Hex("#112233") {
		t.Errorf("frame = %v, want #112233", p.frame)
	}
	if p.island != s.Hex("#223344") {
		t.Errorf("island = %v, want #223344", p.island)
	}
	if p.text != s.Hex("#eeeeee") {
		t.Errorf("text = %v, want #eeeeee", p.text)
	}
	if p.accent != s.Hex("#ff0000") {
		t.Errorf("accent = %v, want #ff0000", p.accent)
	}
	if p.folder != s.Hex("#00ff00") {
		t.Errorf("folder = %v, want #00ff00", p.folder)
	}
}

func TestParseThemeFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "theme.json")
	data := []byte(`{
		"name": "Test Theme Unique",
		"base": "islands-light",
		"background": "#101010",
		"panel": "#181818",
		"text": "#f0f0f0",
		"accent": "#3399ff",
		"colors": {"border": "#555555", "folder": "#abcdef"}
	}`)
	parseTheme(path, data)
	id := "custom-" + cfgSlugify("Test Theme Unique")
	cfgMu.RLock()
	p, ok := customThemes[id]
	cfgMu.RUnlock()
	if !ok {
		t.Fatalf("custom theme %q not registered", id)
	}
	if p.label != "Test Theme Unique" {
		t.Errorf("label = %q", p.label)
	}
	if p.frame != s.Hex("#101010") || p.island != s.Hex("#181818") || p.accent != s.Hex("#3399ff") {
		t.Errorf("theme colors not applied: frame=%v island=%v accent=%v", p.frame, p.island, p.accent)
	}
	if p.border != s.Hex("#555555") || p.folder != s.Hex("#abcdef") {
		t.Errorf("colors map not applied: border=%v folder=%v", p.border, p.folder)
	}
	if !p.light {
		t.Errorf("base islands-light should produce a light palette")
	}
	cfgMu.Lock()
	delete(customThemes, id)
	cfgMu.Unlock()
}

func TestParseKeymap(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "keymap.json")
	data := []byte(`{
		"name": "Test Keymap Unique",
		"bindings": [
			{"key": "d", "mods": "ctrl", "command": "duplicateLinesDown"},
			{"key": "K", "mods": "ctrl+shift", "command": "delete-line"}
		],
		"shortcuts": {"Alt+J": "moveLinesDown"}
	}`)
	parseKeymap(path, data)
	id := "custom-" + cfgSlugify("Test Keymap Unique")
	cfgMu.RLock()
	km, ok := customKeymaps[id]
	cfgMu.RUnlock()
	if !ok || km == nil {
		t.Fatalf("custom keymap %q not registered", id)
	}
	if len(km.Bindings) != 3 {
		t.Fatalf("got %d bindings, want 3: %+v", len(km.Bindings), km.Bindings)
	}
	if km.Bindings[0].Key != ui.KeyD || km.Bindings[0].Mods&ui.Ctrl == 0 {
		t.Errorf("first binding = %+v", km.Bindings[0])
	}
	if km.Bindings[1].Key != ui.KeyK || km.Bindings[1].Mods&ui.Shift == 0 {
		t.Errorf("second binding = %+v", km.Bindings[1])
	}
	if km.Bindings[2].Key != ui.KeyJ || km.Bindings[2].Mods&ui.Alt == 0 {
		t.Errorf("shortcut binding = %+v", km.Bindings[2])
	}
	cfgMu.Lock()
	delete(customKeymaps, id)
	cfgMu.Unlock()
}

func TestNormalizeCommandNameAndKeyByName(t *testing.T) {
	cases := map[string]string{
		"duplicateLinesDown":     "duplicateLinesDown",
		"duplicate-lines-down":   "duplicateLinesDown",
		"delete_line":            "deleteLine",
		"select-all-occurrences": "selectAllOccurrences",
	}
	for in, want := range cases {
		if got := normalizeCommandName(in); got != want {
			t.Errorf("normalizeCommandName(%q) = %q, want %q", in, got, want)
		}
	}
	for name, want := range map[string]ui.Key{
		"a": ui.KeyA, "z": ui.KeyZ, "0": ui.Key0, "9": ui.Key9,
		"enter": ui.KeyEnter, "esc": ui.KeyEscape, "space": ui.KeySpace,
		"up": ui.KeyUp, "f12": ui.KeyF12, "/": ui.KeySlash,
	} {
		got, ok := keyByName(name)
		if !ok || got != want {
			t.Errorf("keyByName(%q) = %v, %v; want %v", name, got, ok, want)
		}
	}
	if _, ok := keyByName("not-a-key"); ok {
		t.Errorf("keyByName(not-a-key) should fail")
	}
}

func TestBuildCustomLanguage(t *testing.T) {
	lang := buildCustomLanguage(languageFile{
		Name:         "TinyLang",
		Extensions:   []string{"tiny", ".TL"},
		Filenames:    []string{"Tinyfile"},
		LineComment:  "//",
		BlockComment: []string{"/*", "*/"},
		Keywords:     []string{"let", "fn"},
		Operators:    "+-*/",
		TabSize:      2,
		HardTabs:     true,
	})
	if lang == nil {
		t.Fatal("buildCustomLanguage returned nil")
	}
	if lang.Name != "TinyLang" || lang.LineComment != "//" || lang.BlockComment != [2]string{"/*", "*/"} {
		t.Errorf("language = %+v", lang)
	}
	if len(lang.Extensions) != 2 || lang.Extensions[0] != ".tiny" || lang.Extensions[1] != ".tl" {
		t.Errorf("extensions = %#v", lang.Extensions)
	}
	if lang.Tokenizer == nil {
		t.Errorf("expected a tokenizer for a language with keywords/comments")
	}
	if lang.TabSize != 2 || !lang.HardTabs {
		t.Errorf("tab settings = %d/%v", lang.TabSize, lang.HardTabs)
	}
	if empty := buildCustomLanguage(languageFile{}); empty != nil {
		t.Errorf("empty language definition should return nil, got %+v", empty)
	}
}

func TestParseLanguagesFromFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "languages.json")
	data := []byte(`{
		"languages": [
			{"name": "LangOne", "extensions": ["l1"], "lineComment": "#", "keywords": ["one", "two"]},
			{"name": "LangTwo", "filenames": ["Twofile"], "lineComment": "--"}
		]
	}`)
	parseLanguages(path, data)
	cfgMu.RLock()
	n := len(customLanguages)
	cfgMu.RUnlock()
	if n < 2 {
		t.Fatalf("expected at least 2 custom languages, got %d", n)
	}
}
