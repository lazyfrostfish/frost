package appui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"orbit/internal/orbit"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// checkForUpdate queries the manifest at ORBIT_UPDATE_URL and opens the
// update dialog when a newer release exists.
func (a *App) checkForUpdate() {
	if a.updateBusy.Get() {
		return
	}
	url := orbit.DefaultUpdateURL()
	if url == "" {
		a.toast("未配置更新地址（设置环境变量 ORBIT_UPDATE_URL）")
		return
	}
	a.updateBusy.Set(true)
	a.updateStatus.Set("正在检查更新…")
	a.updatePath.Set("")
	v := a.version
	if strings.TrimSpace(v) == "" {
		v = "1.0.0"
	}
	safeGo("appui goroutine", func() {
		info, newer, err := orbit.CheckUpdate(context.Background(), v, url)
		postUI(func() {
			a.updateBusy.Set(false)
			if err != nil {
				a.updateStatus.Set("")
				a.toast("检查更新失败: " + err.Error())
				return
			}
			if !newer {
				a.updateStatus.Set("")
				a.toast("已是最新版本 (" + v + ")")
				return
			}
			a.updateInfo.Set(&info)
			a.updateStatus.Set("发现新版本 " + info.Version)
			a.updateOpen.Set(true)
		})
	})
}

func (a *App) downloadUpdate() {
	info := a.updateInfo.Get()
	if info == nil || a.updateBusy.Get() {
		return
	}
	a.updateBusy.Set(true)
	a.updateStatus.Set("正在下载 " + info.Version + "…")
	exe, err := os.Executable()
	if err != nil {
		a.updateBusy.Set(false)
		a.updateStatus.Set("无法定位当前程序: " + err.Error())
		return
	}
	dir := filepath.Dir(exe)
	safeGo("appui goroutine", func() {
		path, err := orbit.DownloadUpdate(context.Background(), *info, dir, nil)
		if err != nil {
			postUI(func() {
				a.updateBusy.Set(false)
				a.updateStatus.Set("下载失败: " + err.Error())
			})
			return
		}
		ext := filepath.Ext(exe)
		target := exe + ".new" + ext
		if runtime.GOOS != "windows" {
			target = exe
		}
		_ = os.Remove(target)
		if err := os.Rename(path, target); err != nil {
			postUI(func() {
				a.updateBusy.Set(false)
				a.updatePath.Set(path)
				a.updateStatus.Set(fmt.Sprintf("已下载到 %s（替换失败: %v）", path, err))
			})
			return
		}
		if runtime.GOOS != "windows" {
			_ = os.Chmod(target, 0o755)
		}
		postUI(func() {
			a.updateBusy.Set(false)
			a.updatePath.Set(target)
			if runtime.GOOS == "windows" {
				a.updateStatus.Set("已下载到 " + target + "，关闭 Orbit 后替换原程序")
			} else {
				a.updateStatus.Set("已更新到 " + info.Version + "，重启后生效")
			}
		})
	})
}

// updateDialog shows release notes and the download action.
func (a *App) updateDialog() {
	ui.DialogBase(a.updateOpen, func(backdrop, panel ui.Element) {
		dialogPanel(backdrop, panel, 480)
		info := a.updateInfo.Get()
		title := "检查更新"
		subtitle := "从发布的更新清单获取最新版本"
		ui.Dynamic(func() {
			if info != nil {
				title = "发现新版本 " + info.Version
			}
			dialogHeader("refresh-cw", title, subtitle, false)
			ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
				cur := a.version
				if cur == "" {
					cur = "1.0.0"
				}
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Text("当前版本").Style(s.FontSize(12), s.TextColor(cTextMuted))
					ui.Box().Style(s.Height(22), s.PaddingX(8), s.Radius(5), s.Background(cInput), s.Align(s.Center)).Children(func() {
						ui.Text(cur).Style(s.FontSize(11.5), s.Font(fontMono), s.TextColor(cTextSecond))
					})
					ui.Text("→").Style(s.TextColor(cTextFaint))
					ui.Box().Style(s.Height(22), s.PaddingX(8), s.Radius(5), s.Background(cSelected), s.Align(s.Center)).Children(func() {
						ver := "—"
						if info != nil {
							ver = info.Version
						}
						ui.Text(ver).Style(s.FontSize(11.5), s.Font(fontMono), s.TextColor(cAccent))
					})
				})
				if info != nil && strings.TrimSpace(info.Notes) != "" {
					ui.Text("更新说明").Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(cTextMuted))
					ui.Box().
						Style(s.Width(s.Fill), s.Height(120), s.Padding(9), s.Radius(8), s.Background(cInput),
							s.BorderWidth(1), s.BorderColor(cBorder), s.Overflow(s.Clip)).
						Children(func() {
							ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
								ui.Text(info.Notes).Style(s.FontSize(12), s.TextColor(cTextSecond))
							})
						})
				}
				ui.Text(a.updateStatus.Get()).Style(s.FontSize(11.5), s.TextColor(cTextMuted))
				if p := a.updatePath.Get(); p != "" {
					ui.Text(p).Style(s.FontSize(11), s.Font(fontMono), s.TextColor(cTextFaint), s.NoWrap(true), s.Ellipsis("…"))
				}
			})
			dialogFoot(func() {
				buttonSecondary("", "关闭", func() { a.updateOpen.Set(false) })
				ui.Show(func() bool { return info != nil && a.updatePath.Get() == "" }, func() {
					if a.updateBusy.Get() {
						buttonSecondary("", "下载中…", func() {})
					} else {
						buttonPrimary("下载更新", a.downloadUpdate)
					}
				})
			})
		})
	})
}
