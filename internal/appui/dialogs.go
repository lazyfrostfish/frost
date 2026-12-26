package appui

import (
	"context"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// dialogs renders every dialog of the window; a closed one draws
// nothing.
func (a *App) dialogs() {
	a.nameDialog(a.newFileOpen, "file-plus", "新建文件", "在项目树中创建文件", "文件名，例如 main.go", func(name string) {
		a.newFile(a.dlgTarget.Peek(), name)
	})
	a.nameDialog(a.newFolderOpen, "folder-plus", "新建文件夹", "在项目树中创建文件夹", "文件夹名", func(name string) {
		a.newFolder(a.dlgTarget.Peek(), name)
	})
	a.nameDialog(a.renameOpen, "pencil", "重命名", "为当前文件或文件夹换一个名字", "新名字", func(name string) {
		a.rename(a.dlgTarget.Peek(), name)
	})
	a.nameDialog(a.gotoOpen, "hash", "转到行", "输入行号后按回车", "行号", func(v string) {
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil || n < 1 {
			a.toast("请输入有效的行号")
			return
		}
		if t := a.activeTab(); t != nil && t.st != nil {
			t.st.GoTo(editorPos(n, 0))
		}
	})
	a.deleteDialog()
	a.newProjectDialog()
	a.nameDialog(a.renameSymOpen, "pencil", "重命名符号", "由语言服务器在整个工作区内重命名", "新名字", func(name string) {
		a.applyRename(name)
	})
	a.nameDialog(a.newBranchOpen, "git-branch", "新建分支", "创建并切换到新分支", "分支名", func(name string) {
		a.createBranch(name)
	})
	a.nameDialog(a.sshOpen, "terminal", "SSH 会话", "输入 user@host，通过 SSH 连接到远程主机", "user@host", func(v string) {
		v = strings.TrimSpace(v)
		if v == "" {
			return
		}
		a.openTerminal("ssh:" + v)
	})
	a.settingsDialog()
	a.themeEditorDialog()
	a.gitDiffDialog()
	a.blameDialog()
	a.previewDialog()
	a.updateDialog()
	a.remoteDialog()
}

// dialogInput is the shared text field look of Orbit's modal dialogs.
func dialogFieldField(sig *ui.Signal[string], placeholder string, onSubmit func()) ui.Element {
	return ui.TextInputBase(sig).
		Placeholder(placeholder).
		OnSubmit(onSubmit).
		Style(s.Width(s.Fill), s.Height(36), s.MinHeight(0), s.PaddingY(0), s.PaddingX(11), s.Radius(9),
			s.Background(cInput), s.BorderWidth(1), s.BorderColor(cBorder), s.FontSize(13), s.TextColor(cText),
			s.Focused(s.BorderColor(cAccent)))
}

// nameDialog is the dialog of a name: a file, a folder, a rename or a
// line to go to.
func (a *App) nameDialog(open *ui.Signal[bool], icon, title, hint, placeholder string, onSubmit func(string)) {
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		dialogPanel(backdrop, panel, 440)
		dialogHeader(icon, title, hint, false)
		ui.Show(func() bool { return a.dlgTarget.Get() != "" }, func() {
			ui.Row().
				Style(s.Width(s.Fill), s.Height(32), s.PaddingX(10), s.Radius(8), s.Gap(7),
					s.Background(cInput), s.BorderWidth(1), s.BorderColor(cBorderSubtle), s.Align(s.Center)).
				Children(func() {
					iconEl("folder", 13, cTextFaint)
					ui.Text(a.dlgTarget.Get()).
						Style(s.Grow(1), s.FontSize(11), s.TextColor(cTextMuted), s.NoWrap(true), s.Ellipsis("…"))
				})
		})
		dialogFieldLabel("名称")
		dialogFieldField(a.dlgInput, placeholder, func() {
			onSubmit(a.dlgInput.Peek())
			open.Set(false)
		})
		dialogFoot(func() {
			buttonSecondary("", "取消", func() { open.Set(false) })
			buttonPrimary("确定", func() {
				onSubmit(a.dlgInput.Peek())
				open.Set(false)
			})
		})
	})
}

// deleteDialog asks before removing a file or folder.
func (a *App) deleteDialog() {
	ui.DialogBase(a.deleteOpen, func(backdrop, panel ui.Element) {
		dialogPanel(backdrop, panel, 430)
		dialogHeader("trash-2", "删除", "删除后无法恢复，确定要继续吗？", true)
		ui.Row().
			Style(s.Width(s.Fill), s.Padding(11, 12), s.Radius(10), s.Gap(9), s.Align(s.Center),
				s.Background(s.RGBA(224, 82, 82, 0.10)), s.BorderWidth(1), s.BorderColor(s.RGBA(224, 82, 82, 0.28))).
			Children(func() {
				iconEl("triangle-alert", 14, cDanger)
				ui.Text(a.dlgInput.Get()).
					Style(s.Grow(1), s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(cText),
						s.NoWrap(true), s.Ellipsis("…"))
			})
		dialogFoot(func() {
			buttonSecondary("", "取消", func() { a.deleteOpen.Set(false) })
			buttonDanger("删除", func() {
				a.remove(a.dlgTarget.Peek())
				a.deleteOpen.Set(false)
			})
		})
	})
}

// pickDir asks the system for a folder.
func (a *App) pickDir() string {
	path, err := a.svc.PickProject(context.Background())
	if err != nil || path == "" {
		return ""
	}
	return path
}
