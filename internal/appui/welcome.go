package appui

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"orbit/internal/orbit"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	welcomePageProjects  = "projects"
	welcomePageCustomize = "customize"
	welcomePageServers   = "servers"
	welcomePagePlugins   = "plugins"
)

var featuredThemes = []string{
	"islands-dark",
	"islands-light",
	"one-dark-pro",
	"github-dark",
	"github-light",
	"vscode",
	"github-dark-dimmed",
	"solarized-dark",
}

// welcome is the window before a folder is open: the brand, the nav of
// the welcome page and the recent projects.
func (a *App) welcome() {
	ui.Column().
		Style(s.Width(s.Fill), s.Height(s.Fill),
			s.Dynamic(func() s.Attr {
				if setBackgroundImage.Get() != "" {
					return s.Background(s.Transparent)
				}
				return s.Background(cFrame)
			})).
		Children(func() {
			a.welcomeHeader()

			ui.Row().
				Style(s.Grow(1), s.Width(s.Fill), s.PaddingLeft(10), s.PaddingRight(10), s.PaddingBottom(10), s.Gap(4)).
				Children(func() {
					a.welcomeSidebar()
					ui.Box().
						Style(s.Grow(1), s.Height(s.Fill), s.Background(cIsland), s.Radius(14),
							s.BorderWidth(1), s.BorderColor(cBorderSubtle), s.Overflow(s.Clip)).
						Children(func() {
							ui.Dynamic(func() {
								switch a.page.Get() {
								case welcomePageCustomize:
									a.customizePage()
								case welcomePageServers:
									a.welcomeServersPage()
								case welcomePagePlugins:
									a.welcomePluginsPage()
								default:
									a.projectsPage()
								}
							})
						})
				})
		})
}

// welcomeHeader is the draggable title bar of the welcome window.
func (a *App) welcomeHeader() {
	ui.Row().
		DragWindow().
		Style(s.Height(46), s.Width(s.Fill), s.PaddingLeft(16), s.PaddingRight(4), s.Align(s.Center)).
		Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				imageEl("orbit-app", 21)
				ui.Text("Orbit").
					Style(s.FontSize(14.5), s.FontWeight(s.Semibold), s.TextColor(cTextStrong), s.LetterSpacing(-0.2))
				ui.Box().
					Style(s.Height(18), s.PaddingX(6), s.Radius(5), s.Background(cElev),
						s.BorderWidth(1), s.BorderColor(cBorderSubtle), s.Align(s.Center), s.Justify(s.Center)).
					Children(func() {
						ui.Text(fmt.Sprintf("v%s", a.version)).
							Style(s.FontSize(10), s.TextColor(cTextFaint), s.Font(fontMono))
					})
			})
			ui.Spacer().Style(s.Grow(1))
			a.windowControls()
		})
}

// welcomeSidebar is the nav column of the welcome page.
func (a *App) welcomeSidebar() {
	ui.Column().
		Style(s.Width(214), s.Height(s.Fill), s.PaddingTop(30), s.PaddingLeft(10), s.PaddingRight(10), s.PaddingBottom(8), s.Gap(3)).
		Children(func() {
			ui.Text(tr("工作区", "Workspace")).
				Style(s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(cTextFaint),
					s.LetterSpacing(0.8), s.PaddingLeft(10), s.MarginBottom(6))
			welcomeNav("folder", tr("项目", "Projects"),
				func() bool { return a.page.Get() == welcomePageProjects },
				func() { a.page.Set(welcomePageProjects) })
			welcomeNav("settings", tr("自定义", "Customize"),
				func() bool { return a.page.Get() == welcomePageCustomize },
				func() { a.page.Set(welcomePageCustomize) })
			ui.Text(tr("服务与扩展", "Services & Extensions")).
				Style(s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(cTextFaint),
					s.LetterSpacing(0.8), s.PaddingLeft(10), s.MarginTop(10), s.MarginBottom(6))
			welcomeNav("braces", tr("语言服务", "Language Servers"),
				func() bool { return a.page.Get() == welcomePageServers },
				func() { a.page.Set(welcomePageServers) })
			welcomeNav("package", tr("插件", "Plugins"),
				func() bool { return a.page.Get() == welcomePagePlugins },
				func() { a.page.Set(welcomePagePlugins) })
			ui.Spacer().Style(s.Grow(1))
			ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(cBorderSubtle), s.MarginBottom(6))
			welcomeNav("info", tr("关于 Orbit", "About Orbit"), func() bool { return false }, func() {
				ui.Current().Toast("Orbit " + a.version)
			})
		})
}

func welcomeNav(icon, label string, active func() bool, onClick func()) {
	ui.Row().
		Role(ui.RoleTab).Label(label).AccessSelected(active).
		Focusable().FocusRing(false).
		OnKey(func(k ui.KeyEvent) bool {
			if (k.Key == ui.KeyEnter || k.Key == ui.KeySpace) && k.Mods == 0 {
				onClick()
				return true
			}
			return false
		}).
		Style(s.Height(36), s.Width(s.Fill), s.Radius(9), s.PaddingX(10), s.Gap(9), s.Align(s.Center),
			s.Cursor(s.CursorPointer), s.BorderWidth(1), s.BorderStyle(s.Solid),
			s.Dynamic(func() s.Attr {
				if active() {
					return s.Background(cElev)
				}
				return s.Background(s.Transparent)
			}),
			s.Dynamic(func() s.Attr {
				if active() {
					return s.BorderColor(cBorderSubtle)
				}
				return s.BorderColor(s.Transparent)
			}),
			s.Hover(s.Background(cHover)), uiMotion).
		OnClick(onClick).
		Children(func() {
			iconElDyn(icon, 16, func() s.Color {
				if active() {
					return cAccent
				}
				return cTextMuted
			})
			ui.Text(label).
				Style(s.FontSize(12.5),
					s.Dynamic(func() s.Attr {
						if active() {
							return s.FontWeight(s.Medium)
						}
						return s.FontWeight(s.Regular)
					}),
					s.Dynamic(func() s.Attr {
						if active() {
							return s.TextColor(cTextStrong)
						}
						return s.TextColor(cTextSecond)
					}))
		})
}

// projectsPage lists the recent projects and how to open a new one.
func (a *App) projectsPage() {
	ui.ScrollView().
		Style(s.Width(s.Fill), s.Height(s.Fill), s.PaddingLeft(38), s.PaddingRight(38), s.PaddingTop(30), s.PaddingBottom(30)).
		Children(func() {
			ui.Column().
				Style(s.Width(s.Fill), s.MaxWidth(980), s.AlignSelf(s.Center), s.Gap(0)).
				Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
						ui.Column().Style(s.Gap(5), s.Grow(1)).Children(func() {
							ui.Text(tr("欢迎使用 Orbit", "Welcome to Orbit")).
								Style(s.FontSize(25), s.FontWeight(s.Bold), s.TextColor(cTextStrong), s.LetterSpacing(-0.5))
							ui.Text(tr("一个快速、专注的 Go 与 Rust 原生 IDE。打开文件夹开始，或接着上次的项目。",
								"A fast, focused native IDE for Go, Rust and 109 languages. Open a folder or continue a recent project.")).
								Style(s.FontSize(12.5), s.TextColor(cTextMuted))
						})
					})

					ui.Box().Style(s.Height(20))
					a.heroCard()
					ui.Box().Style(s.Height(26))

					ui.Row().Style(s.Width(s.Fill), s.Gap(26), s.Align(s.Start)).Children(func() {
						ui.Column().Style(s.Grow(1), s.Gap(0)).Children(func() {
							a.recentSection()
						})
						ui.Column().Style(s.Width(262), s.Shrink(0), s.Gap(14)).Children(func() {
							a.quickStartCard()
							a.featuresCard()
						})
					})
				})
		})
}

// heroCard is the dark gradient banner of the projects page.
func (a *App) heroCard() {
	ui.Row().
		Style(s.Width(s.Fill), s.Height(238), s.Radius(18), s.Overflow(s.Clip),
			s.PaddingLeft(34), s.PaddingRight(34), s.PaddingTop(26), s.PaddingBottom(26),
			s.Gap(18), s.Align(s.Center), s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.12)),
			ui.GradientFill(&heroGradient),
			s.Shadow(s.BoxShadow{X: 0, Y: 12, Blur: 32, Spread: -8, Color: s.RGBA(10, 18, 50, 0.55)})).
		Children(func() {
			// ambient glows
			ui.Box().
				Style(s.Position(s.Absolute), s.Width(430), s.Height(430), s.Right(-110), s.Top(-150),
					ui.GradientFill(&heroGlowViolet)).
				Children(func() {})
			ui.Box().
				Style(s.Position(s.Absolute), s.Width(340), s.Height(340), s.Right(150), s.Bottom(-200),
					ui.GradientFill(&heroGlowCyan)).
				Children(func() {})
			// dotted grid accent (subtle)
			ui.Box().
				Style(s.Position(s.Absolute), s.Width(210), s.Height(120), s.Left(0), s.Bottom(0), s.Opacity(0.16),
					ui.GradientFill(&heroGlowCyan)).
				Children(func() {})

			// left: copy and actions
			ui.Column().
				Style(s.Grow(1), s.MinWidth(0), s.Gap(0), s.Justify(s.Center)).
				Children(func() {
					ui.Row().
						Style(s.Height(24), s.PaddingX(9), s.Radius(999), s.Gap(6), s.Align(s.Center),
							s.Background(s.RGBA(255, 255, 255, 0.10)), s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.16)),
							s.AlignSelf(s.Start)).
						Children(func() {
							iconEl("sparkles", 11, s.RGBA(255, 255, 255, 0.85))
							ui.Text("GO 原生 · 现代 IDE").
								Style(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(heroTextColor), s.LetterSpacing(0.7))
						})
					ui.Box().Style(s.Height(12))
					ui.Text("打开文件夹，即刻开始").
						Style(s.FontSize(29), s.FontWeight(s.Bold), s.TextColor(heroTitleColor), s.LetterSpacing(-0.7))
					ui.Box().Style(s.Height(9))
					ui.Text("原生渲染带来的轻快体验，内置 LSP、Git 与终端，\n让注意力回到代码本身。").
						Style(s.FontSize(12.5), s.TextColor(heroTextColor), s.LineHeight(1.7), s.MaxWidth(390))
					ui.Box().Style(s.Height(20))
					ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
						heroAction("folder-plus", "新建项目", true, func() {
							a.createProjectIntent()
						})
						heroAction("folder-open", "打开文件夹", false, a.pickProject)
					})
				})

			// right: orbital illustration
			a.heroIllustration()
		})
}

// heroIllustration paints the planet, orbit ring and mini editor window.
func (a *App) heroIllustration() {
	ui.Box().
		Style(s.Width(300), s.Height(s.Fill), s.Shrink(0), s.Width(300)).
		Children(func() {
			// halo
			ui.Box().
				Style(s.Position(s.Absolute), s.Width(200), s.Height(200), s.Right(-20), s.Top(0),
					ui.GradientFill(&planetHaloGradient)).
				Children(func() {})
			// orbit ring (behind planet)
			ui.Box().
				Style(s.Position(s.Absolute), s.Width(174), s.Height(52), s.Right(46), s.Top(66),
					s.Radius(999), s.BorderWidth(1.5), s.BorderColor(s.RGBA(255, 255, 255, 0.14)),
					s.Rotate(-20)).
				Children(func() {})
			// planet
			ui.Box().
				Style(s.Position(s.Absolute), s.Width(80), s.Height(80), s.Right(94), s.Top(54),
					s.Radius(40), ui.GradientFill(&planetGradient),
					s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 26, Spread: -4, Color: s.RGBA(30, 60, 190, 0.65)})).
				Children(func() {})
			// ring in front
			ui.Box().
				Style(s.Position(s.Absolute), s.Width(174), s.Height(52), s.Right(46), s.Top(66),
					s.Radius(999), s.BorderWidth(1.5), s.BorderColor(s.RGBA(255, 255, 255, 0.30)),
					s.Rotate(-20), s.Overflow(s.Clip)).
				Children(func() {})
			// satellite
			ui.Box().
				Style(s.Position(s.Absolute), s.Width(12), s.Height(12), s.Right(40), s.Top(52),
					s.Radius(6), s.Background(s.Hex("#7DD3FC")),
					s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 14, Spread: 2, Color: s.RGBA(125, 211, 252, 0.9)})).
				Children(func() {})
			// twinkles
			ui.Box().Style(s.Position(s.Absolute), s.Width(5), s.Height(5), s.Radius(3),
				s.Right(34), s.Top(150), s.Background(s.RGBA(255, 255, 255, 0.55))).Children(func() {})
			ui.Box().Style(s.Position(s.Absolute), s.Width(3), s.Height(3), s.Radius(2),
				s.Right(234), s.Top(24), s.Background(s.RGBA(255, 255, 255, 0.45))).Children(func() {})
			// mini editor window
			ui.Column().
				Style(s.Position(s.Absolute), s.Width(196), s.Height(106), s.Right(6), s.Bottom(4),
					s.Radius(12), s.Background(s.RGBA(10, 14, 30, 0.66)),
					s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.16)),
					s.PaddingTop(10), s.PaddingLeft(12), s.PaddingRight(12), s.PaddingBottom(10),
					s.Shadow(s.BoxShadow{X: 0, Y: 12, Blur: 28, Spread: -6, Color: s.RGBA(0, 0, 0, 0.5)})).
				Children(func() {
					ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
						for _, col := range []s.Color{s.Hex("#FB7185"), s.Hex("#FBBF24"), s.Hex("#34D399")} {
							ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(col)).Children(func() {})
						}
						ui.Spacer().Style(s.Grow(1))
						ui.Text("main.go").Style(s.FontSize(9), s.TextColor(s.RGBA(255, 255, 255, 0.52)), s.Font(fontMono))
					})
					ui.Box().Style(s.Height(9))
					codeLine := func(segs ...any) {
						ui.Row().Style(s.Gap(4), s.Height(16), s.Align(s.Center)).Children(func() {
							for i := 0; i < len(segs); i += 2 {
								ui.Text(segs[i].(string)).
									Style(s.FontSize(9), s.Font(fontMono), s.TextColor(segs[i+1].(s.Color)))
							}
						})
					}
					codeLine("func", s.Hex("#C4B5FD"), "main()", s.Hex("#93C5FD"), "{", s.Hex("#E2E8F0"))
					ui.Row().Style(s.Gap(4), s.Height(16), s.Align(s.Center), s.PaddingLeft(12)).Children(func() {
						ui.Text("fmt.").Style(s.FontSize(9), s.Font(fontMono), s.TextColor(s.Hex("#E2E8F0")))
						ui.Text("Println").Style(s.FontSize(9), s.Font(fontMono), s.TextColor(s.Hex("#93C5FD")))
						ui.Text("(\"Hello\")").Style(s.FontSize(9), s.Font(fontMono), s.TextColor(s.Hex("#86EFAC")))
					})
					codeLine("}", s.Hex("#E2E8F0"))
					ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
						ui.Box().Style(s.Width(42), s.Height(4), s.Radius(2), s.Background(s.RGBA(255, 255, 255, 0.16))).Children(func() {})
						ui.Box().Style(s.Width(26), s.Height(4), s.Radius(2), s.Background(s.RGBA(255, 255, 255, 0.10))).Children(func() {})
					})
				})
		})
}

// heroAction is a pill button that lives on the dark hero gradient.
func heroAction(icon, label string, primary bool, onClick func()) ui.Element {
	el := ui.Box().
		Style(s.Height(38), s.PaddingX(17), s.Radius(9), s.Align(s.Center), s.Justify(s.Center),
			s.Cursor(s.CursorPointer), motionFast).
		OnClick(onClick)
	if primary {
		el.Style(ui.GradientFill(&primaryGradient),
			s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 16, Spread: -2, Color: s.RGBA(76, 110, 255, 0.55)}),
			s.Hover(s.Opacity(0.92)), s.Pressed(s.Opacity(0.84)))
	} else {
		el.Style(s.Background(s.RGBA(255, 255, 255, 0.10)), s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.20)),
			s.Hover(s.Background(s.RGBA(255, 255, 255, 0.17))), s.Pressed(s.Background(s.RGBA(255, 255, 255, 0.13))))
	}
	return el.Children(func() {
		ui.Row().Style(s.Gap(7), s.Align(s.Center)).Children(func() {
			iconEl(icon, 14, heroTitleColor)
			ui.Text(label).Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(heroTitleColor))
		})
	})
}

// createProjectIntent opens the new-project dialog with fresh fields.
func (a *App) createProjectIntent() {
	a.openNewProjectDialog()
}

// recentSection is the heading, search and list of recent projects.
func (a *App) recentSection() {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(9)).Children(func() {
		ui.Text("最近的项目").
			Style(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(cTextStrong), s.LetterSpacing(-0.1))
		ui.Show(func() bool { return len(a.recent.Get()) > 0 }, func() {
			ui.Box().
				Style(s.Height(19), s.PaddingX(6), s.Radius(5), s.Background(cElev),
					s.Align(s.Center), s.Justify(s.Center)).
				Children(func() {
					ui.Text(func() string { return fmt.Sprintf("%d", len(a.recent.Get())) }).
						Style(s.FontSize(10), s.FontWeight(s.Medium), s.TextColor(cTextSecond))
				})
		})
		ui.Spacer().Style(s.Grow(1))
		a.recentSearchField()
		ui.Show(func() bool { return len(a.recent.Get()) > 0 }, func() {
			ui.Box().
				Style(s.Height(30), s.PaddingX(8), s.Radius(7), s.Align(s.Center), s.Justify(s.Center),
					s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), motionFast).
				Tooltip("清空最近项目列表").
				OnClick(func() {
					a.svc.ClearRecent()
					a.recent.Set(nil)
				}).
				Children(func() {
					ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
						iconEl("trash-2", 12, cTextMuted)
						ui.Text("清理列表").Style(s.FontSize(11.5), s.TextColor(cTextMuted))
					})
				})
		})
	})
	ui.Box().Style(s.Height(11))

	ui.Show(func() bool { return len(a.recent.Get()) == 0 }, func() {
		emptyRecent()
	})
	ui.Show(func() bool { return len(a.recent.Get()) > 0 && len(a.filteredRecent()) == 0 }, func() {
		ui.Column().
			Style(s.Width(s.Fill), s.Height(120), s.Align(s.Center), s.Justify(s.Center), s.Gap(6),
				s.Background(cFrame), s.BorderWidth(1), s.BorderColor(cBorderSubtle), s.Radius(12)).
			Children(func() {
				iconEl("search", 20, cTextFaint)
				ui.Text("没有匹配的项目").Style(s.FontSize(12.5), s.TextColor(cTextMuted))
				ui.Text("换个关键词试试").Style(s.FontSize(11), s.TextColor(cTextFaint))
			})
	})
	ui.For(func() []orbit.Recent {
		a.recentQuery.Get()
		a.recent.Get()
		return a.filteredRecent()
	}, func(r orbit.Recent) string { return r.Path }, func(r orbit.Recent) {
		a.recentRow(r)
	})
	ui.Box().Style(s.Height(6))
}

func (a *App) filteredRecent() []orbit.Recent {
	q := strings.ToLower(strings.TrimSpace(a.recentQuery.Get()))
	list := a.recent.Get()
	if q == "" {
		return list
	}
	out := make([]orbit.Recent, 0, len(list))
	for _, r := range list {
		name := r.Name
		if name == "" {
			name = filepath.Base(r.Path)
		}
		if strings.Contains(strings.ToLower(name), q) || strings.Contains(strings.ToLower(r.Path), q) {
			out = append(out, r)
		}
	}
	return out
}

func (a *App) recentSearchField() ui.Element {
	return ui.Row().
		Style(s.Width(188), s.Height(31), s.PaddingLeft(8), s.PaddingRight(6), s.Radius(8),
			s.Background(cInput), s.BorderWidth(1), s.BorderColor(cBorder),
			s.Gap(6), s.Align(s.Center), s.Hover(s.BorderColor(cBorderStrong))).
		Children(func() {
			iconEl("search", 12, cTextFaint)
			ui.TextInputBase(a.recentQuery).
				Placeholder("搜索项目").
				Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Height(20), s.Padding(0),
					s.FontSize(11.5), s.TextColor(cText), s.Background(s.Transparent), s.BorderWidth(0))
			ui.Show(func() bool { return a.recentQuery.Get() != "" }, func() {
				ui.Box().
					Style(s.Width(18), s.Height(18), s.Radius(4), s.Align(s.Center), s.Justify(s.Center),
						s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover))).
					OnClick(func() { a.recentQuery.Set("") }).
					Children(func() { iconEl("x", 11, cTextMuted) })
			})
		})
}

func emptyRecent() {
	ui.Column().
		Style(s.Width(s.Fill), s.Height(168), s.Align(s.Center), s.Justify(s.Center), s.Gap(5),
			s.Background(cFrame), s.Radius(12), s.BorderWidth(1), s.BorderColor(cBorderSubtle)).
		Children(func() {
			ui.Box().
				Style(s.Width(44), s.Height(44), s.Radius(12), s.Background(cElev),
					s.Align(s.Center), s.Justify(s.Center), s.MarginBottom(4)).
				Children(func() { iconEl("folder-open", 20, cTextMuted) })
			ui.Text("还没有最近的项目").
				Style(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(cTextSecond))
			ui.Text("打开一个文件夹后，它会出现在这里").
				Style(s.FontSize(11.5), s.TextColor(cTextFaint))
		})
}

// recentRow is one project of the recent list.
func (a *App) recentRow(r orbit.Recent) {
	name := r.Name
	if name == "" {
		name = filepath.Base(r.Path)
	}
	ui.Row().
		Style(s.Height(62), s.Width(s.Fill), s.Radius(11), s.PaddingX(12), s.Gap(12), s.Align(s.Center),
			s.Background(cFrame), s.BorderWidth(1), s.BorderColor(cBorderSubtle),
			s.Cursor(s.CursorPointer), s.Hover(s.Background(cElev)), s.Hover(s.BorderColor(cBorder)),
			s.MarginBottom(8), motionFast).
		Tooltip(r.Path).
		OnClick(func() { a.openProject(r.Path) }).
		ContextMenu(func(m *ui.Menu) {
			m.Item("打开").OnClick(func() { a.openProject(r.Path) })
			m.Item("在资源管理器中显示").OnClick(func() { reveal(r.Path) })
			m.Item("复制路径").OnClick(func() { copyText(r.Path) })
			m.Separator()
			m.Item("从列表中移除").OnClick(func() {
				a.svc.RemoveRecent(r.Path)
				a.recent.Set(a.svc.Bootstrap().Recent)
			})
		}).
		Children(func() {
			monogram(name, 36)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Text(name).
						Style(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(cTextStrong),
							s.NoWrap(true), s.Ellipsis("…"))
				})
				ui.Text(r.Path).
					Style(s.FontSize(11), s.TextColor(cTextFaint), s.NoWrap(true), s.Ellipsis("…"))
			})
			ui.Text(func() string {
				if r.LastOpened == "" {
					return ""
				}
				return relativeTime(r.LastOpened)
			}).Style(s.FontSize(11), s.TextColor(cTextFaint), s.Width(74), s.Align(s.End), s.Shrink(0))
			ui.Box().
				Style(s.Width(24), s.Height(24), s.Radius(6), s.Align(s.Center), s.Justify(s.Center)).
				Children(func() { iconEl("chevron-right", 13, cTextFaint) })
		})
}

// relativeTime renders a recent-project timestamp the way IDEA's welcome
// screen does: 刚刚 / N 分钟前 / N 小时前 / N 天前.
func relativeTime(stamp string) string {
	t, err := time.Parse(time.RFC3339, stamp)
	if err != nil {
		return ""
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "刚刚"
	case d < time.Hour:
		return fmt.Sprintf("%d 分钟前", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%d 小时前", int(d.Hours()))
	default:
		return fmt.Sprintf("%d 天前", int(d.Hours()/24))
	}
}

// quickStartCard is the right-hand "getting started" panel.
func (a *App) quickStartCard() {
	ui.Column().
		Style(s.Width(s.Fill), s.Background(cFrame), s.BorderWidth(1), s.BorderColor(cBorderSubtle),
			s.Radius(12), s.Padding(14), s.Gap(2)).
		Children(func() {
			ui.Text("快速开始").
				Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(cTextSecond),
					s.LetterSpacing(0.3), s.MarginBottom(6))
			quickRow("folder-plus", "新建项目", "创建文件夹作为工作区", func() {
				a.createProjectIntent()
			})
			quickRow("folder-open", "打开文件夹", "选择本地目录打开", a.pickProject)
			quickRow("settings", "自定义外观", "主题、编辑器与键位", func() {
				a.page.Set(welcomePageCustomize)
			})
		})
}

func quickRow(icon, title, desc string, onClick func()) ui.Element {
	return ui.Row().
		Style(s.Width(s.Fill), s.Padding(8), s.Radius(9), s.Gap(10), s.Align(s.Center),
			s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), motionFast).
		OnClick(onClick).
		Children(func() {
			ui.Box().
				Style(s.Width(30), s.Height(30), s.Radius(8), s.Background(cElev),
					s.BorderWidth(1), s.BorderColor(cBorderSubtle), s.Align(s.Center), s.Justify(s.Center)).
				Children(func() { iconEl(icon, 15, cAccent) })
			ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
				ui.Text(title).Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(cText))
				ui.Text(desc).Style(s.FontSize(10.5), s.TextColor(cTextFaint), s.NoWrap(true), s.Ellipsis("…"))
			})
			iconEl("chevron-right", 12, cTextFaint)
		})
}

// featuresCard highlights what Orbit offers.
func (a *App) featuresCard() {
	ui.Column().
		Style(s.Width(s.Fill), s.Background(cFrame), s.BorderWidth(1), s.BorderColor(cBorderSubtle),
			s.Radius(12), s.Padding(14), s.Gap(9)).
		Children(func() {
			ui.Text("为什么选择 Orbit").
				Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(cTextSecond),
					s.LetterSpacing(0.3), s.MarginBottom(2))
			featureRow("sparkles", cAccent, "原生性能", "Go 原生渲染，启动与响应轻快")
			featureRow("command", cSuccess, "智能编辑", "LSP 补全、跳转、诊断与格式化")
			featureRow("git-branch", cWarning, "Git 集成", "差异标记、提交与分支历史")
			featureRow("list-tree", cLink, "多语言支持", "Go、Python、Rust 与 TypeScript")
		})
}

func featureRow(icon string, col s.Color, title, desc string) ui.Element {
	return ui.Row().Style(s.Gap(9), s.Align(s.Start)).Children(func() {
		ui.Box().
			Style(s.Width(24), s.Height(24), s.Radius(7), s.Background(cElev),
				s.Align(s.Center), s.Justify(s.Center), s.Shrink(0)).
			Children(func() { iconEl(icon, 13, col) })
		ui.Column().Style(s.Grow(1), s.Gap(1)).Children(func() {
			ui.Text(title).Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(cText))
			ui.Text(desc).Style(s.FontSize(10.5), s.TextColor(cTextFaint), s.LineHeight(1.35))
		})
	})
}

// ---- customize page ----

// customizePage is the interactive settings page of the welcome screen.
func (a *App) customizePage() {
	ui.ScrollView().
		Style(s.Width(s.Fill), s.Height(s.Fill), s.PaddingLeft(38), s.PaddingRight(38), s.PaddingTop(30), s.PaddingBottom(36)).
		Children(func() {
			ui.Column().
				Style(s.Width(s.Fill), s.MaxWidth(900), s.AlignSelf(s.Center), s.Gap(0)).
				Children(func() {
					// page header
					ui.Column().Style(s.Gap(5)).Children(func() {
						ui.Text("外观与编辑器").
							Style(s.FontSize(25), s.FontWeight(s.Bold), s.TextColor(cTextStrong), s.LetterSpacing(-0.5))
						ui.Text("所有更改都会即时应用并自动保存，无需重启。").
							Style(s.FontSize(12.5), s.TextColor(cTextMuted))
					})
					ui.Box().Style(s.Height(24))

					// appearance
					sectionHeader("外观", "主题、界面缩放与显示方式")
					panelCard(func() {
						a.themeGallery()
						panelDivider()
						settingLine("界面缩放", "调整整个窗口界面的显示比例（75% – 150%）", func() {
							numericStepper(setUIScale, 75, 150, 5, "%.0f%%")
						})
						panelDivider()
						settingLine("工具窗口", "使用 IDEA 风格的岛屿式布局", func() {
							ui.Row().
								Style(s.Height(28), s.PaddingX(10), s.Radius(7), s.Background(cElev),
									s.BorderWidth(1), s.BorderColor(cBorderSubtle), s.Gap(6), s.Align(s.Center)).
								Children(func() {
									iconEl("check", 12, cSuccess)
									ui.Text("已启用").Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(cTextSecond))
								})
						})
					})
					ui.Box().Style(s.Height(22))

					// editor
					sectionHeader("编辑器", "字号、行距、缩进与编辑行为")
					panelCard(func() {
						settingLine("编辑器字号", "仅影响代码文字大小（10 – 26 px）", func() {
							numericStepper(setFontSize, 10, 26, 1, "%.0f px")
						})
						panelDivider()
						settingLine("行高", "代码行之间的距离（1.2 – 2.4 倍）", func() {
							numericStepper(setLineHeight, 1.2, 2.4, 0.1, "%.1f")
						})
						panelDivider()
						settingLine("缩进宽度", "Tab 与自动缩进占用的空格数", func() {
							segControl(setTabSize, []segOption[float64]{
								{2, "2 空格"}, {4, "4 空格"}, {8, "8 空格"},
							})
						})
						panelDivider()
						settingLine("行号", "代码左侧行号的显示方式", func() {
							segControl(setLineNumbers, []segOption[string]{
								{"开", "显示"}, {"相对", "相对"}, {"关", "隐藏"},
							})
						})
						panelDivider()
						settingLine("自动换行", "长行在编辑器边缘折行显示", func() {
							ui.Switch(setSoftWrap, "")
						})
						panelDivider()
						settingLine("自动保存", "停止输入约 0.8 秒后自动保存当前文件", func() {
							ui.Switch(setAutoSave, "")
						})
						panelDivider()
						settingLine("保存时格式化", "保存 Go 文件时自动运行 gofmt", func() {
							ui.Switch(setFormatOnSave, "")
						})
						panelDivider()
						settingLine("自动闭合括号与引号", "输入左括号或引号时自动补全右侧", func() {
							ui.Switch(setAutoClose, "")
						})
					})
					ui.Box().Style(s.Height(16))
					a.editorPreviewCard()
					ui.Box().Style(s.Height(22))

					// keymap
					sectionHeader("快捷键", "键位方案与常用操作")
					panelCard(func() {
						settingLine("键位方案", "选择预设的快捷键映射", func() {
							segControl(setKeymap, []segOption[string]{
								{"default", "Orbit 默认"}, {"vscode", "VS Code"}, {"idea", "IntelliJ IDEA"}, {"vim", "Vim"}, {"neovim", "Neovim"}, {"helix", "Helix"},
							})
						})
						panelDivider()
						shortcutLine("保存当前文件", "Ctrl+S")
						panelDivider()
						shortcutLine("文件查找器 (FileFinder)", "Ctrl+P")
						panelDivider()
						shortcutLine("命令面板", "Ctrl+Shift+P")
						panelDivider()
						shortcutLine("转到行", "Ctrl+L")
					})
					ui.Box().Style(s.Height(24))

					// footer
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
						ui.Row().Style(s.Grow(1), s.Gap(7), s.Align(s.Center)).Children(func() {
							iconEl("circle-check", 13, cSuccess)
							ui.Text(fmt.Sprintf("Orbit %s · 设置已自动保存", a.version)).
								Style(s.FontSize(11.5), s.TextColor(cTextMuted))
						})
						buttonSecondary("refresh-cw", "恢复默认设置", func() {
							a.resetSettingsToDefaults()
						})
					})
					ui.Box().Style(s.Height(10))
				})
		})
}

func sectionHeader(title, desc string) {
	ui.Row().Style(s.Align(s.Center), s.Gap(9), s.MarginBottom(10), s.MarginTop(2)).Children(func() {
		ui.Box().Style(s.Width(3), s.Height(14), s.Radius(2), s.Background(cAccent)).Children(func() {})
		ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(cTextStrong))
		ui.Text(desc).Style(s.FontSize(11.5), s.TextColor(cTextMuted))
	})
}

func panelDivider() {
	ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(cBorderSubtle)).Children(func() {})
}

func settingLine(label, hint string, control func()) {
	ui.Row().
		Style(s.Width(s.Fill), s.PaddingTop(11), s.PaddingBottom(11), s.Gap(18), s.Align(s.Center)).
		Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
				ui.Text(label).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(cText))
				if hint != "" {
					ui.Text(hint).Style(s.FontSize(11), s.TextColor(cTextFaint))
				}
			})
			control()
		})
}

func shortcutLine(label, keys string) {
	ui.Row().
		Style(s.Width(s.Fill), s.PaddingTop(9), s.PaddingBottom(9), s.Gap(12), s.Align(s.Center)).
		Children(func() {
			ui.Text(label).Style(s.FontSize(12), s.TextColor(cTextSecond), s.Grow(1))
			ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
				for _, k := range strings.Split(keys, "+") {
					keyCap(k)
				}
			})
		})
}

func themeLabel(name string) string {
	if p, ok := themePalettes[name]; ok {
		return p.label
	}
	return name
}

// themeGallery is the visual theme chooser inside the appearance card.
func (a *App) themeGallery() {
	ui.Column().Style(s.Width(s.Fill), s.PaddingTop(4), s.PaddingBottom(4)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
				ui.Text("配色主题").Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(cText))
				ui.Text("点击即可切换整个 Orbit 的配色").Style(s.FontSize(11), s.TextColor(cTextFaint))
			})
			ui.Row().
				Style(s.Height(26), s.PaddingX(10), s.Radius(7), s.Background(cInput),
					s.BorderWidth(1), s.BorderColor(cBorder), s.Gap(6), s.Align(s.Center)).
				Children(func() {
					ui.Box().
						Style(s.Width(8), s.Height(8), s.Radius(4),
							s.Dynamic(func() s.Attr {
								if p, ok := themePalettes[setThemeName.Get()]; ok {
									return s.Background(p.accent)
								}
								return s.Background(cAccent)
							})).
						Children(func() {})
					ui.Text(func() string { return "当前：" + themeLabel(setThemeName.Get()) }).
						Style(s.FontSize(11.5), s.TextColor(cTextSecond))
				})
		})
		ui.Box().Style(s.Height(13))
		ui.Row().
			Style(s.Width(s.Fill), s.Wrap(true), s.Gap(8), s.Align(s.Start)).
			Children(func() {
				ui.Show(func() bool { return !a.themeMoreOpen.Get() }, func() {
					for _, name := range featuredThemes {
						name := name
						a.themeCard(name)
					}
				})
				ui.Show(func() bool { return a.themeMoreOpen.Get() }, func() {
					for _, name := range themeOrder {
						name := name
						a.themeCard(name)
					}
				})
			})
		ui.Box().Style(s.Height(11))
		ui.Row().Style(s.Align(s.Center)).Children(func() {
			ui.Text(func() string {
				if a.themeMoreOpen.Get() {
					return "收起主题列表"
				}
				return fmt.Sprintf("查看全部 %d 个主题", len(themeOrder))
			}).
				Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(cLink), s.Cursor(s.CursorPointer)).
				OnClick(func() { a.themeMoreOpen.Set(!a.themeMoreOpen.Get()) })
		})
	})
}

func (a *App) themeCard(name string) {
	p := themePalettes[name]
	ui.Row().
		Style(s.Width(200), s.Height(56), s.PaddingLeft(8), s.PaddingRight(10), s.Gap(10), s.Radius(10),
			s.BorderWidth(1.5), s.Align(s.Center), s.Cursor(s.CursorPointer),
			s.Dynamic(func() s.Attr {
				if setThemeName.Get() == name {
					return s.Background(cSelected)
				}
				return s.Background(cInput)
			}),
			s.Dynamic(func() s.Attr {
				if setThemeName.Get() == name {
					return s.BorderColor(cAccent)
				}
				return s.BorderColor(cBorderSubtle)
			}),
			s.Hover(s.Background(cHover)), uiMotion).
		OnClick(func() { a.setThemeSaved(name) }).
		Children(func() {
			themePreview(p)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Text(p.label).
					Style(s.FontSize(11.5),
						s.FontWeight(s.Medium),
						s.Dynamic(func() s.Attr {
							if setThemeName.Get() == name {
								return s.TextColor(cTextStrong)
							}
							return s.TextColor(cText)
						}),
						s.NoWrap(true), s.Ellipsis("…"))
				ui.Text(func() string {
					if p.light {
						return "浅色主题"
					}
					return "深色主题"
				}).Style(s.FontSize(10), s.TextColor(cTextMuted))
			})
			ui.Show(func() bool { return setThemeName.Get() == name }, func() {
				iconEl("check", 13, cAccent)
			})
		})
}

// themePreview is a tiny window mock of a theme palette.
func themePreview(p palette) ui.Element {
	return ui.Row().
		Style(s.Width(40), s.Height(40), s.Radius(8), s.Background(p.frame),
			s.BorderWidth(1), s.BorderColor(p.border), s.Padding(5), s.Gap(4), s.Shrink(0)).
		Children(func() {
			ui.Box().Style(s.Width(10), s.Height(s.Fill), s.Radius(3), s.Background(p.island)).Children(func() {})
			ui.Column().Style(s.Grow(1), s.Gap(3), s.Justify(s.Center)).Children(func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(4), s.Radius(2), s.Background(p.accent)).Children(func() {})
				ui.Box().Style(s.Width(26), s.Height(3), s.Radius(2), s.Background(p.textMuted)).Children(func() {})
				ui.Box().Style(s.Width(16), s.Height(3), s.Radius(2), s.Background(p.textFaint)).Children(func() {})
			})
		})
}

// editorPreviewCard shows the live code preview under the editor settings.
func (a *App) editorPreviewCard() {
	ui.Column().
		Style(s.Width(s.Fill), s.Radius(12), s.Background(cFrame), s.BorderWidth(1),
			s.BorderColor(cBorderSubtle), s.Overflow(s.Clip)).
		Children(func() {
			// tab strip
			ui.Row().
				Style(s.Width(s.Fill), s.Height(34), s.Background(cIsland), s.PaddingLeft(12), s.PaddingRight(12),
					s.Gap(8), s.Align(s.Center)).
				Children(func() {
					ui.Box().Style(s.Width(4), s.Height(4), s.Radius(2), s.Background(s.Hex("#FB7185"))).Children(func() {})
					ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
						iconEl("file-code", 13, cAccent)
						ui.Text("main.go").Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(cText))
					})
					ui.Spacer().Style(s.Grow(1))
					ui.Text("实时预览").Style(s.FontSize(10.5), s.TextColor(cTextFaint))
				})
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(cBorderSubtle)).Children(func() {})
			// code surface
			ui.Dynamic(func() {
				themeVersion.Get()
				fontSize := setFontSize.Get()
				lineHeight := setLineHeight.Get()
				lineNumbers := setLineNumbers.Get()
				softWrap := setSoftWrap.Get()
				tok := darkTokens()
				if p, ok := themePalettes[appliedThemeName]; ok && p.light {
					tok = lightTokens()
				}
				lineH := fontSize * lineHeight
				ui.Column().
					Style(s.Width(s.Fill), s.Background(editorBg()), s.PaddingTop(10), s.PaddingBottom(12)).
					Children(func() {
						codeRow := func(n int, active bool, spans ...any) {
							rowStyle := []s.Attr{
								s.Width(s.Fill), s.Height(lineH), s.PaddingLeft(6), s.PaddingRight(12),
								s.Align(s.Center), s.Gap(12),
							}
							if active {
								rowStyle = append(rowStyle, s.Background(cCurrentLine))
							}
							ui.Row().Style(rowStyle...).Children(func() {
								if lineNumbers != "关" {
									label := fmt.Sprintf("%d", n)
									switch lineNumbers {
									case "相对":
										if n == 5 {
											label = "5"
										} else {
											d := n - 5
											if d < 0 {
												d = -d
											}
											label = fmt.Sprintf("%d", d)
										}
									}
									col := cLineNum
									if active && lineNumbers != "相对" {
										col = cTextSecond
									}
									ui.Box().
										Style(s.Width(26), s.Shrink(0), s.Align(s.End), s.Justify(s.Center)).
										Children(func() {
											ui.Text(label).
												Style(s.FontSize(fontSize-2), s.Font(fontMono), s.TextColor(col))
										})
								}
								flexWrap := s.NoWrap(true)
								if softWrap {
									flexWrap = s.NoWrap(false)
								}
								ui.Row().Style(s.Gap(0), s.Align(s.Center), s.Grow(1), s.MinWidth(0), flexWrap).
									Children(func() {
										for i := 0; i < len(spans); i += 2 {
											ui.Text(spans[i].(string)).
												Style(s.FontSize(fontSize), s.Font(fontMono),
													s.TextColor(spans[i+1].(s.Color)))
										}
									})
							})
						}
						codeRow(1, false, "package\u00a0", tok.keyword, "main", tok.variable)
						codeRow(2, false)
						codeRow(3, false, "import\u00a0", tok.keyword, "\"fmt\"", tok.str)
						codeRow(4, false)
						codeRow(5, true, "func\u00a0", tok.keyword, "main", tok.function, "()\u00a0{", tok.punct)
						codeRow(6, false, "    fmt", tok.variable, ".", tok.punct, "Println", tok.function, "(", tok.punct, "\"Hello, Orbit\"", tok.str, ")", tok.punct)
						codeRow(7, false, "}", tok.punct)
					})
			})
			// preview footer
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(cBorderSubtle)).Children(func() {})
			ui.Row().
				Style(s.Width(s.Fill), s.Height(34), s.Background(cIsland), s.PaddingLeft(12), s.PaddingRight(12),
					s.Gap(8), s.Align(s.Center)).
				Children(func() {
					previewChip(func() string { return fmt.Sprintf("JetBrains Mono · %.0f px", setFontSize.Get()) })
					previewChip(func() string { return fmt.Sprintf("行高 %.1f", setLineHeight.Get()) })
					previewChip(func() string { return fmt.Sprintf("%.0f 空格缩进", setTabSize.Get()) })
					ui.Spacer().Style(s.Grow(1))
					ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
						iconEl("circle-check", 12, cSuccess)
						ui.Text("修改设置会立即反映在预览中").Style(s.FontSize(10.5), s.TextColor(cTextFaint))
					})
				})
		})
}

func previewChip(text func() string) ui.Element {
	return ui.Box().
		Style(s.Height(20), s.PaddingX(7), s.Radius(5), s.Background(cElev), s.Align(s.Center), s.Justify(s.Center)).
		Children(func() {
			ui.Text(text).Style(s.FontSize(10), s.TextColor(cTextMuted), s.Font(fontMono))
		})
}

// welcomeServersPage shows the language-server manager inside the welcome
// window, reusing the settings page's detection, install and status rows.
func (a *App) welcomeServersPage() {
	a.lspToolsSync()
	a.welcomeEmbeddedPage("语言服务",
		"覆盖 109 种语言，按需启动语言服务器提供补全、跳转、诊断与格式化；支持检测、安装与自定义启动配置。",
		a.lspSettingsView)
}

// welcomePluginsPage shows the local plugin manager inside the welcome
// window.
func (a *App) welcomePluginsPage() {
	a.welcomeEmbeddedPage("插件",
		"管理用户目录与项目中的本地插件及其贡献的命令、快捷键。",
		a.settingsPluginsPage)
}

// welcomeEmbeddedPage wraps a settings page card in the welcome window's
// scrollable padded layout with a page heading.
func (a *App) welcomeEmbeddedPage(title, desc string, build func()) {
	ui.ScrollView().
		Style(s.Width(s.Fill), s.Height(s.Fill), s.PaddingLeft(38), s.PaddingRight(38), s.PaddingTop(30), s.PaddingBottom(30)).
		Children(func() {
			ui.Column().
				Style(s.Width(s.Fill), s.MaxWidth(980), s.AlignSelf(s.Center), s.Gap(18)).
				Children(func() {
					ui.Column().Style(s.Gap(5)).Children(func() {
						ui.Text(title).
							Style(s.FontSize(25), s.FontWeight(s.Bold), s.TextColor(cTextStrong), s.LetterSpacing(-0.5))
						ui.Text(desc).
							Style(s.FontSize(12.5), s.TextColor(cTextMuted))
					})
					ui.Dynamic(func() { build() })
				})
		})
}

// resetSettingsToDefaults restores every persisted setting to its default.
func (a *App) resetSettingsToDefaults() {
	d := settingsDefaults()
	setFontSize.Set(d.FontSize)
	setLineHeight.Set(d.LineHeight)
	setTabSize.Set(d.TabSize)
	setSoftWrap.Set(d.SoftWrap)
	setLineNumbers.Set(d.LineNumbers)
	setMinimap.Set(d.Minimap)
	setStickyScroll.Set(d.StickyScroll)
	setGitGutter.Set(d.GitGutter)
	setAutoSave.Set(d.AutoSave)
	setAutoSaveDelay.Set(d.AutoSaveDelay)
	setFormatOnSave.Set(d.FormatOnSave)
	setAutoClose.Set(d.AutoClose)
	setLigatures.Set(d.Ligatures)
	setBracketColors.Set(d.BracketColors)
	setInlayHints.Set(d.InlayHints)
	setSignatureHelp.Set(d.SignatureHelp)
	setReduceMotion.Set(d.ReduceMotion)
	setHighContrast.Set(d.HighContrast)
	setSyncWithOS.Set(d.SyncWithOS)
	setThemeName.Set(d.Theme)
	setKeymap.Set(d.Keymap)
	setUIScale.Set(d.UIScale)
	setUIFont.Set(d.UIFont)
	setUIFontSize.Set(d.UIFontSize)
	setAccentColor.Set(d.Accent)
	appliedAccent = d.Accent
	setDensity.Set(d.Density)
	appliedDensity = d.Density
	applyDensityVars(d.Density)
	setEditorFont.Set(d.EditorFont)
	setFallbackFont.Set(d.FallbackFont)
	setBreadcrumbs.Set(d.Breadcrumbs)
	setShowStatusBar.Set(d.ShowStatusBar)
	setShowStripe.Set(d.ShowStripe)
	setTerminalFont.Set(d.TerminalFont)
	setTerminalSize.Set(d.TerminalSize)
	setDefaultShell.Set(d.DefaultShell)
	setCursorStyle.Set(d.CursorStyle)
	setSmoothCaret.Set(d.SmoothCaret)
	setWhitespace.Set(d.Whitespace)
	setIndentMode.Set(d.IndentMode)
	setWrapIndent.Set(d.WrapIndent)
	setIndentGuides.Set(d.IndentGuides)
	setHighlightLine.Set(d.HighlightLine)
	setCodeFolding.Set(d.CodeFolding)
	setKeepFoldMarkers.Set(d.KeepFoldMarkers)
	setScrollPastEnd.Set(d.ScrollPastEnd)
	setTrimOnSave.Set(d.TrimOnSave)
	setFinalNewline.Set(d.FinalNewline)
	setFontWeight.Set(d.FontWeight)
	setItalicComments.Set(d.ItalicComments)
	setAutoCloseBrackets.Set(d.AutoCloseBrackets)
	setAutoCloseQuotes.Set(d.AutoCloseQuotes)
	setAutoCloseChinese.Set(d.AutoCloseChinese)
	setHoverEnabled.Set(d.HoverEnabled)
	setHoverDelay.Set(d.HoverDelay)
	setQuickDocPopup.Set(d.QuickDocPopup)
	setInlineDiagnostics.Set(d.InlineDiagnostics)
	setHoverCardAbove.Set(d.HoverCardAbove)
	setHoverImagePreview.Set(d.HoverImagePreview)
	setSemanticHighlighting.Set(d.SemanticHighlighting)
	setInactiveCodeDim.Set(d.InactiveCodeDim)
	setWheelZoom.Set(d.WheelZoom)
	setDragDrop.Set(d.DragDrop)
	setSoftWrapPatterns.Set(d.SoftWrapPatterns)
	setVirtualSpaceBottom.Set(d.VirtualSpaceBottom)
	setMarkdownImageFolder.Set(d.MarkdownImageFolder)
	setMarkdownImageName.Set(d.MarkdownImageName)
	setTemplateTabExpand.Set(d.TemplateTabExpand)
	setTemplateInCompletion.Set(d.TemplateInCompletion)
	liveTemplatesSig.Set(nil)
	setMarkdownFont.Set(d.MarkdownFont)
	setMarkdownFontSize.Set(d.MarkdownFontSize)
	setMarkdownWidth.Set(d.MarkdownWidth)
	setMarkdownTableWrap.Set(d.MarkdownTableWrap)
	setMarkdownSplitPos.Set(d.MarkdownSplitPos)
	setMarkdownStrictNL.Set(d.MarkdownStrictNewline)
	setMarkdownFrontMatter.Set(d.MarkdownFrontMatter)
	setMarkdownHeadingNums.Set(d.MarkdownHeadingNumbers)
	setMarkdownNetImages.Set(d.MarkdownNetworkImages)
	setMarkdownLineNumbers.Set(d.MarkdownLineNumbers)
	setMarkdownTOC.Set(d.MarkdownTOC)
	setMarkdownFocusDim.Set(d.MarkdownFocusDim)
	setMarkdownTypewriter.Set(d.MarkdownTypewriter)
	setMarkdownToolbar.Set(d.MarkdownFormatToolbar)
	setMarkdownPasteFolder.Set(d.MarkdownPasteFolder)
	setMarkdownPasteName.Set(d.MarkdownPasteName)
	setConsoleTheme.Set(d.ConsoleTheme)
	setProblemsPanel.Set(d.ProblemsPanel)
	setLspStartAll.Set(d.LspStartAll)
	setLspTimeout.Set(d.LspTimeout)
	setBackgroundImage.Set(d.BackgroundImage)
	setBackgroundOpacity.Set(d.BackgroundOpacity)
	setBackgroundFill.Set(d.BackgroundFill)
	setBackgroundPosition.Set(d.BackgroundPosition)
	setBackgroundScope.Set(d.BackgroundScope)
	setGlassSurface.Set(d.GlassSurface)
	setSurfaceOpacity.Set(d.SurfaceOpacity)
	setPopupOpacity.Set(d.PopupOpacity)
	setBackgroundBlur.Set(d.BackgroundBlur)
	setBackgroundSaturation.Set(d.BackgroundSaturation)
	setFileEncoding.Set(d.FileEncoding)
	setProjectEncoding.Set(d.ProjectEncoding)
	setPropertiesEncoding.Set(d.PropertiesEncoding)
	setTransparentNativeAsc.Set(d.TransparentNativeAscii)
	setUtf8Bom.Set(d.Utf8Bom)
	setLanguage.Set(d.Language)
	lspOverridesSig.Set(nil)
	settingsW.Set(d.SettingsW)
	settingsH.Set(d.SettingsH)
	a.applyThemeNow(d.Theme)
	a.applySettingsEffect()
	chromeThemeTick.Update(func(v int) int { return v + 1 })
	a.settingsRefresh.Update(func(v int) int { return v + 1 })
	a.toast(tr("已恢复默认设置", "Settings restored to defaults"))
}
