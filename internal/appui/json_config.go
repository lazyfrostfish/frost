package appui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// ---- JSON configuration: themes, keymaps and languages ----
//
// User configuration lives in ~/.orbit and project configuration in
// <project>/.orbit:
//   themes/*.json or theme.json       custom palettes
//   keymaps/*.json or keymap.json     custom key binding overlays
//   languages.json / languages/*.json custom language definitions
//
// Files are loaded on startup and again whenever a project is opened.

type themeJSON struct {
	Name        string             `json:"name"`
	Label       string             `json:"label"`
	Base        string             `json:"base"`
	Type        string             `json:"type"`
	Light       *bool              `json:"light"`
	Background  string             `json:"background"`
	Panel       string             `json:"panel"`
	Border      string             `json:"border"`
	Text        string             `json:"text"`
	TextMuted   string             `json:"textMuted"`
	Accent      string             `json:"accent"`
	Colors      map[string]string  `json:"colors"`
	UI          map[string]string  `json:"ui"`
	Syntax      map[string]string  `json:"syntax"`
	TokenColors []vscodeTokenColor `json:"tokenColors"`
}

type vscodeTokenColor struct {
	Name     string `json:"name"`
	Scope    any    `json:"scope"`
	Settings struct {
		Foreground string `json:"foreground"`
		Background string `json:"background"`
		FontStyle  string `json:"fontStyle"`
	} `json:"settings"`
}

type customKeymap struct {
	Name     string
	Label    string
	Bindings []editor.Binding
}

type keymapFile struct {
	Name      string            `json:"name"`
	Bindings  []keymapBinding   `json:"bindings"`
	Shortcuts map[string]string `json:"shortcuts"`
}

type keymapBinding struct {
	Key     string `json:"key"`
	Mods    string `json:"mods"`
	Command string `json:"command"`
}

type languageFile struct {
	Name         string   `json:"name"`
	Extensions   []string `json:"extensions"`
	Filenames    []string `json:"filenames"`
	LineComment  string   `json:"lineComment"`
	BlockComment []string `json:"blockComment"`
	Keywords     []string `json:"keywords"`
	Operators    string   `json:"operators"`
	TabSize      int      `json:"tabSize"`
	HardTabs     bool     `json:"hardTabs"`
}

type languageFileList struct {
	Languages []languageFile `json:"languages"`
}

var (
	cfgMu            sync.RWMutex
	customThemes     = map[string]palette{}
	customThemeOrder []string
	customKeymaps    = map[string]*customKeymap{}
	customKeyOrder   []string
	customLanguages  []*editor.Language
)

func init() {
	home, _ := os.UserHomeDir()
	if home != "" {
		loadConfigDir(filepath.Join(home, ".orbit"))
	}
	injectCustomThemes()
	pluginsInit()
}

// loadProjectConfig reloads project-local JSON configuration and registers any
// new themes. Called on the UI goroutine after opening a project.
func loadProjectConfig(root string) {
	if root == "" {
		return
	}
	loadConfigDir(filepath.Join(root, ".orbit"))
	injectCustomThemes()
	loadProjectPlugins(root)
}

func loadConfigDir(dir string) {
	loadThemesDir(filepath.Join(dir, "themes"))
	loadThemeFile(filepath.Join(dir, "theme.json"))
	loadKeymapsDir(filepath.Join(dir, "keymaps"))
	loadKeymapFile(filepath.Join(dir, "keymap.json"))
	loadLanguagesFile(filepath.Join(dir, "languages.json"))
	loadLanguagesDir(filepath.Join(dir, "languages"))
}

func readJSONFiles(dir string, fn func(path string, data []byte)) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".json") {
			continue
		}
		p := filepath.Join(dir, e.Name())
		if data, err := os.ReadFile(p); err == nil {
			fn(p, data)
		}
	}
}

func loadThemesDir(dir string) {
	readJSONFiles(dir, func(path string, data []byte) { parseTheme(path, data) })
}

func loadThemeFile(path string) {
	if data, err := os.ReadFile(path); err == nil {
		parseTheme(path, data)
	}
}

func parseTheme(path string, data []byte) {
	_, _, _ = registerTheme(path, data)
}

func registerTheme(path string, data []byte) (string, palette, error) {
	var tf themeJSON
	if err := json.Unmarshal(data, &tf); err != nil {
		return "", palette{}, err
	}
	colors := map[string]string{}
	for k, v := range tf.Colors {
		colors[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
	}
	for k, v := range tf.UI {
		colors[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
	}
	for k, v := range vscodeColorAliases(colors) {
		if colors[k] == "" && v != "" {
			colors[k] = v
		}
	}
	for k, v := range map[string]string{
		"background": tf.Background, "bg": tf.Background, "frame": tf.Background,
		"panel": tf.Panel, "island": tf.Panel, "sidebar": tf.Panel,
		"border": tf.Border, "text": tf.Text, "textmuted": tf.TextMuted,
		"accent": tf.Accent,
	} {
		if v != "" && colors[k] == "" {
			colors[k] = v
		}
	}
	name := strings.TrimSpace(tf.Name)
	if name == "" {
		name = strings.TrimSpace(tf.Label)
	}
	if name == "" {
		name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	baseName := tf.Base
	if baseName == "" {
		switch strings.ToLower(tf.Type) {
		case "light", "hclight":
			baseName = "islands-light"
		default:
			baseName = "islands-dark"
		}
	}
	base, ok := themePalettes[baseName]
	if !ok {
		base, ok = themePalettes["islands-dark"]
		if !ok {
			return "", palette{}, os.ErrInvalid
		}
	}
	p := base
	light := tf.Light
	if light == nil {
		switch strings.ToLower(tf.Type) {
		case "light", "hclight":
			v := true
			light = &v
		case "dark", "hcblack":
			v := false
			light = &v
		}
	}
	if light != nil {
		if *light && !p.light {
			if lp, ok := themePalettes["islands-light"]; ok {
				p = lp
			}
		} else if !*light && p.light {
			if dp, ok := themePalettes["islands-dark"]; ok {
				p = dp
			}
		}
	}
	applyThemeOverrides(&p, colors)
	sy := map[string]string{}
	for k, v := range tf.Syntax {
		sy[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
	}
	for k, v := range vscodeTokenColorMap(tf.TokenColors) {
		if sy[k] == "" && v != "" {
			sy[k] = v
		}
	}
	applySyntaxOverrides(&p, sy)
	p.label = name
	id := "custom-" + cfgSlugify(name)
	cfgMu.Lock()
	_, existed := customThemes[id]
	customThemes[id] = p
	if !existed {
		customThemeOrder = append(customThemeOrder, id)
	}
	cfgMu.Unlock()
	return id, p, nil
}

func vscodeColorAliases(colors map[string]string) map[string]string {
	pick := func(keys ...string) string {
		for _, k := range keys {
			if v := strings.TrimSpace(colors[strings.ToLower(k)]); v != "" {
				return v
			}
		}
		return ""
	}
	return map[string]string{
		"frame":       pick("activityBar.background", "titleBar.background", "panel.background", "sideBar.background"),
		"island":      pick("editor.background", "sideBar.background", "panel.background"),
		"elev":        pick("editorHoverWidget.background", "menu.background", "list.hoverBackground", "sideBarSectionHeader.background"),
		"popup":       pick("editorWidget.background", "menu.background", "notifications.background"),
		"input":       pick("input.background", "editorWidget.background"),
		"hover":       pick("list.hoverBackground", "toolbar.hoverBackground"),
		"selected":    pick("list.activeSelectionBackground", "selection.background"),
		"border":      pick("panel.border", "widget.border", "editorIndentGuide.background"),
		"text":        pick("foreground", "editor.foreground"),
		"textmuted":   pick("descriptionForeground", "tab.inactiveForeground", "editorLineNumber.foreground"),
		"accent":      pick("button.background", "focusBorder", "editorCursor.foreground", "textLink.foreground"),
		"link":        pick("textLink.foreground", "editor.linkedEditingBackground"),
		"danger":      pick("errorForeground", "editorError.foreground", "gitDecoration.deletedResourceForeground"),
		"warning":     pick("editorWarning.foreground", "gitDecoration.modifiedResourceForeground"),
		"success":     pick("gitDecoration.addedResourceForeground", "editorGutter.addedBackground"),
		"currentline": pick("editor.lineHighlightBackground", "editor.selectionBackground"),
		"linenum":     pick("editorLineNumber.foreground"),
		"tabsel":      pick("tab.activeBackground", "editorGroupHeader.tabsBackground"),
	}
}

func vscodeTokenColorMap(items []vscodeTokenColor) map[string]string {
	out := map[string]string{}
	for _, tc := range items {
		fg := strings.TrimSpace(tc.Settings.Foreground)
		if fg == "" {
			continue
		}
		scopes := vscodeScopeList(tc.Scope)
		for _, scope := range scopes {
			scope = strings.ToLower(strings.TrimSpace(scope))
			key := ""
			switch {
			case strings.Contains(scope, "comment"):
				key = "comment"
			case strings.Contains(scope, "string.regexp"):
				key = "regexp"
			case strings.Contains(scope, "constant.character.escape"):
				key = "escape"
			case strings.Contains(scope, "string"):
				key = "string"
			case strings.Contains(scope, "constant.numeric") || scope == "constant.language.null" || scope == "constant.language.boolean" || scope == "constant.language":
				key = "number"
			case strings.Contains(scope, "keyword.operator"):
				key = "operator"
			case strings.Contains(scope, "keyword") || strings.Contains(scope, "storage"):
				key = "keyword"
			case strings.Contains(scope, "entity.name.function") || strings.Contains(scope, "support.function"):
				key = "function"
			case strings.Contains(scope, "entity.name.type") || strings.Contains(scope, "support.type") || strings.Contains(scope, "class") || strings.Contains(scope, "struct"):
				key = "type"
			case strings.Contains(scope, "entity.other.attribute-name"):
				key = "attribute"
			case strings.Contains(scope, "entity.name.tag"):
				key = "tag"
			case strings.Contains(scope, "variable.other.property") || strings.Contains(scope, "variable.object.property"):
				key = "property"
			case strings.Contains(scope, "variable"):
				key = "variable"
			case strings.Contains(scope, "constant"):
				key = "constant"
			case strings.Contains(scope, "invalid"):
				key = "invalid"
			case strings.Contains(scope, "heading"):
				key = "heading"
			case strings.Contains(scope, "link"):
				key = "link"
			case strings.Contains(scope, "meta"):
				key = "meta"
			case strings.Contains(scope, "punctuation"):
				key = "punctuation"
			}
			if key != "" && out[key] == "" {
				out[key] = fg
			}
		}
	}
	return out
}

func vscodeScopeList(v any) []string {
	switch x := v.(type) {
	case string:
		return strings.Split(x, ",")
	case []string:
		return x
	case []any:
		out := make([]string, 0, len(x))
		for _, item := range x {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}

func cfgSlugify(s string) string {
	var b strings.Builder
	lastDash := true
	for _, r := range strings.ToLower(s) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r > 127 {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		out = "custom"
	}
	return out
}

func applySyntaxOverrides(p *palette, sy map[string]string) {
	if len(sy) == 0 {
		return
	}
	tok := p.token
	if tok == (tokenSet{}) {
		if p.light {
			tok = lightTokens()
		} else {
			tok = darkTokens()
		}
	}
	set := func(dst *style.Color, keys ...string) {
		for _, k := range keys {
			if v := strings.TrimSpace(sy[strings.ToLower(k)]); v != "" {
				*dst = style.Hex(v)
				return
			}
		}
	}
	set(&tok.keyword, "keyword", "storage", "control")
	set(&tok.typ, "type", "class", "struct", "support.type")
	set(&tok.function, "function", "method", "support.function")
	set(&tok.variable, "variable", "identifier")
	set(&tok.property, "property", "variable.other.property")
	set(&tok.constant, "constant")
	set(&tok.number, "number", "constant.numeric")
	set(&tok.str, "string", "str")
	set(&tok.escape, "escape", "constant.character.escape")
	set(&tok.regexp, "regexp", "string.regexp")
	set(&tok.comment, "comment")
	set(&tok.operator, "operator", "keyword.operator")
	set(&tok.punct, "punctuation", "punct")
	set(&tok.tag, "tag", "entity.name.tag")
	set(&tok.attribute, "attribute", "entity.other.attribute-name")
	set(&tok.meta, "meta")
	set(&tok.heading, "heading", "markup.heading")
	set(&tok.link, "link", "markup.underline.link")
	set(&tok.invalid, "invalid")
	p.token = tok
	if v := strings.TrimSpace(sy["link"]); v != "" {
		p.link = style.Hex(v)
	}
	if v := strings.TrimSpace(sy["invalid"]); v != "" {
		p.danger = style.Hex(v)
	}
}

func applyThemeOverrides(p *palette, colors map[string]string) {
	get := func(keys ...string) (style.Color, bool) {
		for _, k := range keys {
			if v, ok := colors[k]; ok && v != "" {
				return style.Hex(v), true
			}
		}
		return style.Color{}, false
	}
	set := func(dst *style.Color, keys ...string) {
		if c, ok := get(keys...); ok {
			*dst = c
		}
	}
	set(&p.frame, "frame", "bg", "background")
	set(&p.island, "island", "panel", "sidebar")
	set(&p.elev, "elev", "elevated", "panelalt")
	set(&p.popup, "popup", "menu")
	set(&p.input, "input")
	set(&p.hover, "hover")
	set(&p.hoverStrong, "hoverstrong")
	set(&p.selected, "selected")
	set(&p.selectedInact, "selectedinact")
	set(&p.border, "border", "line")
	set(&p.borderStrong, "borderstrong")
	set(&p.borderSubtle, "bordersubtle")
	set(&p.text, "text", "foreground", "fg")
	set(&p.textStrong, "textstrong")
	if c, ok := get("text", "foreground", "fg"); ok && colors["textstrong"] == "" {
		p.textStrong = c
	}
	set(&p.textSecond, "textsecond")
	set(&p.textMuted, "textmuted", "muted")
	set(&p.textSubtle, "textsubtle")
	set(&p.textFaint, "textfaint")
	set(&p.icon, "icon")
	set(&p.link, "link")
	set(&p.accent, "accent")
	if c, ok := get("accent"); ok {
		if colors["accenthover"] == "" {
			p.accentHover = c
		}
		if colors["accentpress"] == "" {
			p.accentPress = c
		}
	}
	set(&p.accentHover, "accenthover")
	set(&p.accentPress, "accentpress")
	set(&p.success, "success", "green")
	set(&p.warning, "warning", "yellow")
	set(&p.danger, "danger", "error", "red")
	set(&p.tabSel, "tabsel")
	set(&p.currentLine, "currentline")
	set(&p.lineNum, "linenum")
	set(&p.scrollThumb, "scrollthumb")
	set(&p.folder, "folder")
}

func injectCustomThemes() {
	cfgMu.Lock()
	defer cfgMu.Unlock()
	for _, id := range customThemeOrder {
		p, ok := customThemes[id]
		if !ok {
			continue
		}
		if _, exists := themePalettes[id]; !exists {
			themeOrder = append(themeOrder, id)
		}
		themePalettes[id] = p
	}
}

// ---- keymaps ----

func loadKeymapsDir(dir string) {
	readJSONFiles(dir, func(path string, data []byte) { parseKeymap(path, data) })
}

func loadKeymapFile(path string) {
	if data, err := os.ReadFile(path); err == nil {
		parseKeymap(path, data)
	}
}

func parseKeymap(path string, data []byte) {
	var kf keymapFile
	if err := json.Unmarshal(data, &kf); err != nil {
		return
	}
	label := strings.TrimSpace(kf.Name)
	if label == "" {
		label = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	var bindings []editor.Binding
	for _, b := range kf.Bindings {
		cmd, ok := editor.CommandNamed(normalizeCommandName(b.Command))
		if !ok {
			continue
		}
		mods, key, ok := parseChord(b.Key, b.Mods)
		if !ok {
			continue
		}
		bindings = append(bindings, editor.Binding{Mods: mods, Key: key, Command: cmd})
	}
	for chord, cname := range kf.Shortcuts {
		cmd, ok := editor.CommandNamed(normalizeCommandName(cname))
		if !ok {
			continue
		}
		mods, key, ok := parseChord(chord, "")
		if !ok {
			continue
		}
		bindings = append(bindings, editor.Binding{Mods: mods, Key: key, Command: cmd})
	}
	id := "custom-" + cfgSlugify(label)
	cfgMu.Lock()
	_, existed := customKeymaps[id]
	customKeymaps[id] = &customKeymap{Name: id, Label: label, Bindings: bindings}
	if !existed {
		customKeyOrder = append(customKeyOrder, id)
	}
	cfgMu.Unlock()
}

func normalizeCommandName(s string) string {
	s = strings.TrimSpace(s)
	if s == "" || strings.ContainsAny(s, "-_ ") {
		parts := strings.FieldsFunc(s, func(r rune) bool { return r == '-' || r == '_' || r == ' ' })
		var b strings.Builder
		for i, p := range parts {
			if i == 0 {
				b.WriteString(strings.ToLower(p))
			} else {
				b.WriteString(strings.ToUpper(p[:1]) + strings.ToLower(p[1:]))
			}
		}
		return b.String()
	}
	// accept "DuplicateLinesDown" / "duplicateLinesDown"
	if s[0] >= 'A' && s[0] <= 'Z' {
		return strings.ToLower(s[:1]) + s[1:]
	}
	return s
}

func parseChord(chord, mods string) (ui.Modifiers, ui.Key, bool) {
	tokens := strings.FieldsFunc(strings.ToLower(strings.TrimSpace(chord)), func(r rune) bool {
		return r == '+' || r == '-' || r == ' ' || r == ','
	})
	// commas appear in "Ctrl+K,Ctrl+C" sequences; use the final chord only.
	if len(tokens) == 0 {
		tokens = strings.FieldsFunc(strings.ToLower(strings.TrimSpace(mods)), func(r rune) bool {
			return r == '+' || r == '-' || r == ' ' || r == ','
		})
		if len(tokens) > 0 {
			return 0, 0, false
		}
	}
	var m ui.Modifiers
	var key ui.Key
	keyName := ""
	for _, tok := range tokens {
		switch tok {
		case "ctrl", "control":
			m |= ui.Ctrl
		case "shift":
			m |= ui.Shift
		case "alt", "option":
			m |= ui.Alt
		case "cmd", "command", "meta", "super", "win":
			m |= ui.Cmd
		default:
			keyName = tok
		}
	}
	if mods != "" {
		for _, tok := range strings.FieldsFunc(strings.ToLower(mods), func(r rune) bool { return r == '+' || r == '-' || r == ' ' }) {
			switch tok {
			case "ctrl", "control":
				m |= ui.Ctrl
			case "shift":
				m |= ui.Shift
			case "alt", "option":
				m |= ui.Alt
			case "cmd", "command", "meta", "super", "win":
				m |= ui.Cmd
			}
		}
	}
	if keyName == "" {
		return 0, 0, false
	}
	key, ok := keyByName(keyName)
	return m, key, ok
}

func keyByName(name string) (ui.Key, bool) {
	if len(name) == 1 && name[0] >= 'a' && name[0] <= 'z' {
		switch name[0] {
		case 'a':
			return ui.KeyA, true
		case 'b':
			return ui.KeyB, true
		case 'c':
			return ui.KeyC, true
		case 'd':
			return ui.KeyD, true
		case 'e':
			return ui.KeyE, true
		case 'f':
			return ui.KeyF, true
		case 'g':
			return ui.KeyG, true
		case 'h':
			return ui.KeyH, true
		case 'i':
			return ui.KeyI, true
		case 'j':
			return ui.KeyJ, true
		case 'k':
			return ui.KeyK, true
		case 'l':
			return ui.KeyL, true
		case 'm':
			return ui.KeyM, true
		case 'n':
			return ui.KeyN, true
		case 'o':
			return ui.KeyO, true
		case 'p':
			return ui.KeyP, true
		case 'q':
			return ui.KeyQ, true
		case 'r':
			return ui.KeyR, true
		case 's':
			return ui.KeyS, true
		case 't':
			return ui.KeyT, true
		case 'u':
			return ui.KeyU, true
		case 'v':
			return ui.KeyV, true
		case 'w':
			return ui.KeyW, true
		case 'x':
			return ui.KeyX, true
		case 'y':
			return ui.KeyY, true
		case 'z':
			return ui.KeyZ, true
		}
	}
	digits := []ui.Key{ui.Key0, ui.Key1, ui.Key2, ui.Key3, ui.Key4, ui.Key5, ui.Key6, ui.Key7, ui.Key8, ui.Key9}
	if len(name) == 1 && name[0] >= '0' && name[0] <= '9' {
		return digits[name[0]-'0'], true
	}
	switch name {
	case "enter", "return":
		return ui.KeyEnter, true
	case "space":
		return ui.KeySpace, true
	case "tab":
		return ui.KeyTab, true
	case "backspace":
		return ui.KeyBackspace, true
	case "delete", "del":
		return ui.KeyDelete, true
	case "escape", "esc":
		return ui.KeyEscape, true
	case "up":
		return ui.KeyUp, true
	case "down":
		return ui.KeyDown, true
	case "left":
		return ui.KeyLeft, true
	case "right":
		return ui.KeyRight, true
	case "home":
		return ui.KeyHome, true
	case "end":
		return ui.KeyEnd, true
	case "pageup":
		return ui.KeyPageUp, true
	case "pagedown":
		return ui.KeyPageDown, true
	case "slash", "/":
		return ui.KeySlash, true
	case "backslash", "\\":
		return ui.KeyBackslash, true
	case "comma", ",":
		return ui.KeyComma, true
	case "period", "dot", ".":
		return ui.KeyPeriod, true
	case "backtick", "`":
		return ui.KeyBackquote, true
	case "minus", "-":
		return ui.KeyMinus, true
	case "equal", "=":
		return ui.KeyEqual, true
	case "f1":
		return ui.KeyF1, true
	case "f2":
		return ui.KeyF2, true
	case "f3":
		return ui.KeyF3, true
	case "f4":
		return ui.KeyF4, true
	case "f5":
		return ui.KeyF5, true
	case "f6":
		return ui.KeyF6, true
	case "f7":
		return ui.KeyF7, true
	case "f8":
		return ui.KeyF8, true
	case "f9":
		return ui.KeyF9, true
	case "f10":
		return ui.KeyF10, true
	case "f11":
		return ui.KeyF11, true
	case "f12":
		return ui.KeyF12, true
	}
	return 0, false
}

func lookupCustomKeymap(name string) (*customKeymap, bool) {
	cfgMu.RLock()
	defer cfgMu.RUnlock()
	km, ok := customKeymaps[name]
	return km, ok
}

// customKeymapMenuItems returns custom presets in stable registration order.
func customKeymapMenuItems() []*customKeymap {
	cfgMu.RLock()
	defer cfgMu.RUnlock()
	out := make([]*customKeymap, 0, len(customKeyOrder))
	for _, id := range customKeyOrder {
		if km, ok := customKeymaps[id]; ok {
			out = append(out, km)
		}
	}
	return out
}

// ---- languages ----

func loadLanguagesDir(dir string) {
	readJSONFiles(dir, func(path string, data []byte) { parseLanguages(path, data) })
}

func loadLanguagesFile(path string) {
	if data, err := os.ReadFile(path); err == nil {
		parseLanguages(path, data)
	}
}

func parseLanguages(path string, data []byte) {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return
	}
	var list []languageFile
	if strings.HasPrefix(trimmed, "[") {
		if err := json.Unmarshal(data, &list); err != nil {
			return
		}
	} else {
		var wrapper languageFileList
		if err := json.Unmarshal(data, &wrapper); err == nil && len(wrapper.Languages) > 0 {
			list = wrapper.Languages
		} else {
			var single languageFile
			if err := json.Unmarshal(data, &single); err != nil {
				return
			}
			list = []languageFile{single}
		}
	}
	for _, lf := range list {
		if lang := buildCustomLanguage(lf); lang != nil {
			cfgMu.Lock()
			customLanguages = append(customLanguages, lang)
			cfgMu.Unlock()
		}
	}
}

func buildCustomLanguage(lf languageFile) *editor.Language {
	name := strings.TrimSpace(lf.Name)
	if name == "" && len(lf.Extensions) == 0 && len(lf.Filenames) == 0 {
		return nil
	}
	lang := &editor.Language{
		Name:        name,
		Extensions:  normExtensions(lf.Extensions),
		Filenames:   lf.Filenames,
		LineComment: lf.LineComment,
		TabSize:     lf.TabSize,
		HardTabs:    lf.HardTabs,
	}
	if len(lf.BlockComment) >= 2 {
		lang.BlockComment = [2]string{lf.BlockComment[0], lf.BlockComment[1]}
	}
	rules := editor.LexerRules{
		LineComments: []string{lf.LineComment},
		Strings: []editor.StringRule{
			{Open: "\"", Close: "\"", Escape: '\\'},
			{Open: "'", Close: "'", Escape: '\\'},
		},
		Operators: lf.Operators,
	}
	if len(lf.BlockComment) >= 2 {
		rules.BlockComments = [][2]string{{lf.BlockComment[0], lf.BlockComment[1]}}
	}
	if len(lf.Keywords) > 0 {
		rules.Words = map[string]editor.TokenKind{}
		for _, kw := range lf.Keywords {
			rules.Words[strings.TrimSpace(kw)] = editor.TokenKeyword
		}
	}
	if lf.LineComment != "" || len(lf.Keywords) > 0 || len(lf.BlockComment) >= 2 {
		if tk, err := editor.NewLexer(rules); err == nil {
			lang.Tokenizer = tk
		}
	}
	if lang.Name == "" {
		ext := ""
		if len(lang.Extensions) > 0 {
			ext = lang.Extensions[0]
		}
		lang.Name = strings.TrimPrefix(ext, ".")
	}
	return lang
}

func normExtensions(exts []string) []string {
	out := make([]string, 0, len(exts))
	for _, e := range exts {
		e = strings.ToLower(strings.TrimSpace(e))
		if e == "" {
			continue
		}
		if !strings.HasPrefix(e, ".") {
			e = "." + e
		}
		out = append(out, e)
	}
	sort.Strings(out)
	return out
}

// customLanguageFor returns a JSON-configured language for path, or nil.
func customLanguageFor(path string) *editor.Language {
	if len(customLanguages) == 0 {
		return nil
	}
	base := filepath.Base(path)
	ext := strings.ToLower(filepath.Ext(base))
	cfgMu.RLock()
	defer cfgMu.RUnlock()
	// project languages are appended after user languages; first match wins
	for _, lang := range customLanguages {
		for _, f := range lang.Filenames {
			if f == base {
				return lang
			}
		}
		for _, e := range lang.Extensions {
			if e == ext {
				return lang
			}
		}
	}
	return nil
}
