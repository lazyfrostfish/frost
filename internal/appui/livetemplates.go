package appui

import (
	"fmt"
	"sort"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// liveTemplate is one code template: typing its abbreviation and pressing
// Tab expands it as a snippet (numbered placeholders with $1/$2.../$0), and
// it also appears in the completion popup when that option is enabled.
type liveTemplate struct {
	Abbrev string `json:"abbrev"`
	Desc   string `json:"desc,omitempty"`
	Group  string `json:"group"`
	Body   string `json:"body"`
}

// templateGroups is the order/choices offered by the template editor.
var templateGroups = []string{
	"Go", "Rust", "Python", "TypeScript", "JavaScript", "Java", "Kotlin", "C#", "C++", "C",
	"PHP", "Ruby", "Lua", "Shell Script", "PowerShell", "SQL", "Dart", "Swift", "Zig", "GDScript",
	"HTML", "CSS", "Markdown", "JSON", "YAML", "TOML", "通用",
}

var builtinTemplates = []liveTemplate{
	// Go
	{"main", "main function", "Go", "func main() {\n\t$0\n}"},
	{"iferr", "if err != nil { return ... }", "Go", "if err != nil {\n\treturn ${1:err}\n}"},
	{"fori", "Indexed for loop", "Go", "for i := 0; i < ${1:n}; i++ {\n\t$0\n}"},
	{"forr", "For range loop", "Go", "for ${1:_, v} := range ${2:collection} {\n\t$0\n}"},
	{"func", "Function", "Go", "func ${1:name}(${2}) ${3:error} {\n\t$0\n}"},
	{"meth", "Method", "Go", "func (${1:r} *${2:Receiver}) ${3:Name}(${4}) ${5:error} {\n\t$0\n}"},
	{"test", "Test function", "Go", "func Test${1:Name}(t *testing.T) {\n\t$0\n}"},
	{"bench", "Benchmark function", "Go", "func Benchmark${1:Name}(b *testing.B) {\n\t$0\n}"},
	{"st", "Struct type", "Go", "type ${1:Name} struct {\n\t$0\n}"},
	{"inf", "Interface type", "Go", "type ${1:Name} interface {\n\t$0\n}"},
	{"map", "Map literal", "Go", "map[${1:string}]${2:any}{\n\t$0\n}"},
	{"go", "Goroutine", "Go", "go func(${1}) {\n\t${0}\n}(${2})"},
	// Rust
	{"main", "main function", "Rust", "fn main() {\n\t${0}\n}"},
	{"fn", "Function", "Rust", "fn ${1:name}(${2}) -> ${3:()} {\n\t$0\n}"},
	{"pfn", "Public function", "Rust", "pub fn ${1:name}(${2}) -> ${3:()} {\n\t$0\n}"},
	{"test", "Test module", "Rust", "#[test]\nfn ${1:test_name}() {\n\t${0:assert_eq!(1, 1);}\n}"},
	{"struct", "Struct", "Rust", "struct ${1:Name} {\n\t${2:field}: ${3:Type},\n}"},
	{"enum", "Enum", "Rust", "enum ${1:Name} {\n\t${2:Variant},\n}"},
	{"impl", "Impl block", "Rust", "impl ${1:Type} {\n\t${0}\n}"},
	{"for", "For loop", "Rust", "for ${1:item} in ${2:iter} {\n\t$0\n}"},
	{"match", "Match expression", "Rust", "match ${1:value} {\n\t${2:pattern} => ${3:todo!()},\n}"},
	{"println", "Print line", "Rust", "println!(\"${1:Hello, world!}\");"},
	{"iflet", "If let", "Rust", "if let ${1:Some(x)} = ${2:option} {\n\t$0\n}"},
	// Python
	{"main", "Main guard", "Python", "if __name__ == \"__main__\":\n\t${0:main()}"},
	{"def", "Function", "Python", "def ${1:name}(${2}) -> ${3:None}:\n\t${0:pass}"},
	{"class", "Class", "Python", "class ${1:Name}:\n\tdef __init__(self${2:, value}) -> None:\n\t\t${3:pass}\n\t\n\t${0}"},
	{"for", "For loop", "Python", "for ${1:item} in ${2:items}:\n\t$0"},
	{"while", "While loop", "Python", "while ${1:condition}:\n\t$0"},
	{"if", "If block", "Python", "if ${1:condition}:\n\t$0"},
	{"try", "Try/except", "Python", "try:\n\t${1:pass}\nexcept ${2:Exception} as ${3:exc}:\n\t${4:raise}"},
	{"with", "With block", "Python", "with ${1:expr} as ${2:name}:\n\t$0"},
	{"lambda", "Lambda", "Python", "lambda ${1:x}: ${2:x}"},
	{"print", "Print", "Python", "print(f\"${1}\")"},
	// TypeScript / JavaScript
	{"log", "Console log", "TypeScript", "console.log(${0});"},
	{"log", "Console log", "JavaScript", "console.log(${0});"},
	{"fn", "Function", "TypeScript", "function ${1:name}(${2}): ${3:void} {\n\t$0\n}"},
	{"afn", "Arrow function", "TypeScript", "const ${1:name} = (${2}) => {\n\t$0\n};"},
	{"fn", "Function", "JavaScript", "function ${1:name}(${2}) {\n\t$0\n}"},
	{"afn", "Arrow function", "JavaScript", "const ${1:name} = (${2}) => {\n\t$0\n};"},
	{"for", "For loop", "JavaScript", "for (let ${1:i} = 0; ${1:i} < ${2:arr}.length; ${1:i}++) {\n\t$0\n}"},
	{"if", "If block", "JavaScript", "if (${1:condition}) {\n\t$0\n}"},
	{"ife", "if / else", "JavaScript", "if (${1:condition}) {\n\t${2}\n} else {\n\t$0\n}"},
	{"cls", "Class", "JavaScript", "class ${1:Name} {\n\tconstructor(${2}) {\n\t\t$0\n\t}\n}"},
	{"imp", "Import", "JavaScript", "import { ${1:name} } from \"${2:module}\";"},
	{"for", "For loop", "TypeScript", "for (let ${1:i} = 0; ${1:i} < ${2:arr}.length; ${1:i}++) {\n\t$0\n}"},
	{"if", "If block", "TypeScript", "if (${1:condition}) {\n\t$0\n}"},
	{"intf", "Interface", "TypeScript", "interface ${1:Name} {\n\t${0}\n}"},
	{"type", "Type alias", "TypeScript", "type ${1:Name} = ${2:string};"},
	{"imp", "Import", "TypeScript", "import { ${1:name} } from \"${2:module}\";"},
	// Java / Kotlin / C#
	{"main", "main method", "Java", "public static void main(String[] args) {\n\t${0}\n}"},
	{"sout", "System.out.println", "Java", "System.out.println(${0});"},
	{"psvm", "main method", "Kotlin", "fun main() {\n\t${0}\n}"},
	{"println", "println", "Kotlin", "println(${0})"},
	{"main", "Main method", "C#", "static void Main(string[] args) {\n\t${0}\n}"},
	{"cw", "Console.WriteLine", "C#", "Console.WriteLine(${0});"},
	{"for", "For loop", "C#", "for (int ${1:i} = 0; ${1:i} < ${2:n}; ${1:i}++) {\n\t$0\n}"},
	// C / C++
	{"main", "main function", "C", "int main(void) {\n\t${0}\n\treturn 0;\n}"},
	{"main", "main function", "C++", "int main() {\n\t${0}\n\treturn 0;\n}"},
	{"for", "For loop", "C++", "for (int ${1:i} = 0; ${1:i} < ${2:n}; ++${1:i}) {\n\t$0\n}"},
	{"cout", "std::cout", "C++", "std::cout << ${0} << std::endl;"},
	// Web
	{"html5", "HTML5 document", "HTML", "<!doctype html>\n<html lang=\"zh-CN\">\n<head>\n\t<meta charset=\"UTF-8\">\n\t<title>${1:Document}</title>\n</head>\n<body>\n\t$0\n</body>\n</html>"},
	{"script", "Script tag", "HTML", "<script src=\"${1}\"></script>"},
	{"flex", "Flexbox container", "CSS", "display: flex;\nalign-items: center;\njustify-content: center;\ngap: ${1:8px};"},
	{"grid", "Grid container", "CSS", "display: grid;\ngrid-template-columns: repeat(${1:3}, minmax(0, 1fr));\ngap: ${1:16px};"},
	// Scripts / data
	{"shebang", "Bash shebang", "Shell Script", "#!/usr/bin/env bash\nset -euo pipefail\n\n${0}"},
	{"if", "If block", "Shell Script", "if [[ ${1:condition} ]]; then\n\t$0\nfi"},
	{"for", "For loop", "Shell Script", "for ${1:item} in ${2:list}; do\n\t$0\ndone"},
	{"select", "SELECT statement", "SQL", "SELECT ${1:*}\nFROM ${2:table}\nWHERE ${3:condition};"},
	{"insert", "INSERT statement", "SQL", "INSERT INTO ${1:table} (${2:columns})\nVALUES (${3:values});"},
	{"fn", "Function", "PowerShell", "function ${1:Name} {\n\tparam(${2})\n\t${0}\n}"},
	{"fn", "Function", "PHP", "function ${1:name}(${2}) {\n\t${0}\n}"},
	{"def", "Method", "Ruby", "def ${1:name}(${2})\n\t${0}\nend"},
	{"fn", "Function", "Lua", "local function ${1:name}(${2})\n\t${0}\nend"},
	{"println", "println", "Dart", "print('${1:Hello, world!}');"},
	{"main", "main function", "Dart", "void main() {\n\t${0}\n}"},
	{"func", "Function", "Swift", "func ${1:name}(${2}) -> ${3:Void} {\n\t${0}\n}"},
	{"main", "main function", "Swift", "print(\"${1:Hello, world!}\")"},
	{"main", "main function", "Zig", "pub fn main() !void {\n\t${0}\n}"},
	{"func", "Function", "GDScript", "func ${1:name}(${2}) -> void:\n\t${0:pass}"},
	{"ready", "Ready callback", "GDScript", "func _ready() -> void:\n\t${0:pass}"},
	{"proc", "Process callback", "GDScript", "func _process(delta: float) -> void:\n\t${0:pass}"},
	// Generic
	{"todo", "TODO comment", "通用", "${1:// }TODO: ${0}"},
	{"fixme", "FIXME comment", "通用", "${1:// }FIXME: ${0}"},
}

// allLiveTemplates merges built-in templates with the user's custom/override
// templates (custom entries replace a built-in with the same group+abbrev).
func allLiveTemplates() []liveTemplate {
	custom := liveTemplatesSig.Peek()
	overrides := map[string]liveTemplate{}
	for _, c := range custom {
		if c.Abbrev == "" || c.Group == "" {
			continue
		}
		overrides[strings.ToLower(c.Group)+"|"+strings.ToLower(c.Abbrev)] = c
	}
	out := make([]liveTemplate, 0, len(builtinTemplates)+len(custom))
	seen := map[string]bool{}
	for _, t := range builtinTemplates {
		key := strings.ToLower(t.Group) + "|" + strings.ToLower(t.Abbrev)
		if c, ok := overrides[key]; ok {
			out = append(out, c)
			seen[key] = true
			continue
		}
		out = append(out, t)
	}
	var extras []liveTemplate
	for _, c := range custom {
		key := strings.ToLower(c.Group) + "|" + strings.ToLower(c.Abbrev)
		if c.Abbrev == "" || c.Group == "" || seen[key] {
			continue
		}
		extras = append(extras, c)
		seen[key] = true
	}
	sort.SliceStable(extras, func(i, j int) bool {
		if extras[i].Group != extras[j].Group {
			return extras[i].Group < extras[j].Group
		}
		return extras[i].Abbrev < extras[j].Abbrev
	})
	return append(out, extras...)
}

// templatesForTab returns templates applicable to a tab: its language group
// plus generic templates.
func templatesForTab(t *tab) []liveTemplate {
	if t == nil {
		return nil
	}
	lang := t.lang
	switch {
	case strings.Contains(lang, "TypeScript"):
		lang = "TypeScript"
	case strings.Contains(lang, "JavaScript"):
		lang = "JavaScript"
	case strings.HasPrefix(lang, "Go"):
		lang = "Go"
	case lang == "Shell":
		lang = "Shell Script"
	}
	out := make([]liveTemplate, 0, 16)
	for _, tpl := range allLiveTemplates() {
		if tpl.Group == lang || tpl.Group == "通用" {
			out = append(out, tpl)
		}
	}
	return out
}

// findTemplate expands the abbreviation for the tab's language.
func findTemplate(t *tab, abbrev string) (liveTemplate, bool) {
	if t == nil || abbrev == "" {
		return liveTemplate{}, false
	}
	for _, tpl := range templatesForTab(t) {
		if strings.EqualFold(tpl.Abbrev, abbrev) {
			return tpl, true
		}
	}
	return liveTemplate{}, false
}

// templateCompletions returns completion entries for the tab's templates,
// parsing each template body as a snippet.
func templateCompletions(t *tab) []editor.Completion {
	if !setTemplateInCompletion.Peek() {
		return nil
	}
	var out []editor.Completion
	for _, tpl := range templatesForTab(t) {
		sn, err := editor.ParseSnippet(tpl.Body)
		if err != nil {
			continue
		}
		out = append(out, editor.Completion{
			Label:   tpl.Abbrev,
			Detail:  tpl.Desc,
			Kind:    editor.CompletionSnippet,
			Snippet: sn,
		})
	}
	return out
}

// expandLiveTemplateTab handles Tab in an editor: if the word before the
// caret is a template abbreviation of the tab's language, it replaces the
// word with the parsed snippet and returns true (consuming the key).
func (a *App) expandLiveTemplateTab(t *tab) bool {
	if t == nil || t.st == nil || t.buf == nil || !setTemplateTabExpand.Peek() || t.large {
		return false
	}
	text := t.buf.Snapshot().String()
	off := t.st.Cursor()
	if off < 0 || off > len(text) {
		off = len(text)
	}
	start := off
	for start > 0 {
		r, sz := utf8LastRune(text[:start])
		if !(r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			break
		}
		start -= sz
	}
	if start == off {
		return false
	}
	abbrev := text[start:off]
	tpl, ok := findTemplate(t, abbrev)
	if !ok {
		return false
	}
	sn, err := editor.ParseSnippet(tpl.Body)
	if err != nil {
		return false
	}
	t.st.Select(start, off)
	if !t.st.InsertSnippet(sn) {
		return false
	}
	t.st.Refresh()
	return true
}

// utf8LastRune returns the rune ending at the end of s and its byte size.
func utf8LastRune(s string) (rune, int) {
	if s == "" {
		return 0, 0
	}
	i := len(s) - 1
	for i > 0 && s[i]&0xC0 == 0x80 {
		i--
	}
	r := rune(0)
	for _, c := range s[i:] {
		r = c
		break
	}
	return r, len(s) - i
}

// ---- settings page ----

var (
	liveTemplatesSig = ui.NewSignalFunc([]liveTemplate(nil), func(a, b []liveTemplate) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	})
	setTemplateTabExpand    = ui.NewSignal(true)
	setTemplateInCompletion = ui.NewSignal(true)
	tplSelectedGroup        = ui.NewSignal("Go")
	tplSelectedAbbrev       = ui.NewSignal("main")
	tplEditDesc             = ui.NewSignal("")
	tplEditBody             = ui.NewSignal("")
	tplEditGroup            = ui.NewSignal("Go")
	tplEditAbbrev           = ui.NewSignal("")
)

// settingsTemplatesPage is the "代码模板 / 实时模板" page: toggles for Tab
// expansion and completion display, a grouped template list and an editor
// for abbreviation/description/group/template text stored in settings.
func (a *App) settingsTemplatesPage() {
	all := allLiveTemplates()
	ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
		settingsCard("实时模板",
			settingsBoolRow("使用 Tab 展开缩写", "输入模板缩写后按 Tab 插入模板并把光标放到第一个占位符", setTemplateTabExpand, true),
			settingsBoolRow("在代码补全中显示实时模板", "在补全弹窗中把模板作为代码片段候选显示", setTemplateInCompletion, true),
		)
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Start)).Children(func() {
			// Left: template list grouped by language.
			ui.Column().
				Style(s.Width(300), s.Height(420), s.Radius(10), s.Background(cElev), s.BorderWidth(1), s.BorderColor(cBorder), s.Overflow(s.Clip)).
				Children(func() {
					ui.Row().Style(s.Height(32), s.Width(s.Fill), s.PaddingX(10), s.Gap(7), s.Align(s.Center), s.BorderWidth(0, 0, 1, 0), s.BorderColor(cBorderSubtle)).Children(func() {
						iconEl("copy", 13, cAccent)
						ui.Text("模板列表").Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(cTextSecond))
						ui.Spacer().Style(s.Grow(1))
						ui.Text(fmt.Sprintf("%d 个", len(all))).Style(s.FontSize(10.5), s.TextColor(cTextFaint))
					})
					ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Padding(6), s.Gap(1)).Children(func() {
							lastGroup := ""
							for _, tpl := range all {
								tpl := tpl
								if tpl.Group != lastGroup {
									lastGroup = tpl.Group
									ui.Text(tpl.Group).Style(s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(cTextFaint),
										s.LetterSpacing(0.5), s.PaddingLeft(6), s.PaddingTop(7), s.PaddingBottom(3))
								}
								selected := func() bool {
									return tplSelectedGroup.Get() == tpl.Group && tplSelectedAbbrev.Get() == tpl.Abbrev
								}
								ui.Row().
									Style(s.Width(s.Fill), s.Height(30), s.Radius(6), s.PaddingX(8), s.Gap(8), s.Align(s.Center),
										s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)),
										s.Dynamic(func() s.Attr {
											if selected() {
												return s.Background(cSelected)
											}
											return s.Background(s.Transparent)
										})).
									OnClick(func() {
										tplSelectedGroup.Set(tpl.Group)
										tplSelectedAbbrev.Set(tpl.Abbrev)
										tplEditGroup.Set(tpl.Group)
										tplEditAbbrev.Set(tpl.Abbrev)
										tplEditDesc.Set(tpl.Desc)
										tplEditBody.Set(tpl.Body)
									}).
									Children(func() {
										ui.Text(tpl.Abbrev).Style(s.FontSize(12), s.Font(fontMono), s.FontWeight(s.Medium), s.MinWidth(64),
											s.Dynamic(func() s.Attr {
												if selected() {
													return s.TextColor(cAccent)
												}
												return s.TextColor(cText)
											}))
										ui.Text(tpl.Desc).Style(s.FontSize(11), s.TextColor(cTextMuted), s.Grow(1), s.MinWidth(0), s.NoWrap(true), s.Ellipsis("…"))
									})
							}
						})
					})
				})
			// Right: editor for the selected or new template.
			ui.Column().
				Style(s.Grow(1), s.MinWidth(0), s.Padding(14), s.Radius(10), s.Background(cElev), s.BorderWidth(1), s.BorderColor(cBorder), s.Gap(10)).
				Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.End)).Children(func() {
						ui.Column().Style(s.Grow(1), s.Gap(5)).Children(func() {
							ui.Text("缩写").Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(cTextSecond))
							settingsInputBox(tplEditAbbrev, "例如 main", 0)
						})
						ui.Column().Style(s.Width(150), s.Gap(5)).Children(func() {
							ui.Text("分组").Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(cTextSecond))
							ui.Select(tplEditGroup, []string{"Go", "Rust", "Python", "TypeScript", "JavaScript", "Java", "Kotlin", "C#", "C++", "C", "PHP", "Ruby", "Lua", "Shell Script", "PowerShell", "SQL", "Dart", "Swift", "Zig", "GDScript", "HTML", "CSS", "Markdown", "JSON", "YAML", "TOML", "通用"}).Style(s.Width(150))
						})
					})
					ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
						ui.Text("描述").Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(cTextSecond))
						settingsInputBox(tplEditDesc, "模板说明，例如 main function", 0)
					})
					ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(5)).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
							ui.Text("模板文本").Style(s.Grow(1), s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(cTextSecond))
							ui.Text("$1 / ${1:占位符} 定义跳转位置，$0 为最终光标").Style(s.FontSize(10.5), s.TextColor(cTextFaint))
						})
						ui.Box().
							Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(150), s.Radius(8), s.Background(cInput), s.BorderWidth(1), s.BorderColor(cBorder), s.Overflow(s.Clip)).
							Children(func() {
								ui.TextAreaBase(tplEditBody).
									Placeholder("输入模板内容，例如 func main() {\n\t$0\n}").
									Lines(6, 14).
									Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Padding(9), s.Radius(8),
										s.Background(s.Transparent), s.FontSize(12), s.Font(fontMono), s.TextColor(cText), s.BorderWidth(0))
							})
					})
					ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.Button("保存模板").OnClick(func() {
							a.saveTemplateFromEditor(all)
						})
						ui.Button("新建模板").OnClick(func() {
							tplSelectedGroup.Set("")
							tplSelectedAbbrev.Set("")
							tplEditGroup.Set(currentEditorLang(a))
							tplEditAbbrev.Set("")
							tplEditDesc.Set("")
							tplEditBody.Set("")
						})
						ui.Button("恢复内置").OnClick(func() {
							a.deleteTemplateFromEditor()
						})
						ui.Spacer().Style(s.Grow(1))
						ui.Text(func() string {
							if tplEditAbbrev.Get() == "" {
								return "新模板"
							}
							return tplEditGroup.Get() + " · " + tplEditAbbrev.Get()
						}()).Style(s.FontSize(11), s.TextColor(cTextFaint))
					})
				})
		})
	})
}

func currentEditorLang(a *App) string {
	if t := a.activeTab(); t != nil && t.lang != "" {
		return t.lang
	}
	return "Go"
}

func settingsInputBox(sig *ui.Signal[string], placeholder string, _ int) ui.Element {
	return ui.Box().
		Style(s.Width(s.Fill), s.Height(30), s.Radius(6), s.Background(cInput), s.BorderWidth(1), s.BorderColor(cBorder), s.PaddingX(8), s.Align(s.Center)).
		Children(func() {
			ui.TextInputBase(sig).Placeholder(placeholder).Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Height(24),
				s.Padding(0), s.FontSize(12), s.TextColor(cText), s.Background(s.Transparent), s.BorderWidth(0))
		})
}

func (a *App) saveTemplateFromEditor(all []liveTemplate) {
	group := strings.TrimSpace(tplEditGroup.Peek())
	if group == "" {
		group = "通用"
	}
	abbrev := strings.TrimSpace(tplEditAbbrev.Peek())
	body := tplEditBody.Peek()
	if abbrev == "" {
		a.toast("请输入模板缩写")
		return
	}
	if strings.TrimSpace(body) == "" {
		a.toast("请输入模板文本")
		return
	}
	if _, err := editor.ParseSnippet(body); err != nil {
		a.toast("模板语法错误：" + err.Error())
		return
	}
	custom := append([]liveTemplate(nil), liveTemplatesSig.Peek()...)
	key := strings.ToLower(group) + "|" + strings.ToLower(abbrev)
	found := false
	for i := range custom {
		if strings.ToLower(custom[i].Group)+"|"+strings.ToLower(custom[i].Abbrev) == key {
			custom[i] = liveTemplate{Abbrev: abbrev, Desc: strings.TrimSpace(tplEditDesc.Peek()), Group: group, Body: body}
			found = true
			break
		}
	}
	if !found {
		custom = append(custom, liveTemplate{Abbrev: abbrev, Desc: strings.TrimSpace(tplEditDesc.Peek()), Group: group, Body: body})
	}
	liveTemplatesSig.Set(custom)
	tplSelectedGroup.Set(group)
	tplSelectedAbbrev.Set(abbrev)
	a.settingsRefresh.Update(func(v int) int { return v + 1 })
	a.toast("已保存模板 " + group + " · " + abbrev)
}

func (a *App) deleteTemplateFromEditor() {
	group := strings.TrimSpace(tplEditGroup.Peek())
	abbrev := strings.TrimSpace(tplEditAbbrev.Peek())
	if group == "" || abbrev == "" {
		return
	}
	key := strings.ToLower(group) + "|" + strings.ToLower(abbrev)
	custom := make([]liveTemplate, 0, len(liveTemplatesSig.Peek()))
	found := false
	for _, c := range liveTemplatesSig.Peek() {
		if strings.ToLower(c.Group)+"|"+strings.ToLower(c.Abbrev) == key {
			found = true
			continue
		}
		custom = append(custom, c)
	}
	if !found {
		// No custom override: reset the editor to the built-in value.
		for _, tpl := range builtinTemplates {
			if strings.EqualFold(tpl.Group, group) && strings.EqualFold(tpl.Abbrev, abbrev) {
				tplEditDesc.Set(tpl.Desc)
				tplEditBody.Set(tpl.Body)
				a.toast("已恢复内置模板")
				return
			}
		}
		a.toast("没有可删除的自定义模板")
		return
	}
	liveTemplatesSig.Set(custom)
	a.settingsRefresh.Update(func(v int) int { return v + 1 })
	a.toast("已删除自定义模板 " + group + " · " + abbrev)
}

func setTemplatesCopy() []liveTemplate {
	return append([]liveTemplate(nil), liveTemplatesSig.Peek()...)
}

// findTemplateInAll reports whether group+abbrev exists (built-in or custom).
func findTemplateInAll(all []liveTemplate, group, abbrev string) bool {
	for _, tpl := range all {
		if strings.EqualFold(tpl.Group, group) && strings.EqualFold(tpl.Abbrev, abbrev) {
			return true
		}
	}
	return false
}
