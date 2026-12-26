package appui

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Theme editor and import. The editor keeps its draft colors in package
// signals so a dialog can live-preview changes without rewriting settings
// until the user saves. Imported themes are written under the user themes
// directory and registered through the normal JSON theme loader.

var (
	themeEditorOpen    = ui.NewSignal(false)
	themeEditorName    = ui.NewSignal("My Orbit Theme")
	themeEditorBase    = ui.NewSignal("islands-dark")
	themeEditorLight   = ui.NewSignal(false)
	themeEditorSignals = map[string]*ui.Signal[string]{}
)

var themeEditorUIKeys = []struct{ key, label string }{
	{"frame", "窗口底色"},
	{"island", "面板底色"},
	{"elevated", "浮层底色"},
	{"popup", "弹窗底色"},
	{"input", "输入底色"},
	{"hover", "悬停色"},
	{"selected", "选中色"},
	{"border", "边框色"},
	{"text", "主文字"},
	{"textmuted", "次要文字"},
	{"accent", "强调色"},
	{"success", "成功色"},
	{"warning", "警告色"},
	{"danger", "危险色"},
}

var themeEditorSyntaxKeys = []struct{ key, label string }{
	{"keyword", "关键字"},
	{"type", "类型"},
	{"function", "函数"},
	{"variable", "变量"},
	{"property", "属性"},
	{"constant", "常量"},
	{"number", "数字"},
	{"string", "字符串"},
	{"comment", "注释"},
	{"operator", "运算符"},
	{"tag", "标签"},
	{"attribute", "特性"},
	{"meta", "元信息"},
	{"invalid", "无效"},
}

func themeEditorSignal(key string) *ui.Signal[string] {
	if sig, ok := themeEditorSignals[key]; ok {
		return sig
	}
	sig := ui.NewSignal("")
	themeEditorSignals[key] = sig
	return sig
}

func themeEditorPalette(p palette, key string) string {
	lower := strings.ToLower(key)
	switch lower {
	case "frame":
		return colorHex(p.frame)
	case "island", "panel", "sidebar":
		return colorHex(p.island)
	case "elevated", "elev", "panelalt":
		return colorHex(p.elev)
	case "popup", "menu":
		return colorHex(p.popup)
	case "input":
		return colorHex(p.input)
	case "hover":
		return colorHex(p.hover)
	case "selected":
		return colorHex(p.selected)
	case "border", "line":
		return colorHex(p.border)
	case "text", "foreground", "fg":
		return colorHex(p.text)
	case "textmuted", "muted":
		return colorHex(p.textMuted)
	case "accent":
		return colorHex(p.accent)
	case "success", "green":
		return colorHex(p.success)
	case "warning", "yellow":
		return colorHex(p.warning)
	case "danger", "error", "red":
		return colorHex(p.danger)
	}
	tok := p.token
	if tok == (tokenSet{}) {
		if p.light {
			tok = lightTokens()
		} else {
			tok = darkTokens()
		}
	}
	switch lower {
	case "keyword", "storage":
		return colorHex(tok.keyword)
	case "type", "class":
		return colorHex(tok.typ)
	case "function", "method":
		return colorHex(tok.function)
	case "variable":
		return colorHex(tok.variable)
	case "property":
		return colorHex(tok.property)
	case "constant":
		return colorHex(tok.constant)
	case "number":
		return colorHex(tok.number)
	case "string", "str":
		return colorHex(tok.str)
	case "comment":
		return colorHex(tok.comment)
	case "operator":
		return colorHex(tok.operator)
	case "tag":
		return colorHex(tok.tag)
	case "attribute":
		return colorHex(tok.attribute)
	case "meta":
		return colorHex(tok.meta)
	case "invalid":
		return colorHex(tok.invalid)
	}
	return "#000000"
}

func (a *App) openThemeEditor() {
	p, ok := themePalettes[appliedThemeName]
	if !ok {
		p = themePalettes["orbit-dark"]
		appliedThemeName = "orbit-dark"
	}
	themeEditorName.Set(p.label)
	themeEditorBase.Set(appliedThemeName)
	themeEditorLight.Set(p.light)
	for _, k := range themeEditorUIKeys {
		themeEditorSignal(k.key).Set(themeEditorPalette(p, k.key))
	}
	for _, k := range themeEditorSyntaxKeys {
		themeEditorSignal(k.key).Set(themeEditorPalette(p, k.key))
	}
	themeEditorOpen.Set(true)
}

func (a *App) importThemeFile() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Title:   "导入主题",
		Filters: []mygo.FileFilter{{Name: "主题 JSON", Extensions: []string{"json"}}},
	})
	if err != nil {
		a.errorToast(err)
		return
	}
	if len(paths) == 0 {
		return
	}
	path := paths[0]
	data, err := os.ReadFile(path)
	if err != nil {
		a.errorToast(err)
		return
	}
	id, p, err := registerTheme(path, data)
	if err != nil || id == "" {
		a.toast("无法解析主题文件")
		return
	}
	if err := a.persistImportedTheme(id, p, data); err != nil {
		a.notifyToast("主题已导入，但写入用户目录失败: " + err.Error())
	}
	injectCustomThemes()
	a.setThemeSaved(id)
	themeEditorName.Set(p.label)
	themeEditorBase.Set(id)
	themeEditorLight.Set(p.light)
	for _, k := range themeEditorUIKeys {
		themeEditorSignal(k.key).Set(themeEditorPalette(p, k.key))
	}
	for _, k := range themeEditorSyntaxKeys {
		themeEditorSignal(k.key).Set(themeEditorPalette(p, k.key))
	}
	a.notifyToast("已导入主题：" + p.label)
}

func (a *App) persistImportedTheme(id string, p palette, raw []byte) error {
	dir := a.themeDir()
	if dir == "" {
		return os.ErrInvalid
	}
	var pretty any
	if err := json.Unmarshal(raw, &pretty); err != nil {
		pretty = themeEditorDoc(id, p)
	}
	data, err := json.MarshalIndent(pretty, "", "  ")
	if err != nil {
		return err
	}
	name := strings.TrimPrefix(id, "custom-")
	if name == "" {
		name = "theme"
	}
	return os.WriteFile(filepath.Join(dir, name+".json"), data, 0o644)
}

func (a *App) themeDir() string {
	settingsPath := a.svc.SettingsPath()
	if settingsPath == "" {
		home, _ := os.UserHomeDir()
		if home == "" {
			return ""
		}
		return filepath.Join(home, ".orbit", "themes")
	}
	return filepath.Join(filepath.Dir(settingsPath), "themes")
}

func (a *App) saveThemeEditor() {
	name := strings.TrimSpace(themeEditorName.Peek())
	if name == "" {
		a.toast("请输入主题名称")
		return
	}
	p, ok := themePalettes[themeEditorBase.Peek()]
	if !ok {
		p = themePalettes["islands-dark"]
	}
	light := themeEditorLight.Peek()
	if light && !p.light {
		if lp, ok := themePalettes["islands-light"]; ok {
			p = lp
		}
	} else if !light && p.light {
		if dp, ok := themePalettes["islands-dark"]; ok {
			p = dp
		}
	}
	uiColors := map[string]string{}
	for _, k := range themeEditorUIKeys {
		v := normalizeThemeHex(themeEditorSignal(k.key).Peek())
		if v != "" {
			uiColors[k.key] = v
		}
	}
	syntax := map[string]string{}
	for _, k := range themeEditorSyntaxKeys {
		v := normalizeThemeHex(themeEditorSignal(k.key).Peek())
		if v != "" {
			syntax[k.key] = v
		}
	}
	applyThemeOverrides(&p, uiColors)
	applySyntaxOverrides(&p, syntax)
	p.label = name
	id := "custom-" + cfgSlugify(name)
	cfgMu.Lock()
	_, existed := customThemes[id]
	customThemes[id] = p
	if !existed {
		customThemeOrder = append(customThemeOrder, id)
	}
	cfgMu.Unlock()
	injectCustomThemes()
	if err := os.WriteFile(filepath.Join(a.themeDir(), cfgSlugify(name)+".json"), mustJSON(themeEditorDoc(id, p)), 0o644); err != nil {
		a.notifyToast("主题已应用，但保存失败: " + err.Error())
	}
	a.setThemeSaved(id)
	a.notifyToast("已保存主题：" + name)
}

func themeEditorDoc(id string, p palette) map[string]any {
	uiColors := map[string]string{}
	for _, k := range themeEditorUIKeys {
		uiColors[k.key] = themeEditorPalette(p, k.key)
	}
	syntax := map[string]string{}
	for _, k := range themeEditorSyntaxKeys {
		syntax[k.key] = themeEditorPalette(p, k.key)
	}
	return map[string]any{
		"name":   p.label,
		"label":  p.label,
		"base":   id,
		"light":  p.light,
		"ui":     uiColors,
		"syntax": syntax,
		"note":   "Orbit 主题编辑器保存的配色文件。",
	}
}

func mustJSON(v any) []byte {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return []byte("{}")
	}
	return data
}

func normalizeThemeHex(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return ""
	}
	if !strings.HasPrefix(v, "#") {
		v = "#" + v
	}
	v = strings.ToLower(v)
	if len(v) == 4 {
		v = "#" + string(v[1]) + string(v[1]) + string(v[2]) + string(v[2]) + string(v[3]) + string(v[3])
	}
	if len(v) != 7 && len(v) != 9 {
		return ""
	}
	for _, r := range v[1:] {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f') {
			return ""
		}
	}
	return v
}

func (a *App) themeEditorDialog() {
	ui.DialogBase(themeEditorOpen, func(backdrop, panel ui.Element) {
		dialogPanel(backdrop, panel, 780)
		dialogHeader("droplet", "主题编辑器", "导入或调整界面与语法配色，保存后可在主题菜单选择", false)
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
				dialogFieldLabel("主题名称")
				ui.TextInputBase(themeEditorName).Placeholder("例如 Orbit Slate").
					Style(s.Height(32), s.MinHeight(0), s.PaddingX(10), s.Radius(8), s.Background(cInput),
						s.BorderWidth(1), s.BorderColor(cBorder), s.FontSize(12), s.TextColor(cText),
						s.Focused(s.BorderColor(cAccent)))
			})
			ui.Column().Style(s.Width(180), s.Gap(4)).Children(func() {
				dialogFieldLabel("基础主题")
				ui.SelectNamed(themeEditorBase, themeOrder, func(v string) string {
					if p, ok := themePalettes[v]; ok {
						return p.label
					}
					return v
				}).Style(s.Height(32), s.Width(s.Fill))
			})
			ui.Column().Style(s.Width(100), s.Gap(4)).Children(func() {
				dialogFieldLabel("外观")
				ui.ToggleBase(themeEditorLight).Style(s.Height(32))
			})
		})
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
				a.themeEditorPreview()
				themeEditorGroup("界面颜色", themeEditorUIKeys)
				themeEditorGroup("语法颜色", themeEditorSyntaxKeys)
			})
		})
		dialogFoot(func() {
			buttonSecondary("", "取消", func() { themeEditorOpen.Set(false) })
			buttonPrimary("保存并应用", a.saveThemeEditor)
		})
	})
}

func themeEditorGroup(title string, keys []struct{ key, label string }) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Text(title).Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(cTextMuted))
		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			half := (len(keys) + 1) / 2
			for _, k := range keys[:half] {
				themeColorField(k.key, k.label)
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			half := (len(keys) + 1) / 2
			for _, k := range keys[half:] {
				themeColorField(k.key, k.label)
			}
		})
	})
}

func themeColorField(key, label string) ui.Element {
	sig := themeEditorSignal(key)
	return ui.Row().
		Style(s.Grow(1), s.Height(32), s.PaddingX(8), s.Radius(8), s.Gap(7), s.Align(s.Center),
			s.Background(cInput), s.BorderWidth(1), s.BorderColor(cBorderSubtle)).
		Children(func() {
			ui.Box().Style(s.Width(16), s.Height(16), s.Radius(5), s.BorderWidth(1), s.BorderColor(cBorderStrong),
				s.Dynamic(func() s.Attr {
					if v := normalizeThemeHex(sig.Get()); v != "" {
						return s.Background(s.Hex(v))
					}
					return s.Background(cHover)
				}))
			ui.Text(label).Style(s.Width(58), s.FontSize(11), s.TextColor(cTextSecond), s.NoWrap(true))
			ui.TextInputBase(sig).Placeholder("#RRGGBB").
				Style(s.Grow(1), s.Height(24), s.MinHeight(0), s.PaddingX(6), s.Radius(5),
					s.Background(s.Transparent), s.BorderWidth(1), s.BorderColor(s.Transparent),
					s.Font("JetBrains Mono"), s.FontSize(11), s.TextColor(cText),
					s.Focused(s.BorderColor(cAccent)))
		})
}

func (a *App) themeEditorPreview() {
	frame := themeColorSignal("frame", cFrame)
	island := themeColorSignal("island", cIsland)
	elev := themeColorSignal("elevated", cElev)
	accent := themeColorSignal("accent", cAccent)
	text := themeColorSignal("text", cText)
	muted := themeColorSignal("textmuted", cTextMuted)
	keyword := themeColorSignal("keyword", cTextStrong)
	str := themeColorSignal("string", cSuccess)
	num := themeColorSignal("number", cWarning)
	comment := themeColorSignal("comment", cTextMuted)
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Text("预览").Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(cTextMuted))
		ui.Row().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Height(112), s.Radius(10), s.Background(frame), s.BorderWidth(1), s.BorderColor(cBorderStrong),
				s.Padding(10), s.Gap(7)).Children(func() {
				ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Width(7), s.Height(7), s.Radius(4), s.Background(themeColorSignal("danger", cDanger)))
					ui.Box().Style(s.Width(7), s.Height(7), s.Radius(4), s.Background(themeColorSignal("warning", cWarning)))
					ui.Box().Style(s.Width(7), s.Height(7), s.Radius(4), s.Background(themeColorSignal("success", cSuccess)))
					ui.Box().Style(s.Grow(1))
					ui.Box().Style(s.Width(54), s.Height(16), s.Radius(5), s.Background(accent))
				})
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Width(52), s.Height(16), s.Radius(4), s.Background(island), s.BorderWidth(1), s.BorderColor(cBorder))
					ui.Box().Style(s.Width(44), s.Height(16), s.Radius(4), s.Background(elev))
				})
				ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Width(16), s.Height(4), s.Radius(2), s.Background(keyword))
					ui.Box().Style(s.Width(42), s.Height(4), s.Radius(2), s.Background(text))
					ui.Box().Style(s.Width(28), s.Height(4), s.Radius(2), s.Background(str))
				})
				ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Width(24), s.Height(4), s.Radius(2), s.Background(num))
					ui.Box().Style(s.Width(58), s.Height(4), s.Radius(2), s.Background(comment))
				})
				ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Width(34), s.Height(4), s.Radius(2), s.Background(muted))
					ui.Box().Style(s.Width(70), s.Height(4), s.Radius(2), s.Background(island))
				})
			})
		})
	})
}

func themeColorSignal(key string, fallback s.Color) s.Color {
	v := normalizeThemeHex(themeEditorSignal(key).Peek())
	if v == "" {
		return fallback
	}
	return s.Hex(v)
}

var _ = fmt.Sprint
