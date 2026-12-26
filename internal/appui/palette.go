package appui

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
	"github.com/egoist/mygo/ui/editor"
)

// paletteHost keeps the command palette's state and the actions behind its
// items. The App's own struct lives in app.go, so the palette keeps what
// needs to travel between its mount, its shortcut and its items here, and
// the App registers itself with initPalette.
type paletteHost struct {
	once    sync.Once
	pal     *command.State
	app     *App
	actions map[string]func()
}

// pal is the window's single command palette.
var pal paletteHost

// quickOpen switches the palette into Go-To-File mode (Ctrl+P).
var quickOpen = ui.NewSignal(false)

// palMode names the palette's current list: commands (default), files
// (quick open), symbols (workspace symbols) or actions (code actions).
var palMode = ui.NewSignal("commands")

// palRecent holds the IDs of the commands chosen most recently, newest
// first, at most maxRecent. It lives in memory for the session: the
// commands palette shows these in a "最近" section at the top.
var palRecent = ui.NewSignalFunc([]string(nil), nil)

// maxRecent is how many recently used commands the palette keeps.
const maxRecent = 5

// state creates the palette's state once.
func (h *paletteHost) state() *command.State {
	h.once.Do(func() {
		h.pal = command.NewState()
		h.pal.Label = "命令面板"
		h.pal.Placeholder = "搜索命令…"
		h.pal.EmptyText = "没有匹配的命令"
	})
	return h.pal
}

// initPalette registers the app with the palette. Call it once when the
// workbench builds, before openPalette or the items are used.
func (a *App) initPalette() {
	pal.app = a
	pal.state()
}

// mountPalette registers the app and mounts the palette in one call: the
// one the workbench's view needs, as dialogs are mounted.
func (a *App) mountPalette() ui.Element {
	a.initPalette()
	return mountPalette()
}

// mountPalette mounts the palette in the current component. Call it once in
// a view's children, next to the dialogs; it draws nothing until
// openPalette shows it, and needs initPalette (or the App method of the
// same name) to have run first.
func mountPalette() ui.Element {
	if pal.app == nil || pal.pal == nil {
		return ui.Box().Style(s.Width(0), s.Height(0))
	}
	st := pal.pal
	// Closing clears the query, so reopening starts fresh, as
	// command.Palette does.
	ui.Watch(st.Open.Get, func(open, _ bool) {
		if !open {
			st.Query.Set("")
		}
	})
	// The app draws its own palette content over command.Palette, since
	// command.Item has no icon or group fields; the items still follow the
	// app's signals, and the actions are kept beside them for choose.
	ui.Dialog(st.Open, func(panel ui.Element) { pal.paletteContent(panel) })
	return ui.Box().Style(s.Width(0), s.Height(0))
}

// openPalette shows the command palette (Ctrl+Shift+P).
func openPalette() {
	if pal.app == nil {
		return
	}
	quickOpen.Set(false)
	palMode.Set("commands")
	st := pal.state()
	st.Label = "命令面板"
	st.Placeholder = "搜索命令…"
	st.EmptyText = "没有匹配的命令"
	st.Width, st.Height = 560, 320
	st.Open.Set(true)
}

// openQuickOpen shows the Go-To-File palette (Ctrl+P).
func openQuickOpen() {
	if pal.app == nil {
		return
	}
	quickOpen.Set(true)
	palMode.Set("files")
	st := pal.state()
	st.Label = "文件查找器 (FileFinder)"
	st.Placeholder = "输入文件名或路径…"
	st.EmptyText = "没有匹配的文件"
	st.Width, st.Height = 560, 320
	st.Open.Set(true)
}

// choose runs the action of the item the palette chose, remembering the
// command among the recently used ones.
func (h *paletteHost) choose(id string) {
	wasQuick := quickOpen.Peek()
	if wasQuick {
		quickOpen.Set(false)
	}
	if palMode.Peek() == "commands" && !wasQuick {
		h.rememberRecent(id)
	}
	if fn, ok := h.actions[id]; ok {
		fn()
	}
}

// rememberRecent moves id to the front of the recently used commands,
// keeping the newest maxRecent.
func (h *paletteHost) rememberRecent(id string) {
	out := make([]string, 0, maxRecent)
	out = append(out, id)
	for _, v := range palRecent.Peek() {
		if v == id || len(out) >= maxRecent {
			continue
		}
		out = append(out, v)
	}
	palRecent.Set(out)
}

// palShortcutActions maps a palette command ID to the shortcut action
// whose effective binding it runs, so the palette previews a rebound key
// instead of a stale default.
var palShortcutActions = map[string]string{
	"file.save":            "file.save",
	"file.saveAll":         "file.saveAll",
	"file.quickOpen":       "file.quickOpen",
	"tool.television":      "file.television",
	"file.open":            "project.open",
	"file.closeTab":        "file.close",
	"edit.goto":            "nav.gotoLine",
	"edit.format":          "edit.format",
	"edit.rename":          "edit.rename",
	"edit.references":      "edit.references",
	"edit.codeActions":     "edit.codeActions",
	"nav.workspaceSymbols": "nav.workspaceSymbols",
	"edit.zoomIn":          "view.zoomIn",
	"edit.zoomOut":         "view.zoomOut",
	"edit.zoomReset":       "view.zoomReset",
	"view.splitRight":      "view.splitRight",
	"view.splitDown":       "view.splitDown",
	"view.project":         "nav.projectView",
	"view.search":          "nav.projectSearch",
	"view.terminal":        "run.terminal",
	"view.problems":        "nav.problems",
	"run.run":              "run.run",
	"tool.settings":        "general.settings",
}

// palShortcut returns the effective shortcut of a command: the binding of
// its shortcut action when it has one, so a rebound key shows as set in
// the settings, and otherwise the default sc given.
func palShortcut(id string, sc command.Shortcut) command.Shortcut {
	if actionID, ok := palShortcutActions[id]; ok {
		if sig, ok := shortcutSignals[actionID]; ok {
			return sig.Peek()
		}
	}
	return sc
}

// items builds the palette's commands from the app's state. It reads the
// app's signals, so the list follows the project, the tabs and the run as
// they change.
func (h *paletteHost) items() []command.Item {
	a := h.app
	if a == nil {
		return nil
	}
	h.actions = make(map[string]func())
	switch palMode.Peek() {
	case "symbols":
		return a.symbolPaletteItems(h)
	case "actions":
		return a.actionPaletteItems(h)
	}
	var out []command.Item
	add := func(id, title, detail, keywords string, sc command.Shortcut, disabled bool, run func()) {
		h.actions[id] = run
		out = append(out, command.Item{
			ID: id, Title: title, Detail: detail, Keywords: keywords,
			Shortcut: palShortcut(id, sc), Disabled: disabled,
		})
	}
	noKey := command.Shortcut{}

	// FileFinder lists every file in the project tree and ranks matches by
	// relative path and basename.
	if quickOpen.Get() {
		a.tree.Get()
		for _, f := range fileFinderEntries(a.tree.Peek()) {
			f := f
			id := "quick:" + f.path
			h.actions[id] = func() { a.openFile(f.path) }
			out = append(out, command.Item{
				ID: id, Title: f.rel, Detail: f.path,
				Keywords: "file finder filefinder quick open goto " + f.rel + " " + f.name,
				Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyP},
			})
		}
		return out
	}

	// what the state is now
	p := a.project.Get()
	a.tabs.Get()
	a.active.Get()
	a.tick.Get()
	a.recent.Get()
	a.running.Get()
	a.runVersion.Get()
	tabs := a.tabs.Peek()
	cur := a.activeTab()
	recents := a.recent.Peek()

	// ---- 文件 ----
	add("file.save", "保存", "保存当前文件", "save",
		command.Shortcut{Mods: ui.Cmd, Key: ui.KeyS}, cur == nil, a.saveActive)
	add("file.saveAll", "全部保存", "保存所有打开的文件", "save all",
		command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyS}, len(tabs) == 0, a.saveAll)
	add("file.quickOpen", "文件查找器 (FileFinder)", "按文件名或完整路径模糊查找并打开项目文件", "file finder filefinder quick open goto file",
		command.Shortcut{Mods: ui.Cmd, Key: ui.KeyP}, p == nil, openQuickOpen)
	add("file.preview", "预览当前文件", "Markdown / 图片 / SVG / PDF 预览", "preview markdown image svg pdf",
		noKey, cur == nil, func() {
			if cur != nil {
				a.openPreview(cur.path)
			}
		})
	add("file.open", "打开文件夹…", "打开一个项目文件夹", "open project folder",
		command.Shortcut{Mods: ui.Cmd, Key: ui.KeyO}, false, a.pickProject)
	add("file.newProject", "新建项目…", "创建一个新的项目", "new project create",
		noKey, false, a.openNewProjectDialog)
	add("file.newFile", "新建文件…", "在选中的目录中新建文件", "new file create",
		noKey, p == nil, func() {
			a.dlgTarget.Set(a.selectedDir())
			a.dlgInput.Set("")
			a.newFileOpen.Set(true)
		})
	add("file.newFolder", "新建文件夹…", "在选中的目录中新建文件夹", "new folder directory create",
		noKey, p == nil, func() {
			a.dlgTarget.Set(a.selectedDir())
			a.dlgInput.Set("")
			a.newFolderOpen.Set(true)
		})
	add("file.closeTab", "关闭文件", "关闭当前编辑的文件", "close file tab",
		command.Shortcut{Mods: ui.Cmd, Key: ui.KeyW}, cur == nil, func() { a.closeTab(a.active.Peek()) })
	add("file.closeAllTabs", "关闭全部文件", "", "close all tabs",
		noKey, len(tabs) == 0, a.closeAllTabs)
	add("file.closeProject", "关闭项目", "回到欢迎页", "close project",
		noKey, p == nil, a.closeProject)
	add("file.reveal", "在资源管理器中显示", "在系统的文件管理器中显示当前文件", "reveal explorer show in finder",
		noKey, cur == nil, a.revealActiveFile)
	add("file.copyPath", "复制文件路径", "复制当前文件的完整路径", "copy path clipboard",
		noKey, cur == nil, a.copyActivePath)
	add("file.reload", "从磁盘重新加载", "放弃未保存的修改，重新读取文件", "reload revert refresh disk",
		noKey, cur == nil, a.reloadActive)

	// ---- 编辑 ----
	add("edit.goto", "转到行…", "跳到指定行", "goto line jump",
		command.Shortcut{Mods: ui.Cmd, Key: ui.KeyL}, cur == nil, func() {
			a.dlgInput.Set("")
			a.gotoOpen.Set(true)
		})
	add("edit.format", "格式化文档", "用语言服务器整理当前文件（Ctrl+Alt+L）", "format gofmt beautify",
		command.Shortcut{Mods: ui.Cmd | ui.Alt, Key: ui.KeyL}, cur == nil, a.formatActiveSync)
	add("edit.rename", "重命名符号", "由语言服务器在整个工作区内重命名符号（F2）", "rename symbol refactor",
		command.Shortcut{Mods: 0, Key: ui.KeyF2}, cur == nil, a.beginRename)
	add("edit.references", "查找引用", "查找当前符号被引用的位置（Shift+F12）", "references usages find",
		command.Shortcut{Mods: ui.Shift, Key: ui.KeyF12}, cur == nil, a.findReferences)
	add("edit.codeActions", "代码操作…", "显示当前位置可用的快速修复与重构", "code actions quickfix refactor fix",
		command.Shortcut{Mods: ui.Cmd, Key: ui.KeyPeriod}, cur == nil, a.openCodeActions)
	add("nav.workspaceSymbols", "转到工作区符号…", "在整个项目中搜索符号", "workspace symbols project search",
		command.Shortcut{Mods: ui.Cmd, Key: ui.KeyT}, p == nil, a.openWorkspaceSymbols)
	add("edit.zoomIn", "增大字号", "把编辑器字号放大一级（Ctrl+=）", "zoom in font bigger",
		command.Shortcut{Mods: ui.Cmd, Key: ui.KeyEqual}, false, func() { a.zoomActive(1) })
	add("edit.zoomOut", "减小字号", "把编辑器字号缩小一级（Ctrl+-）", "zoom out font smaller",
		command.Shortcut{Mods: ui.Cmd, Key: ui.KeyMinus}, false, func() { a.zoomActive(-1) })
	add("edit.zoomReset", "重置字号", "把编辑器字号恢复为默认值（Ctrl+0）", "zoom reset font default",
		command.Shortcut{Mods: ui.Cmd, Key: ui.Key0}, false, func() { a.zoomActive(0) })
	runEd := func(cmd editor.Command) {
		if t := a.activeTab(); t != nil && t.st != nil {
			t.st.Run(cmd)
		}
	}
	add("edit.find", "查找", "在当前文件中查找", "find search in file ctrl+f",
		command.Shortcut{Mods: ui.Cmd, Key: ui.KeyF}, cur == nil, func() { runEd(editor.Find) })
	add("edit.replace", "查找和替换", "在当前文件中查找并替换（支持正则、大小写、全词）", "find replace regex",
		command.Shortcut{Mods: ui.Cmd, Key: ui.KeyH}, cur == nil, func() { runEd(editor.FindReplace) })
	add("edit.selectNext", "添加下一个匹配", "多光标：选中下一个与当前选区相同的文本（Ctrl+D）", "multi cursor select next occurrence",
		command.Shortcut{Mods: ui.Cmd, Key: ui.KeyD}, cur == nil, func() { runEd(editor.SelectNext) })
	add("edit.selectAllMatches", "选中全部匹配", "多光标：选中文件中所有与当前选区相同的文本", "multi cursor select all matches",
		command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyL}, cur == nil, func() { runEd(editor.SelectAllMatches) })
	add("edit.cursorAbove", "在上方添加光标", "多光标：在当前光标上方添加一个光标", "multi cursor add cursor above",
		command.Shortcut{Mods: ui.Cmd | ui.Alt, Key: ui.KeyUp}, cur == nil, func() { runEd(editor.AddCursorAbove) })
	add("edit.cursorBelow", "在下方添加光标", "多光标：在当前光标下方添加一个光标", "multi cursor add cursor below",
		command.Shortcut{Mods: ui.Cmd | ui.Alt, Key: ui.KeyDown}, cur == nil, func() { runEd(editor.AddCursorBelow) })
	add("edit.comment", "切换行注释", "注释或取消注释当前行/选区", "toggle comment line",
		command.Shortcut{Mods: ui.Cmd, Key: ui.KeySlash}, cur == nil, func() { runEd(editor.ToggleComment) })
	add("edit.duplicateLine", "向下复制行", "复制当前行或选区到下一行", "duplicate line copy down",
		command.Shortcut{Mods: ui.Cmd | ui.Alt, Key: ui.KeyDown}, cur == nil, func() { runEd(editor.DuplicateLinesDown) })
	add("edit.deleteLine", "删除行", "删除当前行或选中的行", "delete line cut line",
		command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyK}, cur == nil, func() { runEd(editor.DeleteLine) })
	add("edit.lineUp", "上移行", "把当前行或选区上移一行", "move line up",
		command.Shortcut{Mods: ui.Alt, Key: ui.KeyUp}, cur == nil, func() { runEd(editor.MoveLinesUp) })
	add("edit.lineDown", "下移行", "把当前行或选区下移一行", "move line down",
		command.Shortcut{Mods: ui.Alt, Key: ui.KeyDown}, cur == nil, func() { runEd(editor.MoveLinesDown) })
	add("edit.diagnostics", "重新加载诊断", "重新检查当前文件的问题", "diagnostics lint refresh problems",
		noKey, cur == nil, func() {
			if t := a.activeTab(); t != nil {
				a.loadDiagnostics(t.path)
			}
		})

	// ---- 视图 ----
	add("view.splitRight", "向右拆分编辑器", "将当前编辑器拆分到右侧", "split editor pane right",
		command.Shortcut{Mods: ui.Cmd, Key: ui.KeyBackslash}, false, func() { a.toggleSplit("right") })
	add("view.splitDown", "向下拆分编辑器", "将当前编辑器拆分到下方", "split editor pane down",
		command.Shortcut{Mods: ui.Cmd | ui.Alt, Key: ui.KeyBackslash}, false, func() { a.toggleSplit("down") })
	add("view.splitClose", "关闭拆分", "关闭第二编辑器窗格", "close split editor pane",
		noKey, true, func() { a.split.Set(false) })
	add("view.project", "项目", "显示或隐藏项目树", "project explorer tree files",
		command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyE}, false, func() { a.toggleLeft("project") })
	add("view.search", "搜索", "在项目中搜索文本", "search find in files",
		command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyF}, false, func() { a.toggleLeft("search") })
	add("view.structure", "结构", "查看当前文件的符号", "structure outline symbols",
		noKey, false, func() { a.toggleLeft("structure") })
	add("view.git", "提交", "查看 Git 更改", "git commit vcs changes",
		noKey, false, func() { a.toggleLeft("git") })
	add("view.run", "运行", "显示或隐藏运行面板", "run panel output console",
		noKey, false, func() { a.toggleBottom("run") })
	add("view.terminal", "终端", "显示或隐藏终端面板（Alt+F12）", "terminal shell console",
		command.Shortcut{Mods: ui.Alt, Key: ui.KeyF12}, false, a.toggleTerminal)
	add("view.problems", "问题", "显示或隐藏问题面板", "problems errors warnings",
		noKey, false, a.showProblems)
	add("view.todos", "TODO", "显示或隐藏 TODO 面板", "todo fixme marker list",
		noKey, false, func() {
			a.bottomOpen.Set(true)
			a.bottomTool.Set("todos")
		})
	add("view.notifications", "通知", "显示或隐藏通知", "notifications",
		noKey, false, func() { a.toggleRight("notifications") })
	add("view.ai", "AI 助手", "显示或隐藏 AI 助手", "ai assistant",
		noKey, false, func() { a.toggleRight("ai") })
	add("view.agents", "任务", "显示或隐藏代理任务", "agents tasks background",
		noKey, false, func() { a.toggleRight("agents") })
	add("view.minimap", "切换小地图", "在编辑器右侧显示或隐藏代码小地图", "minimap overview map",
		noKey, false, func() { setMinimap.Update(func(v bool) bool { return !v }) })
	add("view.stickyScroll", "切换粘性滚动", "滚动时把作用域标题固定在编辑器顶部", "sticky scroll header",
		noKey, false, func() { setStickyScroll.Update(func(v bool) bool { return !v }) })
	add("view.softWrap", "切换自动换行", "让长行在编辑器里折行显示", "word wrap soft wrap",
		noKey, false, func() { setSoftWrap.Update(func(v bool) bool { return !v }) })
	add("view.gitGutter", "切换 Git 变更标记", "在编辑器左侧显示相对 HEAD 的增删标记", "git gutter diff change markers",
		noKey, false, func() { setGitGutter.Update(func(v bool) bool { return !v }) })
	add("view.autosave", "切换自动保存", "停止输入后自动保存当前文件", "autosave auto save",
		noKey, false, func() { setAutoSave.Update(func(v bool) bool { return !v }) })
	add("view.formatOnSave", "切换保存时格式化", "保存时自动运行语言服务器格式化", "format on save gofmt",
		noKey, false, func() { setFormatOnSave.Update(func(v bool) bool { return !v }) })

	// ---- 导航（到处搜索）----
	for i, t := range tabs {
		i, t := i, t
		add(fmt.Sprintf("goto.tab:%d", i), "转到文件: "+t.name, t.rel, "go to file open tab switch",
			noKey, false, func() { a.setPaneActive(a.active, i) })
	}
	for i, r := range recents {
		i, r := i, r
		add(fmt.Sprintf("goto.recent:%d", i), "打开最近的项目: "+r.Name, r.Path, "recent project open",
			noKey, false, func() { a.openProject(r.Path) })
	}

	// ---- 运行 ----
	add("run.run", "运行", "运行当前配置的命令", "run start execute",
		command.Shortcut{Mods: ui.Cmd, Key: ui.KeyF5}, a.running.Get(), a.run)
	add("run.stop", "停止", "停止正在运行的进程", "stop terminate kill",
		noKey, !a.running.Get(), a.stopRun)
	for i, c := range a.runPresets() {
		c := c
		add(fmt.Sprintf("run.preset:%d", i), "运行 '"+c+"'", "切换运行配置并运行", "run preset "+c,
			noKey, false, func() { a.runPreset(c) })
	}
	add("run.clear", "清除运行输出", "", "clear output console",
		noKey, len(a.runLines()) == 0, a.clearRun)

	// ---- Git ----
	add("git.refresh", "刷新 Git 状态", "重新读取分支和更改的文件", "git refresh status branch",
		noKey, p == nil || !p.IsGit, func() { a.refreshGit() })
	add("git.stage", "暂存全部更改", "把工作区的所有更改加入暂存区", "git stage add staged",
		noKey, p == nil || !p.IsGit, func() { a.gitRun("暂存全部", func() error { return a.svc.GitStage("") }) })
	add("git.unstage", "取消全部暂存", "把已暂存的更改移回工作区", "git unstage reset reset-staged",
		noKey, p == nil || !p.IsGit, func() { a.gitRun("取消暂存", func() error { return a.svc.GitUnstage("") }) })
	add("git.commit", "提交", "用填写的提交说明提交已暂存的更改", "git commit vcs",
		noKey, p == nil || !p.IsGit, func() { a.bottomOpen.Set(true); a.bottomTool.Set("git"); a.gitCommit() })
	add("git.push", "推送到远程", "推送当前分支到远端", "git push remote",
		noKey, p == nil || !p.IsGit, func() { a.gitRun("推送", func() error { return a.svc.GitPush(context.Background()) }) })
	add("git.pull", "从远程拉取", "拉取当前分支的远端更改", "git pull fetch remote",
		noKey, p == nil || !p.IsGit, func() { a.gitRun("拉取", func() error { return a.svc.GitPull(context.Background()) }) })
	add("git.branchNew", "新建分支…", "创建并切换到新的 Git 分支", "git branch new create checkout",
		noKey, p == nil || !p.IsGit, func() {
			a.bottomOpen.Set(true)
			a.bottomTool.Set("git")
			a.newBranchOpen.Set(true)
		})
	add("git.diff", "查看更改差异", "打开并排差异查看器，支持词级高亮与 Hunk 暂存", "git diff compare changes hunks stage",
		noKey, p == nil || !p.IsGit, a.openFirstGitDiff)
	add("git.blame", "查看当前文件 Blame", "逐行查看当前文件最后一次修改的提交", "git blame annotate commit",
		noKey, cur == nil, a.openBlameActive)

	// ---- 工具 ----
	add("tool.settings", "设置…", "打开设置", "settings preferences options",
		command.Shortcut{Mods: ui.Cmd, Key: ui.KeyComma}, false, func() { a.openSettings("") })
	add("tool.plugins", "插件管理…", "查看、启用或停用本地插件", "plugins extensions manage",
		noKey, false, func() { a.openSettings("plugins") })
	add("tool.television", "Television 查找文件…", "用本机的 Television (tv) 模糊查找并在编辑器中打开文件", "television tv fuzzy finder file finder 文件查找",
		command.Shortcut{Mods: ui.Cmd | ui.Alt, Key: ui.KeyP}, false, a.openTelevisionFiles)
	add("tool.http", "HTTP 客户端", "发送 HTTP 请求并查看响应", "http request rest api client",
		noKey, false, a.openHTTPTool)
	add("tool.database", "数据库客户端", "通过 sqlite3 / psql / mysql 客户端执行 SQL", "database sql query sqlite postgres mysql",
		noKey, false, a.openDBTool)
	add("tool.terminalSSH", "新建远程会话…", "连接 SSH 主机或 WSL 发行版", "terminal ssh remote wsl",
		noKey, false, a.openRemoteDialog)

	// ---- 调试 ----
	add("debug.open", "调试面板", "查看调用栈、变量和调试输出", "debug dap breakpoint stack",
		noKey, false, a.openDebugTool)
	add("debug.start", "启动调试", "用 Delve DAP 在调试模式下运行项目", "debug start delve dlv",
		noKey, a.debugRunning.Get(), a.startDebug)
	add("debug.breakpoint", "切换断点", "在当前行添加或移除断点", "debug breakpoint toggle",
		noKey, cur == nil, a.toggleBreakpointAtCursor)
	add("debug.continue", "继续", "继续执行到下一个断点", "debug continue resume",
		noKey, !a.debugStopped.Get(), a.debugContinue)
	add("debug.stop", "停止调试", "结束当前调试会话", "debug stop terminate",
		noKey, !a.debugRunning.Get(), a.stopDebug)

	// ---- 插件命令 ----
	pluginState.Get()
	for _, pc := range enabledPluginCommands() {
		rec, cmd := pc.rec, pc.cmd
		title := cmd.Title
		if strings.TrimSpace(title) == "" || strings.TrimSpace(cmd.Command) == "" {
			continue
		}
		cmdID := cmd.ID
		id := "plugin." + rec.manifest.ID + "." + cmdID
		if cmdID == "" {
			id = "plugin." + rec.manifest.ID + "." + fmt.Sprint(len(cmd.Command))
		}
		desc := rec.manifest.Name
		if cmd.Description != "" {
			desc += " · " + cmd.Description
		}
		add(id, title, desc, "plugin "+rec.manifest.ID+" "+title, noKey, false, func() {
			a.runPluginCommand(rec.key, cmdID)
		})
	}

	// ---- 帮助 ----
	add("help.about", "关于 Orbit", "查看版本信息", "about version help",
		noKey, false, a.about)
	add("help.update", "检查更新", "检查是否有新版本可用", "update upgrade version",
		noKey, false, a.checkForUpdate)
	return out
}

// ---- actions the palette shares with the rest of the app ----

// revealActiveFile shows the active file in the system file manager.
func (a *App) revealActiveFile() {
	if t := a.activeTab(); t != nil {
		reveal(t.path)
	}
}

// copyActivePath copies the active file's path to the clipboard.
func (a *App) copyActivePath() {
	if t := a.activeTab(); t != nil {
		copyText(t.path)
	}
}

// reloadActive re-reads the active file from disk, dropping unsaved edits.
func (a *App) reloadActive() {
	t := a.activeTab()
	if t == nil {
		return
	}
	info, err := a.svc.ReadFile(t.path)
	if err != nil {
		a.errorToast(err)
		return
	}
	t.encoding = info.Encoding
	if t.encoding == "" {
		t.encoding = "UTF-8"
	}
	t.buf.Reset(info.Text)
	a.bump()
	a.refreshDiffBases()
}

// showProblems opens the problems panel and refreshes the diagnostics of
// the active file.
func (a *App) showProblems() {
	a.bottomTool.Set("problems")
	a.bottomOpen.Set(true)
	if t := a.activeTab(); t != nil {
		a.loadDiagnostics(t.path)
	}
}

// runPreset switches the run configuration to cmd and runs it.
func (a *App) runPreset(cmd string) {
	a.runConfig.Set(cmd)
	a.run()
}

// about shows the version in a toast.
func (a *App) about() {
	v := a.version
	if v == "" {
		v = "1.0.0"
	}
	a.toast("Orbit " + v)
}

// formatActive runs the language server's formatter on the active file and
// applies the edits it returns to the buffer, as one step of undo.
func (a *App) formatActive() {
	t := a.activeTab()
	if t == nil {
		return
	}
	if t.lang != "go" {
		a.toast("只有 Go 文件支持格式化")
		return
	}
	safeGo("appui goroutine", func() {
		edits, err := a.svc.LSPFormat(context.Background(), t.path)
		if err != nil {
			a.notifyError(err)
			return
		}
		if len(edits) == 0 {
			a.notifyToast("文件已经符合格式")
			return
		}
		// LSP 的位置从 0 起；先换成缓冲区的偏移，再从后往前套用，
		// 这样前面的编辑不会挪动后面的位置。缓冲区只在本 UI 线程上读写。
		postUI(func() {
			if !a.tabOpen(t) || t.st == nil {
				return
			}
			type span struct {
				start, end int
				text       string
			}
			spans := make([]span, 0, len(edits))
			for _, e := range edits {
				start := t.buf.Offset(editor.Pos{Line: e.Line - 1, Col: e.Col - 1})
				end := t.buf.Offset(editor.Pos{Line: e.EndLine - 1, Col: e.EndCol - 1})
				if end < start {
					continue
				}
				spans = append(spans, span{start, end, e.NewText})
			}
			sort.SliceStable(spans, func(i, j int) bool { return spans[i].start > spans[j].start })
			t.buf.Transact(func() {
				for _, sp := range spans {
					t.buf.Edit(editor.Edit{Start: sp.start, End: sp.end, Text: sp.text})
				}
			})
			a.toast("已格式化 " + t.name)
		})
	})
}
