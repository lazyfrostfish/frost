package appui

import (
	"strings"

	"orbit/internal/orbit"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// openRemoteDialog refreshes the detected WSL distributions and SSH hosts,
// then shows the remote session dialog.
func (a *App) openRemoteDialog() {
	a.remoteInput.Set("")
	a.remoteWSL.Set(orbit.WSLDistros())
	hosts := orbit.SSHConfigHosts()
	names := make([]string, 0, len(hosts))
	for _, h := range hosts {
		names = append(names, h.Name)
	}
	a.remoteSSH.Set(names)
	a.remoteOpen.Set(true)
}

func (a *App) remoteDialog() {
	ui.DialogBase(a.remoteOpen, func(backdrop, panel ui.Element) {
		dialogPanel(backdrop, panel, 460)
		dialogHeader("terminal", "新建远程会话", "连接 WSL 发行版或 SSH 主机，在终端标签中打开", false)
		ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			wsl := a.remoteWSL.Get()
			ui.Text("WSL").Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(cTextMuted))
			if len(wsl) == 0 {
				ui.Text("未检测到 WSL 发行版（非 Windows 或尚未安装）").
					Style(s.FontSize(11.5), s.TextColor(cTextFaint))
			} else {
				ui.Row().Style(s.Gap(6)).Children(func() {
					for _, distro := range wsl {
						distro := distro
						ui.Box().
							Style(s.Height(28), s.PaddingX(10), s.Radius(7), s.Background(cElev),
								s.BorderWidth(1), s.BorderColor(cBorder), s.Align(s.Center), s.Justify(s.Center),
								s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), uiMotion).
							OnClick(func() {
								a.openTerminal("wsl:" + distro)
								a.remoteOpen.Set(false)
							}).
							Children(func() {
								ui.Text(distro).Style(s.FontSize(12), s.TextColor(cText))
							})
					}
				})
			}
			ssh := a.remoteSSH.Get()
			ui.Text("SSH 主机（来自 ~/.ssh/config）").Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(cTextMuted))
			if len(ssh) == 0 {
				ui.Text("没有配置 SSH 主机，可在下方手动输入 user@host").
					Style(s.FontSize(11.5), s.TextColor(cTextFaint))
			} else {
				ui.Row().Style(s.Gap(6)).Children(func() {
					for _, host := range ssh {
						host := host
						ui.Box().
							Style(s.Height(28), s.PaddingX(10), s.Radius(7), s.Background(cElev),
								s.BorderWidth(1), s.BorderColor(cBorder), s.Align(s.Center), s.Justify(s.Center),
								s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), uiMotion).
							OnClick(func() {
								a.openTerminal("ssh:" + host)
								a.remoteOpen.Set(false)
							}).
							Children(func() {
								ui.Text(host).Style(s.FontSize(12), s.TextColor(cText))
							})
					}
				})
			}
			ui.Text("手动连接").Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(cTextMuted))
			dialogFieldField(a.remoteInput, "user@host 或 ssh 别名", func() {
				v := strings.TrimSpace(a.remoteInput.Peek())
				if v == "" {
					return
				}
				a.openTerminal("ssh:" + v)
				a.remoteOpen.Set(false)
			})
		})
		dialogFoot(func() {
			buttonSecondary("", "关闭", func() { a.remoteOpen.Set(false) })
			buttonPrimary("连接", func() {
				v := strings.TrimSpace(a.remoteInput.Peek())
				if v == "" {
					a.toast("请输入 user@host")
					return
				}
				a.openTerminal("ssh:" + v)
				a.remoteOpen.Set(false)
			})
		})
	})
}
