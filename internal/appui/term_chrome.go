package appui

import (
	"strings"

	"orbit/internal/term"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// termToolIcon resolves a terminal toolbar icon to the same ExpUI set that
// the workbench header buttons use. Copy has no alias in expuiAlias, so it
// resolves here directly.
func termToolIcon(name string) string {
	if name == "copy" {
		return expuiBase("general/copy")
	}
	return chromeIcon(name)
}

// termToolButton is the 26 DIP toolbar button shared with the workbench
// panel headers: an icon with a tooltip and hover/pressed feedback.
func termToolButton(icon, tooltip string, disabled bool, onClick func()) ui.Element {
	name := termToolIcon(icon)
	iconColor := cIcon
	if disabled {
		iconColor = cTextMuted
	}
	el := iconButtonBase(tooltip, 26, 26, radiusSM, onClick, func() {
		iconEl(name, 16, iconColor)
	})
	if disabled {
		el = el.Disabled(true)
	}
	return el
}

// termMiniButton is the compact 22 DIP icon button of the split pane header.
func termMiniButton(icon, tooltip string, onClick func()) ui.Element {
	name := termToolIcon(icon)
	return iconButtonBase(tooltip, 22, 22, radiusXS, onClick, func() {
		iconEl(name, 13, cTextMuted)
	})
}

// termSessionRunning reports whether the shell behind sess is still alive.
func termSessionRunning(sess *term.Session) bool {
	if sess == nil {
		return false
	}
	select {
	case <-sess.Done():
		return false
	default:
		return true
	}
}

// termStateChip is the terminal status indicator: a green dot while the
// shell is running, a danger pill once it has exited.
func termStateChip(sess *term.Session) ui.Element {
	running := termSessionRunning(sess)
	label := "已退出"
	color := cDanger
	if running {
		label = "运行中"
		color = cSuccess
	}
	return ui.Row().
		Style(s.Height(18), s.Radius(9), s.PaddingX(7), s.Gap(5), s.Align(s.Center), s.Justify(s.Center),
			s.Background(color.Alpha(0.16))).
		Children(func() {
			ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(color))
			ui.Text(label).Style(s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(color), s.NoWrap(true))
		})
}

// termShellChip names the shell shown in the pane.
func termShellChip(title string) ui.Element {
	return ui.Row().
		Style(s.Height(18), s.Radius(5), s.PaddingX(6), s.Gap(4), s.Align(s.Center), s.Justify(s.Center),
			s.Background(cSelected)).
		Tooltip("当前 Shell：" + title).
		Children(func() {
			iconEl("square-terminal", 11, cAccent)
			ui.Text(title).Style(s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(cText), s.NoWrap(true))
		})
}

// termStatusBar is the thin footer of a terminal pane: running state and
// shell chips, the session working directory, separated by a hairline from
// the terminal canvas.
func (a *App) termStatusBar(id int) ui.Element {
	sess := termSessionByID(id)
	title := termTitle(id)
	root := ""
	if p := a.project.Peek(); p != nil {
		root = p.Root
	}
	return ui.Column().
		Style(s.Width(s.Fill), s.Background(cIsland)).
		Children(func() {
			divider()
			ui.Row().
				Style(s.Height(24), s.Width(s.Fill), s.MinWidth(0), s.PaddingLeft(10), s.PaddingRight(10), s.Gap(8), s.Align(s.Center)).
				Children(func() {
					termStateChip(sess)
					termShellChip(title)
					if root == "" {
						ui.Spacer().Style(s.Grow(1))
						return
					}
					ui.Box().Style(s.Width(1), s.Height(12), s.Background(cBorder))
					ui.Row().
						Style(s.Grow(1), s.MinWidth(0), s.Gap(5), s.Align(s.Center)).
						Tooltip(root).
						Children(func() {
							iconEl("folder", 12, cTextMuted)
							ui.Text(root).
								Style(s.FontSize(10.5), s.Font(fontMono), s.TextColor(cTextMuted),
									s.NoWrap(true), s.Ellipsis("…"))
						})
				})
		})
}

// termPane is one terminal surface: the live shell canvas over its status
// footer. An empty pane has no footer of its own.
func (a *App) termPane(id int) {
	hasSession := termSessionByID(id) != nil
	ui.Column().
		Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.Overflow(s.Clip)).
		Children(func() {
			ui.Box().
				Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Overflow(s.Clip)).
				Children(func() { a.termPaneView(id) })
			if hasSession {
				a.termStatusBar(id)
			}
		})
}

// termEmptyState is shown when no shell is running: an icon tile, a short
// explanation, quick-start actions and the window shortcut for the panel.
func (a *App) termEmptyState() ui.Element {
	primary := "启动终端"
	return ui.Column().
		Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(10), s.Padding(18)).
		Children(func() {
			ui.Box().
				Style(s.Width(52), s.Height(52), s.Radius(14), s.Background(cSelected),
					s.BorderWidth(1), s.BorderColor(cBorderSubtle), s.Align(s.Center), s.Justify(s.Center)).
				Children(func() {
					iconEl("square-terminal", 26, cAccent)
				})
			ui.Column().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
				ui.Text("没有终端会话").
					Style(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(cText))
				ui.Text("在项目目录中启动 PowerShell、CMD 或 WSL，执行命令并查看带颜色的输出").
					Style(s.FontSize(11.5), s.TextColor(cTextMuted), s.TextAlign(s.Center), s.MaxLines(2))
			})
			ui.Row().Style(s.Gap(8), s.Align(s.Center), s.MarginTop(2)).Children(func() {
				termEmptyAction(true, "play", primary, func() { a.openTerminal(defaultShell()) })
				termEmptyAction(false, "terminal", "CMD", func() { a.openTerminal("cmd") })
			})
			ui.Row().Style(s.Gap(6), s.Align(s.Center), s.MarginTop(2)).Children(func() {
				ui.Text("按").Style(s.FontSize(11), s.TextColor(cTextFaint))
				keyCaps(ui.ShortcutText(ui.Alt, ui.KeyF12))
				ui.Text("显示或隐藏终端面板").Style(s.FontSize(11), s.TextColor(cTextFaint))
			})
		})
}

// termEmptyAction is the icon-bearing button of the empty terminal state.
func termEmptyAction(primary bool, icon, label string, onClick func()) ui.Element {
	bg, hover, press, border, fg := cElev, cHoverStrong, cHoverStrong, cBorder, cText
	if primary {
		bg, hover, press, border, fg = cAccent, cAccentHover, cAccentPress, cAccent, cWhite
	}
	return ui.Box().
		Style(s.Height(30), s.Radius(7), s.PaddingX(12), s.Background(bg),
			s.BorderWidth(1), s.BorderColor(border),
			s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(hover)), s.Pressed(s.Background(press)), uiMotionFast).
		Tooltip(label).
		OnClick(onClick).
		Children(func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				iconEl(icon, 13, fg)
				ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(fg), s.NoWrap(true))
			})
		})
}

// termCopyText trims the terminal grid into clipboard text: trailing spaces
// and the empty rows below the last output line are dropped.
func termCopyText(raw string) string {
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	lines := strings.Split(raw, "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t\r")
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

// copyTerminal puts the visible terminal text on the clipboard.
func (a *App) copyTerminal(id int) {
	text := termCopyText(termTextByID(id))
	if text == "" {
		a.toast("终端没有可复制的内容")
		return
	}
	copyText(text)
	a.toast("已复制终端内容")
}

// clearTerminal wipes the visible terminal grid and returns the cursor home.
func (a *App) clearTerminal(id int) {
	if sess := termSessionByID(id); sess != nil {
		sess.Widget().Feed([]byte("\x1b[2J\x1b[3J\x1b[H"))
	}
}

// termTextByID returns the visible screen text of one session.
func termTextByID(id int) string {
	sess := termSessionByID(id)
	if sess == nil {
		return ""
	}
	return sess.Text()
}
