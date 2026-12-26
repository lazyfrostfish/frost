package appui

import (
	"errors"
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

// shortcutAction is one editable keyboard action. Actions are registered
// as window shortcuts from settings, so a rebound key takes effect as soon
// as the recorder commits.
type shortcutAction struct {
	id    string
	group string
	label string
	hint  string
	def   ui.KeyShortcut
	run   func(a *App)
}

var shortcutGroupOrder = []string{"通用", "文件与项目", "导航", "编辑", "运行与终端", "视图"}

var shortcutActions = []shortcutAction{
	{id: "file.save", group: "文件与项目", label: "保存", hint: "保存当前文件", def: ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyS}, run: func(a *App) { a.saveActive() }},
	{id: "file.saveAll", group: "文件与项目", label: "保存全部", hint: "保存所有已修改的文件", def: ui.KeyShortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyS}, run: func(a *App) { a.saveAll() }},
	{id: "file.close", group: "文件与项目", label: "关闭标签页", hint: "关闭当前标签页", def: ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyW}, run: func(a *App) {
		if len(a.tabs.Peek()) == 0 {
			if a.win != nil {
				a.win.Close()
			}
			return
		}
		a.closeTab(a.active.Peek())
	}},
	{id: "file.quickOpen", group: "文件与项目", label: "文件查找器 (FileFinder)", hint: "按文件名或路径跳转", def: ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyP}, run: func(a *App) { openQuickOpen() }},
	{id: "file.television", group: "文件与项目", label: "Television 查找文件", hint: "用 tv 模糊查找并打开文件", def: ui.KeyShortcut{Mods: ui.Cmd | ui.Alt, Key: ui.KeyP}, run: func(a *App) { a.openTelevisionFiles() }},
	{id: "project.open", group: "文件与项目", label: "打开文件夹", hint: "选择要打开的文件夹", def: ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyO}, run: func(a *App) { a.pickProject() }},

	{id: "general.palette", group: "通用", label: "命令面板", hint: "显示所有可用命令", def: ui.KeyShortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyP}, run: func(a *App) { openPalette() }},
	{id: "general.settings", group: "通用", label: "设置", hint: "打开设置", def: ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyComma}, run: func(a *App) { a.openSettings("") }},
	{id: "general.settingsAlt", group: "通用", label: "设置（备用）", hint: "打开设置的备用快捷键", def: ui.KeyShortcut{Mods: ui.Cmd | ui.Alt, Key: ui.KeyS}, run: func(a *App) { a.openSettings("") }},

	{id: "nav.gotoLine", group: "导航", label: "转到行", hint: "跳转到指定行", def: ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyL}, run: func(a *App) { a.gotoOpen.Set(true) }},
	{id: "nav.projectSearch", group: "导航", label: "项目搜索", hint: "在整个项目中搜索", def: ui.KeyShortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyF}, run: func(a *App) { a.showLeft("search") }},
	{id: "nav.projectView", group: "导航", label: "项目视图", hint: "显示或切换项目视图", def: ui.KeyShortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyE}, run: func(a *App) { a.showLeft("project") }},
	{id: "nav.problems", group: "导航", label: "问题面板", hint: "显示诊断与问题", def: ui.KeyShortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyM}, run: func(a *App) {
		a.bottomOpen.Set(true)
		a.bottomTool.Set("problems")
		if t := a.activeTab(); t != nil {
			a.loadDiagnostics(t.path)
		}
	}},
	{id: "nav.workspaceSymbols", group: "导航", label: "转到工作区符号", hint: "在项目中搜索符号", def: ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyT}, run: func(a *App) { a.openWorkspaceSymbols() }},

	{id: "edit.format", group: "编辑", label: "格式化", hint: "使用语言服务器格式化当前文件", def: ui.KeyShortcut{Mods: ui.Cmd | ui.Alt, Key: ui.KeyL}, run: func(a *App) { a.formatActiveSync() }},
	{id: "edit.rename", group: "编辑", label: "重命名符号", hint: "重命名当前符号", def: ui.KeyShortcut{Mods: 0, Key: ui.KeyF2}, run: func(a *App) { a.beginRename() }},
	{id: "edit.references", group: "编辑", label: "查找引用", hint: "查找当前符号被引用的位置", def: ui.KeyShortcut{Mods: ui.Shift, Key: ui.KeyF12}, run: func(a *App) { a.findReferences() }},
	{id: "edit.codeActions", group: "编辑", label: "代码操作", hint: "显示快速修复与重构", def: ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyPeriod}, run: func(a *App) { a.openCodeActions() }},

	{id: "run.run", group: "运行与终端", label: "运行", hint: "运行当前配置，再按一次停止", def: ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyF5}, run: func(a *App) { a.run() }},
	{id: "run.terminal", group: "运行与终端", label: "终端", hint: "显示或隐藏终端", def: ui.KeyShortcut{Mods: ui.Alt, Key: ui.KeyF12}, run: func(a *App) { a.toggleTerminal() }},

	{id: "view.splitRight", group: "视图", label: "向右分屏", hint: "在右侧拆分编辑器", def: ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyBackslash}, run: func(a *App) { a.toggleSplit("right") }},
	{id: "view.splitDown", group: "视图", label: "向下分屏", hint: "在下方拆分编辑器", def: ui.KeyShortcut{Mods: ui.Cmd | ui.Alt, Key: ui.KeyBackslash}, run: func(a *App) { a.toggleSplit("down") }},
	{id: "view.zoomIn", group: "视图", label: "放大字号", hint: "增大当前编辑器的字号", def: ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyEqual}, run: func(a *App) { a.zoomActive(1) }},
	{id: "view.zoomOut", group: "视图", label: "缩小字号", hint: "减小当前编辑器的字号", def: ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyMinus}, run: func(a *App) { a.zoomActive(-1) }},
	{id: "view.zoomReset", group: "视图", label: "重置字号", hint: "恢复默认字号", def: ui.KeyShortcut{Mods: ui.Cmd, Key: ui.Key0}, run: func(a *App) { a.zoomActive(0) }},
}

var (
	shortcutSignals = map[string]*ui.Signal[ui.KeyShortcut]{}
	shortcutRev     = ui.NewSignal(0)
)

func init() {
	for _, act := range shortcutActions {
		shortcutSignals[act.id] = ui.NewSignal(act.def)
	}
}

func shortcutSignalFor(id string) *ui.Signal[ui.KeyShortcut] {
	if sig, ok := shortcutSignals[id]; ok {
		return sig
	}
	sig := ui.NewSignal(ui.KeyShortcut{})
	shortcutSignals[id] = sig
	return sig
}

func shortcutByID(id string) (shortcutAction, bool) {
	for _, act := range shortcutActions {
		if act.id == id {
			return act, true
		}
	}
	return shortcutAction{}, false
}

// registerWindowShortcuts installs the effective shortcut of every action.
// It runs inside a ui.Dynamic so rebound keys replace the previous set.
func (a *App) registerWindowShortcuts() {
	for _, act := range shortcutActions {
		act := act
		k := shortcutSignalFor(act.id).Get()
		if k.IsZero() {
			continue
		}
		ui.Shortcut(k.Mods, k.Key, func() { act.run(a) })
	}
}

// validateShortcut refuses a shortcut already used by another action.
func validateShortcut(id string, k ui.KeyShortcut) error {
	if k.IsZero() {
		return nil
	}
	for _, act := range shortcutActions {
		if act.id == id {
			continue
		}
		if other := shortcutSignalFor(act.id).Peek(); !other.IsZero() && other == k {
			return errors.New("与「" + act.label + "」冲突")
		}
	}
	return nil
}

// shortcutChanged bumps the registry after a recorder commits a value and
// saves it to settings.json.
func (a *App) shortcutChanged() {
	shortcutRev.Set(shortcutRev.Peek() + 1)
	a.persistSettings()
}

// shortcutOverridesMap returns only shortcuts that differ from defaults,
// keyed by accelerator ("Ctrl+Shift+K", "" for cleared).
func shortcutOverridesMap() map[string]string {
	out := map[string]string{}
	for _, act := range shortcutActions {
		k := shortcutSignalFor(act.id).Peek()
		if k == act.def {
			continue
		}
		out[act.id] = k.Accelerator()
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// applyShortcutOverrides resets every action to its default and applies
// saved overrides.
func applyShortcutOverrides(saved map[string]string) {
	for _, act := range shortcutActions {
		shortcutSignalFor(act.id).Set(act.def)
	}
	for id, acc := range saved {
		sig, ok := shortcutSignals[id]
		if !ok {
			continue
		}
		if acc == "" {
			sig.Set(ui.KeyShortcut{})
			continue
		}
		if k, err := ui.ParseKeyShortcut(acc); err == nil {
			sig.Set(k)
		}
	}
	shortcutRev.Set(shortcutRev.Peek() + 1)
}

// resetShortcutOverrides restores every action to its default shortcut.
func (a *App) resetShortcutOverrides() {
	for _, act := range shortcutActions {
		shortcutSignalFor(act.id).Set(act.def)
	}
	a.shortcutChanged()
	a.toast("快捷键已恢复默认")
}

// settingsSearchEntry is one row matchable by the settings search.
type settingsSearchEntry struct {
	tab      string
	title    string
	hint     string
	category string
	keywords string
}

func settingsSearchEntries() []settingsSearchEntry {
	entries := []settingsSearchEntry{
		{"appearance", "界面语言", "切换菜单、设置与编辑器内置操作的显示语言（简体中文 / English）", "外观", "language locale english 中文 英文 简体 语言"},
		{"appearance", "主题", "界面与编辑器配色", "外观", "theme 颜色 配色 深色 浅色"},
		{"appearance", "跟随系统主题", "随操作系统浅色/深色外观切换 Orbit 配色", "外观", "system theme os dark light 跟随系统 深浅色"},
		{"appearance", "按键映射", "Orbit 默认、VSCode、IntelliJ IDEA、Vim、Neovim 与 Helix", "外观", "keymap 键位 vim neovim helix vscode idea"},
		{"appearance", "界面缩放", "调整整个窗口界面的显示比例（75% – 150%）", "外观", "scale dpi 高dpi 缩放 字体大小"},
		{"appearance", "界面字体", "菜单、面板与对话框使用的字体，可从已安装字体选择", "外观", "font ui 字体 界面"},
		{"appearance", "界面字号", "菜单、面板与对话框的文字大小（10 – 20 px）", "外观", "font size ui 字号 字体"},
		{"appearance", "强调色", "覆盖主题的强调色，按钮、选中态与焦点环同步变化", "外观", "accent color 主题色 强调色"},
		{"appearance", "界面密度", "紧凑、舒适或宽松的界面控件高度", "外观", "density compact spacious 密度 紧凑"},
		{"appearance", "显示状态栏", "在窗口底部显示状态栏", "外观", "status bar 状态栏"},
		{"appearance", "显示工具窗口竖条", "在窗口左右两侧显示工具窗口图标栏", "外观", "tool stripe 工具窗口 竖条 侧边栏"},
		{"appearance", "面包屑导航", "在编辑器顶部显示文件路径导航", "外观", "breadcrumbs 面包屑 路径 导航"},
		{"appearance", "减少动效", "关闭界面过渡与动画，仅保留瞬时状态变化", "辅助功能", "motion reduce animation 动效 动画 辅助功能"},
		{"appearance", "高对比度", "增强边框与次要文字的对比度，提升可读性", "辅助功能", "contrast accessibility 对比度 可读性 辅助功能"},
		{"appearance", "小地图", "在编辑器右侧显示代码缩略图", "编辑器", "minimap 缩略图"},
		{"appearance", "粘性滚动", "滚动时固定当前作用域的头部行", "编辑器", "sticky scroll 固定 作用域"},
		{"appearance", "括号着色", "为配对的括号使用不同的颜色", "编辑器", "bracket 彩虹括号"},
		{"appearance", "Git 变更标记", "在行号槽显示相对 HEAD 的新增与修改", "版本控制", "git gutter diff 行号 变更"},
		{"editor", "字体族", "编辑器与差异视图使用的等宽字体（内置 Maple Mono 与 JetBrains Mono）", "字体", "font family 字体 maple mono jetbrains"},
		{"editor", "回退字体", "主字体缺少字符时使用的回退字体", "字体", "fallback font 回退 字体 缺字"},
		{"editor", "字号", "编辑器等宽字体的字号（10–26）", "字体", "font size 字体"},
		{"editor", "行高", "行高相对字号的倍数（1.2–2.4）", "字体", "line height 行距"},
		{"editor", "连字", "启用字体编程连字（如 =>、!==、->）", "字体", "ligature 连字 字体 编程"},
		{"editor", "制表符宽度", "Tab 与缩进占用的列数（2–8）", "字体", "tab size 缩进 空格"},
		{"editor", "缩进方式", "缩进插入空格、制表符，或跟随语言与文本", "编辑", "indent 缩进 空格 制表符"},
		{"editor", "自动换行", "长行在编辑器中折行显示", "编辑", "wrap 换行"},
		{"editor", "空白字符", "显示空格与制表符的位置", "编辑", "whitespace 空白 空格"},
		{"editor", "换行缩进", "折行后第二行及之后的对齐方式", "编辑", "wrap indent 换行 缩进"},
		{"editor", "行号", "绝对行号、相对行号或隐藏", "编辑", "line number 相对"},
		{"editor", "光标样式", "编辑器的鼠标光标形状", "编辑", "cursor 光标 方块 下划线"},
		{"editor", "平滑光标", "光标短距离移动时平滑滑动", "编辑", "smooth cursor 光标 动画"},
		{"editor", "自动闭合", "输入左括号或引号时自动补全右侧", "编辑", "auto close 括号 引号"},
		{"editor", "内嵌提示", "在代码中显示参数名与推断类型提示", "编辑", "inlay hints 参数 类型"},
		{"editor", "签名帮助", "输入 ( 或 , 时在光标处显示函数签名", "编辑", "signature help 参数"},
		{"editor", "缩进参考线", "在代码缩进层级处绘制竖直参考线", "显示", "indent guides 缩进 参考线"},
		{"editor", "高亮当前行", "突出显示插入光标所在的整行", "显示", "highlight current line 当前行"},
		{"editor", "代码折叠", "在行号槽显示可折叠区域的标记", "显示", "folding 代码折叠"},
		{"editor", "常驻折叠标记", "鼠标离开行号槽时仍保留折叠区域标记", "显示", "fold markers 折叠"},
		{"editor", "滚动越过末尾", "允许把最后一行滚动到视口顶部", "显示", "scroll past end 滚动"},
		{"features", "自动保存", "停止输入后自动保存当前文件", "保存", "auto save 保存"},
		{"features", "自动保存延迟", "停止输入后等待多久自动保存（0.2–10 秒）", "保存", "auto save delay 保存 延迟"},
		{"features", "保存时格式化", "保存文件时自动运行语言服务器格式化", "保存", "format on save 格式化"},
		{"features", "去除行尾空白", "保存时删除每行末尾多余的空格与制表符", "保存", "trim trailing whitespace 空白"},
		{"features", "补末尾换行", "保存时在文件末尾补一个换行符", "保存", "final newline 末尾 换行"},
		{"terminal", "默认 Shell", "新建终端时默认启动的命令行", "终端", "shell terminal powershell cmd wsl 终端"},
		{"terminal", "终端字体", "终端网格使用的等宽字体", "终端", "terminal font 终端 字体"},
		{"terminal", "终端字号", "终端字符的字号（9–20）", "终端", "terminal size 终端 字号"},
		{"features", "语言服务", "109 种语言的内置元数据，按需启动语言服务器提供补全、跳转与诊断", "语言服务", "lsp language server 诊断 补全 语言 109"},
		{"servers", "语言服务器", "覆盖 109 种语言，支持检测、一键安装与自动配置语言服务", "语言服务", "lsp gopls pyright rust-analyzer typescript-language-server server 安装 下载 语言"},
		{"servers", "自动配置语言服务", "检测并安装缺失的语言服务器", "语言服务", "detect install 安装 检测 重新检测 下载"},
		{"plugins", "插件", "管理用户与项目中的本地插件及贡献的命令", "插件", "plugin extension 插件 扩展 命令"},
		{"appearance", "背景图片", "为整个窗口或编辑器选择背景图片、不透明度、填充方式、位置与模糊", "背景", "background image wallpaper 背景 图片 壁纸"},
		{"appearance", "毛玻璃表面", "让面板与工具窗口半透明，透出背景图片；可调表面、弹出层不透明度与饱和度", "背景", "glass mica blur acrylic 毛玻璃 透明 模糊 饱和度"},
		{"editor", "字重", "编辑器文字的字重（100–900，常规 400）", "字体", "font weight 字重 粗细"},
		{"editor", "斜体注释", "以斜体显示代码注释", "字体", "italic comment 斜体 注释"},
		{"editor", "自动配对", "自动闭合括号、引号与中文括号引号", "自动配对", "auto close bracket quote pairing 括号 引号 配对"},
		{"editor", "诊断与悬停", "悬停快速文档、延迟、行内诊断、悬停卡片位置与图片预览", "诊断与悬停", "hover diagnostics quick doc 悬停 诊断 文档"},
		{"editor", "语义高亮", "使用语言服务器语义标记着色局部变量、参数等", "语言默认值", "semantic highlight 语义 高亮"},
		{"editor", "非活动预处理代码置灰", "淡化 #if / #ifdef 中未生效的分支", "语言默认值", "inactive preprocessor c c++ 预处理 置灰"},
		{"editor", "彩虹括号", "按嵌套层级为括号着色并标记未匹配括号", "语言默认值", "rainbow brackets 彩虹括号 括号 嵌套"},
		{"editor", "滚轮缩放", "按住 Ctrl 滚动鼠标滚轮调整编辑器字号", "显示", "wheel zoom 滚轮 缩放"},
		{"editor", "在编辑器中启用拖放", "把文件拖放到编辑器打开或插入路径", "显示", "drag drop 拖放 拖拽"},
		{"editor", "底部虚拟空间", "在最后一行之后保留可滚动的空白区域", "显示", "virtual space 虚拟空间 滚动"},
		{"editor", "自动换行文件", "分号分隔的文件名模式，匹配文件总是自动换行", "编辑", "soft wrap pattern 换行 文件 模式"},
		{"editor", "全局编码", "用于解码项目外非有效 UTF-8 的文件", "文件编码", "encoding utf-8 gbk 编码"},
		{"editor", "项目编码", "新文件的编码，也用于解码项目内旧编码文件", "文件编码", "encoding project 编码"},
		{"editor", "属性文件默认编码", "属性文件 (*.properties) 的默认编码", "文件编码", "properties encoding 属性 编码"},
		{"editor", "创建 UTF-8 时带 BOM", "保存 UTF-8 文件时写入 BOM", "文件编码", "utf-8 bom 编码"},
		{"editor", "Markdown 粘贴图片", "粘贴图片的保存目录与文件名模板", "Markdown", "markdown paste image 粘贴 图片"},
		{"markdown", "Markdown 字体", "Markdown 预览与渲染视图使用的字体与字号", "Markdown", "markdown font 字体 字号"},
		{"markdown", "正文宽度", "预览正文最大宽度、表格折行与分栏预览位置", "Markdown", "markdown width table split 宽度 表格 分栏"},
		{"markdown", "Markdown 渲染", "严格换行、Front Matter、标题编号、网络图片、行号、目录、打字机模式与格式工具栏", "Markdown", "markdown render toc front matter typewriter toolbar 渲染 目录"},
		{"templates", "代码模板", "实时模板：Tab 展开缩写、在补全中显示模板、编辑自定义模板", "代码模板", "live templates snippet 模板 实时模板 代码片段"},
		{"terminal", "控制台配色", "终端 ANSI 16 色与默认前景色方案（主题 / Godot / GitHub / One Dark / Solarized）", "终端", "console colors terminal ansi 配色 控制台"},
		{"servers", "内联提示", "在代码中显示语言服务器推断的类型与参数名提示", "语言服务", "inlay hints 内联提示 类型 参数"},
		{"servers", "问题面板", "在状态栏显示错误与警告入口，打开问题面板", "语言服务", "problems panel 问题 状态栏 诊断"},
		{"servers", "启动所有项目的语言服务器", "打开项目时直接启动找到的语言服务器", "语言服务", "lsp start all auto 启动 语言服务器"},
		{"servers", "初始化超时", "等待语言服务器完成初始化的最长时间", "语言服务", "lsp timeout 初始化 超时"},
		{"integration", "系统集成", "资源管理器右键菜单、关联文件类型与默认应用设置", "系统集成", "system integration explorer context menu file association default app 右键 关联 默认应用"},
	}
	for _, act := range shortcutActions {
		entries = append(entries, settingsSearchEntry{
			tab: "shortcuts", title: act.label, hint: "快捷键 · " + act.hint, category: act.group,
			keywords: "shortcut 快捷键 键盘 " + act.group,
		})
	}
	return entries
}

// matchSettings searches entries for q (case-insensitive).
func matchSettings(q string) []settingsSearchEntry {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return nil
	}
	var out []settingsSearchEntry
	for _, e := range settingsSearchEntries() {
		hay := strings.ToLower(fmt.Sprintf("%s %s %s %s", e.title, e.hint, e.category, e.keywords))
		if strings.Contains(hay, q) {
			out = append(out, e)
		}
	}
	return out
}
