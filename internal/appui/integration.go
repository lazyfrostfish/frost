package appui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// settingsIntegrationPage exposes Windows shell integration: the Explorer
// context menu entry, the optional "Open with Orbit" file-type registration
// and the system default-apps page.
func (a *App) settingsIntegrationPage() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
		settingsCard("系统集成",
			integrationActionRow("资源管理器右键菜单",
				"在文件与文件夹的右键菜单中加入「用 Orbit 打开」，使用当前可执行文件注册",
				explorerMenuInstalled(), "启用", "移除",
				func() {
					if err := installExplorerMenu(); err != nil {
						a.errorToast(err)
						return
					}
					a.toast("已添加资源管理器右键菜单")
					a.settingsRefresh.Update(func(v int) int { return v + 1 })
				},
				func() {
					if err := removeExplorerMenu(); err != nil {
						a.errorToast(err)
						return
					}
					a.toast("已移除资源管理器右键菜单")
					a.settingsRefresh.Update(func(v int) int { return v + 1 })
				}),
			integrationActionRow("关联文件类型",
				"把 Orbit 列为常见源码和文本文件的可选打开程序（写入当前用户的 OpenWithProgids，不修改系统默认程序）",
				fileAssociationsInstalled(), "关联", "取消关联",
				func() {
					if err := installFileAssociations(); err != nil {
						a.errorToast(err)
						return
					}
					a.toast("已将 Orbit 添加到常见文件类型的可选程序")
					a.settingsRefresh.Update(func(v int) int { return v + 1 })
				},
				func() {
					if err := removeFileAssociations(); err != nil {
						a.errorToast(err)
						return
					}
					a.toast("已取消 Orbit 的文件类型关联")
					a.settingsRefresh.Update(func(v int) int { return v + 1 })
				}),
			func() ui.Element {
				return ui.Row().
					Style(s.Width(s.Fill), s.PaddingX(14), s.PaddingY(11), s.Gap(14), s.Align(s.Center)).
					Children(func() {
						ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
							ui.Text("默认应用").Style(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(cTextStrong))
							ui.Text("在 Windows 默认应用设置中为 Orbit 选择要打开的文件类型与协议").
								Style(s.FontSize(11.5), s.TextColor(cTextMuted), s.NoWrap(true), s.Ellipsis("…"))
						})
						ui.Button("打开系统设置").OnClick(func() {
							if err := openSystemDefaultApps(); err != nil {
								a.errorToast(err)
								return
							}
						})
					})
			},
		)
		settingsCard("说明",
			settingsRow("注册位置", "所有集成项均写入 HKEY_CURRENT_USER，无需管理员权限；可随时在这里一键移除或恢复。", nil),
		)
	})
}

// integrationActionRow renders one integration line with a state badge and a
// toggle button.
func integrationActionRow(title, desc string, enabled bool, enableLabel, disableLabel string, onEnable, onDisable func()) func() ui.Element {
	return func() ui.Element {
		status := "未启用"
		statusColor := cTextMuted
		btnLabel := enableLabel
		action := onEnable
		if enabled {
			status = "已启用"
			statusColor = cSuccess
			btnLabel = disableLabel
			action = onDisable
		}
		return ui.Row().
			Style(s.Width(s.Fill), s.PaddingX(14), s.PaddingY(11), s.Gap(14), s.Align(s.Center)).
			Children(func() {
				ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
					ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(cTextStrong))
					ui.Text(desc).Style(s.FontSize(11.5), s.TextColor(cTextMuted), s.NoWrap(true), s.Ellipsis("…"))
				})
				ui.Text(status).Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(statusColor))
				ui.Button(btnLabel).OnClick(action)
			})
	}
}

// _ keeps fmt imported if future integration actions report formatted errors.
var _ = fmt.Sprintf
