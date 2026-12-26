package appui

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"orbit/internal/lang"
	"orbit/internal/orbit"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The language-service panel keeps its state at package level: the App
// struct belongs to app.go, and this file may not add fields to it. The
// signals are made before any window builds, so they live for the whole
// app.
var (
	lspOpen    = ui.NewSignal(false)
	lspServers = sliceSignal([]orbit.LangServerInfo{})
	lspBusy    = ui.NewSignal(false)

	lspMu        sync.Mutex // serializes start/stop/restart actions
	lspLoadedFor string     // project root the chip last refreshed for
)

// lspReload queries the service for the servers' status, in the
// background, and updates the chip and the panel.
func (a *App) lspReload() {
	safeGo("appui goroutine", func() {
		list := a.svc.LSPList()
		postUI(func() { lspServers.Set(list) })
	})
}

// lspRefreshSoon re-reads the server list after a short delay: servers
// transition starting -> running asynchronously, so one snapshot right
// after a start is not enough.
func (a *App) lspRefreshSoon(delay time.Duration) {
	time.AfterFunc(delay, func() { a.lspReload() })
}

// lspLazy refreshes the servers' status once per project: the chip calls
// it as it renders, so the first view of the status bar fills it in.
func (a *App) lspLazy() {
	root := ""
	if p := a.project.Get(); p != nil {
		root = p.Root
	}
	lspMu.Lock()
	defer lspMu.Unlock()
	if root == lspLoadedFor {
		return
	}
	lspLoadedFor = root
	a.lspReload()
}

// lspChip is the language-service widget of the status bar: a dot in the
// server's color and its name, opening the panel above it.
func (a *App) lspChip() {
	a.lspLazy()
	el := ui.Row().
		Style(s.Height(22), s.Radius(5), s.PaddingX(5), s.Gap(5), s.Align(s.Center), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(cHover)), uiMotion).
		Tooltip("语言服务").
		OnClick(func() {
			next := !lspOpen.Peek()
			if next {
				a.lspReload()
			}
			lspOpen.Set(next)
		})
	el.Children(func() {
		ui.Box().Style(s.Width(7), s.Height(7), s.Radius(4),
			s.Dynamic(func() s.Attr {
				c, _ := a.lspSummary()
				return s.Background(c)
			}))
		ui.Text(func() string {
			_, name := a.lspSummary()
			return name
		}).Style(s.FontSize(11.5), s.TextColor(cTextSecond))
	})
	ui.Popover(el, lspOpen, a.lspPanelBody, ui.Placement{Side: ui.SideTop, Align: s.End, Offset: 6})
}

// lspSummary reduces the servers' status to the chip's dot color and
// label.
func (a *App) lspSummary() (s.Color, string) {
	if a.project.Peek() == nil {
		return cTextFaint, "语言服务"
	}
	list := lspServers.Get()
	pick := func(info orbit.LangServerInfo) (s.Color, string) {
		name := info.Name
		if name == "" {
			name = lspDisplayName(info.Language)
		}
		return lspStateColor(info.State), name
	}
	// Prefer the server that owns the file currently in front, so a Python
	// tab shows pyright even when gopls is still alive from a Go tab.
	if t := a.activeTabR(); t != nil {
		if key := lspLangKey(t.lang); key != "" {
			for _, info := range list {
				if info.Language == key {
					return pick(info)
				}
			}
		}
	}
	for _, info := range list {
		if info.State == "running" || info.State == "starting" {
			return pick(info)
		}
	}
	for _, info := range list {
		if info.State == "error" {
			return pick(info)
		}
	}
	if len(list) > 0 {
		return pick(list[0])
	}
	return cTextFaint, "语言服务"
}

// lspDisplayName is the user-facing language label of a server row.
func lspDisplayName(langName string) string {
	if langName == "" {
		return "语言服务"
	}
	return lang.Label(langName)
}

// lspRunningCount counts running or starting servers.
func lspRunningCount(list []orbit.LangServerInfo) int {
	n := 0
	for _, info := range list {
		if info.State == "running" || info.State == "starting" {
			n++
		}
	}
	return n
}

// lspPanelBody is the panel the chip opens: one row per server, with its
// state and a restart button, as the IDE's language-service widget.
// lspRunningBadgeText is the running-count pill label of the panel header.
func lspRunningBadgeText(n int) string {
	return fmt.Sprintf("%d 运行中", n)
}

func (a *App) lspPanelBody(panel ui.Element) {
	// 380 DIPs is the default width; in a narrow window the panel shrinks to
	// leave a margin instead of running past the window's edge.
	panel.Style(s.Width(380), s.MaxWidth(s.Percent(94)), s.Background(cPopup), s.BorderWidth(1), s.BorderColor(cBorder),
		s.Radius(10), s.Padding(10), s.Gap(8), s.Shadow(popupShadow))

	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Text("语言服务").Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(cTextStrong), s.NoWrap(true), s.Shrink(0))
		ui.Show(func() bool { return lspRunningCount(lspServers.Get()) > 0 }, func() {
			ui.Row().Style(s.Height(18), s.PaddingX(6), s.Radius(9), s.Gap(4), s.Align(s.Center),
				s.Background(s.RGBA(87, 170, 90, 0.14))).Children(func() {
				ui.Box().Style(s.Width(5), s.Height(5), s.Radius(3), s.Background(cSuccess))
				ui.Text(func() string { return lspRunningBadgeText(lspRunningCount(lspServers.Get())) }).
					Style(s.FontSize(10), s.FontWeight(s.Medium), s.TextColor(cSuccess))
			})
		})
		ui.Spacer().Style(s.Grow(1))
		lspIconBtn("refresh-cw", "刷新", func() { a.lspReload() })
	})
	ui.Text(func() string {
		if a.project.Get() == nil {
			return "打开项目后可用"
		}
		return "打开代码文件时自动启动对应语言服务"
	}).Style(s.FontSize(11), s.TextColor(cTextMuted), s.Width(s.Fill), s.NoWrap(true), s.Ellipsis("…"))

	ui.Dynamic(func() {
		list := lspServers.Get()
		if len(list) == 0 {
			return
		}
		curLang := ""
		if t := a.activeTabR(); t != nil {
			curLang = lspLangKey(t.lang)
		}
		var current, others []orbit.LangServerInfo
		for _, info := range list {
			if curLang != "" && info.Language == curLang {
				current = append(current, info)
			} else {
				others = append(others, info)
			}
		}
		ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(340)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
				if len(current) > 0 {
					ui.Text("在当前文件中运行").Style(s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(cTextFaint), s.PaddingLeft(2), s.PaddingTop(2))
					for _, info := range current {
						a.lspRow(info)
					}
				}
				if len(others) > 0 {
					ui.Text("在其他文件中运行").Style(s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(cTextFaint),
						s.PaddingLeft(2), s.PaddingTop(6))
					for _, info := range others {
						a.lspRow(info)
					}
				}
			})
		})
	})

	ui.Show(func() bool { return len(lspServers.Get()) == 0 }, func() {
		ui.Column().Style(s.Gap(10), s.Align(s.Center), s.PaddingY(14), s.Width(s.Fill)).Children(func() {
			ui.Text("没有运行中的语言服务器").Style(s.FontSize(12), s.TextColor(cTextSecond), s.NoWrap(true), s.Ellipsis("…"))
			ui.Text("打开代码文件时会自动启动对应语言服务，或在设置中安装语言服务器").
				Style(s.FontSize(11), s.TextColor(cTextMuted), s.Width(s.Fill), s.TextAlign(s.Center), s.MaxLines(2), s.Ellipsis("…"))
			primaryButton("打开语言服务设置", func() {
				lspOpen.Set(false)
				a.openSettings("servers")
			})
		})
	})
}

// lspRow is one server of the panel: its dot, name, state and buttons.
func (a *App) lspRow(info orbit.LangServerInfo) {
	ui.Row().
		Style(s.Width(s.Fill), s.MinWidth(0), s.Height(40), s.Radius(7), s.PaddingX(8), s.Gap(8), s.Align(s.Center),
			s.Background(cIsland)).
		Children(func() {
			ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Shrink(0), s.Background(lspStateColor(info.State)))
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
					name := info.Name
					if name == "" {
						name = lspDisplayName(info.Language)
					}
					ui.Text(name).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(cText),
						s.NoWrap(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0), s.Shrink(1)).
						Tooltip(name)
					if v := strings.TrimSpace(info.Version); v != "" {
						ui.Text(v).Style(s.FontSize(10.5), s.TextColor(cTextMuted), s.NoWrap(true),
							s.Ellipsis("…"), s.Shrink(0), s.MaxWidth(72)).Tooltip(v)
					}
				})
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(5), s.Align(s.Center)).Children(func() {
					ui.Text(lspStateLabel(info.State)).Style(s.FontSize(11), s.TextColor(cTextSecond), s.NoWrap(true), s.Shrink(0))
					ui.Text("· "+lspDisplayName(info.Language)).
						Style(s.FontSize(11), s.TextColor(cTextFaint), s.NoWrap(true), s.Ellipsis("…"),
							s.Grow(1), s.MinWidth(0), s.Shrink(1))
					ui.Show(func() bool { return info.State == "error" && info.Error != "" }, func() {
						ui.Text(info.Error).
							Style(s.FontSize(11), s.TextColor(cDanger), s.NoWrap(true), s.Ellipsis("…"),
								s.Grow(1), s.MinWidth(0), s.Shrink(1)).
							Tooltip(info.Error)
					})
				})
			})
			ui.Show(func() bool { return info.State == "running" || info.State == "starting" }, func() {
				lspIconBtn("square", "停止", func() { a.lspServe(info.Language, false) }).
					Disabled(func() bool { return lspBusy.Get() })
				lspIconBtn("refresh-cw", "重启", func() { a.lspServe(info.Language, true) }).
					Disabled(func() bool { return lspBusy.Get() })
			})
			ui.Show(func() bool { return info.State == "stopped" || info.State == "error" || info.State == "" }, func() {
				ui.Row().
					Style(s.Gap(4), s.Padding(0, 8), s.Height(24), s.Radius(5), s.Align(s.Center), s.Shrink(0),
						s.Background(cHover), s.Cursor(s.CursorPointer),
						s.Hover(s.Background(cHoverStrong)),
						s.Disabled(s.Opacity(0.45), s.Cursor(s.CursorDefault))).
					Disabled(func() bool { return lspBusy.Get() }).
					OnClick(func() {
						if !lspBusy.Get() {
							a.lspServe(info.Language, true)
						}
					}).
					Children(func() {
						iconEl("play", 11, cTextSecond)
						ui.Text("启动").Style(s.FontSize(11), s.TextColor(cTextSecond), s.NoWrap(true))
					})
			})
			lspIconBtn("settings", "语言服务设置", func() { a.openSettings("servers") })
		})
}

// lspServe stops the server of lang and starts it again, in the
// background, as start says; the panel's buttons show busy meanwhile.
func (a *App) lspServe(lang string, start bool) {
	lspMu.Lock()
	if lspBusy.Peek() {
		lspMu.Unlock()
		return
	}
	lspBusy.Set(true)
	lspMu.Unlock()
	safeGo("appui goroutine", func() {
		ctx := context.Background()
		if start {
			_, _ = a.svc.LSPStop(ctx, lang)
			info, err := a.svc.LSPStart(ctx, lang)
			if err != nil {
				a.notifyError(err)
			} else if info.Error != "" {
				a.notifyToast("启动失败: " + info.Error)
			}
			// The server reports starting first: look again once it settles.
			time.AfterFunc(4*time.Second, func() {
				list := a.svc.LSPList()
				postUI(func() { lspServers.Set(list) })
			})
		} else {
			if _, err := a.svc.LSPStop(ctx, lang); err != nil {
				a.notifyError(err)
			}
		}
		list := a.svc.LSPList()
		postUI(func() {
			lspServers.Set(list)
			lspBusy.Set(false)
		})
	})
}

// lspIconBtn is a small flat icon button of the panel's rows.
func lspIconBtn(icon, tooltip string, onClick func()) ui.Element {
	return iconButtonBase(tooltip, 24, 24, radiusXS, onClick, func() {
		iconEl(icon, 14, cTextSecond)
	})
}

// lspStateColor is the dot's color of a server state.
func lspStateColor(state string) s.Color {
	switch state {
	case "running":
		return cSuccess
	case "starting":
		return cWarning
	case "error":
		return cDanger
	default:
		return cTextFaint
	}
}

// lspStateLabel is the state's text of a server row.
func lspStateLabel(state string) string {
	switch state {
	case "running":
		return "运行中"
	case "starting":
		return "启动中"
	case "error":
		return "错误"
	default:
		return "已停止"
	}
}
