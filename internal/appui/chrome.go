package appui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"orbit/internal/orbit"
	"orbit/internal/textenc"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// monogram is the colored tile that stands for a project or a folder.
func monogram(name string, size float32) ui.Element {
	h := 0
	for _, r := range name {
		h = (h*31 + int(r)) % 360
	}
	grad := monogramGradients[h%len(monogramGradients)]
	letter := "?"
	for _, r := range strings.TrimSpace(name) {
		letter = strings.ToUpper(string(r))
		break
	}
	return ui.Box().
		Style(s.Width(size), s.Height(size), s.Radius(size*0.28), s.Align(s.Center), s.Justify(s.Center),
			s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.16)),
			s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 8, Spread: -2, Color: s.RGBA(0, 0, 0, 0.35)}),
			ui.GradientFill(&grad)).
		Children(func() {
			ui.Text(letter).Style(s.FontSize(size*0.48), s.FontWeight(s.Bold), s.TextColor(cWhite))
		})
}

func monogramColor(h int) s.Color {
	return monogramColors[h%len(monogramColors)]
}

// windowMaximized tracks the maximize/restore state so the custom caption
// button draws the right glyph when it changes.
var windowMaximized = ui.NewSignal(false)

// windowControls are the minimize, maximize and close buttons of the
// window's title bar (the system ones are hidden).
func (a *App) windowControls() {
	ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.Center)).Children(func() {
		winButton("minus", false, func() {
			if a.win != nil {
				a.win.Minimize()
			}
		})
		ui.ButtonBase().
			Label("最大化/还原").
			Tooltip(func() string {
				if windowMaximized.Get() {
					return "还原"
				}
				return "最大化"
			}).
			Style(s.Width(46), s.Height(40), s.Cursor(s.CursorPointer),
				s.Hover(s.Background(cHover)), s.Pressed(s.Background(cHoverStrong))).
			OnClick(func() {
				if a.win != nil {
					windowMaximized.Set(!windowMaximized.Peek())
					a.win.ToggleMaximize()
				}
			}).
			Children(func() {
				ui.Dynamic(func() {
					if windowMaximized.Get() {
						iconEl("copy", 13, cIcon)
					} else {
						iconEl("square", 13, cIcon)
					}
				})
			})
		winButton("x", true, func() {
			if a.win != nil {
				a.win.Close()
			}
		})
	})
}

func winButton(icon string, danger bool, onClick func()) {
	label := "最小化"
	if danger {
		label = "关闭"
	}
	el := ui.ButtonBase().
		Label(label).
		Style(s.Width(46), s.Height(40), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(cHover)), s.Pressed(s.Background(cHoverStrong))).
		OnClick(onClick).
		Children(func() {
			iconEl(icon, 13, cIcon)
		})
	if danger {
		el = el.Style(s.Hover(s.Background(cWindowClose)), uiMotionFast)
	}
	el.Tooltip(label)
}

// titleBar is the window's own title bar of the workbench.
func (a *App) titleBar() {
	ui.Row().
		DragWindow().
		Style(s.Height(densityTitleHeight), s.Width(s.Fill), s.PaddingLeft(8), s.PaddingRight(0), s.Gap(4), s.Align(s.Center)).
		Children(func() {
			// hamburger menu
			ui.ButtonBase().
				Label("主菜单").Tooltip("主菜单").
				Style(s.Width(30), s.Height(28), s.Radius(radiusSM), s.Cursor(s.CursorPointer),
					s.Hover(s.Background(cHover)), s.Pressed(s.Background(cHoverStrong)), uiMotionFast).
				Menu(a.commandMenu).
				Children(func() { iconEl("menu", 16, cIcon) })

			// project widget
			ui.Row().
				Style(s.Height(28), s.Radius(6), s.PaddingX(6), s.Gap(6), s.MinWidth(0), s.Align(s.Center), s.Cursor(s.CursorPointer),
					s.Hover(s.Background(cHover)), uiMotion).
				Menu(a.projectMenu).
				Children(func() {
					ui.Show(func() bool { return a.project.Get() != nil }, func() {
						ui.Dynamic(func() {
							name := "O"
							if p := a.project.Get(); p != nil {
								name = p.Name
							}
							monogram(name, 18)
						})
						ui.Text(func() string {
							if p := a.project.Get(); p != nil {
								return p.Name
							}
							return ""
						}).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(cTextStrong),
							s.NoWrap(true), s.Ellipsis("…"), s.MaxWidth(180), s.MinWidth(0))
						iconEl("chevron-down", 12, cTextMuted)
					}, func() {
						ui.Text("Orbit").Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(cTextStrong))
						iconEl("chevron-down", 12, cTextMuted)
					})
				})

			// version control widget
			ui.Show(func() bool {
				p := a.project.Get()
				return p != nil && p.IsGit
			}, func() {
				ui.Row().
					Style(s.Height(28), s.Radius(6), s.PaddingX(6), s.Gap(5), s.Align(s.Center), s.Cursor(s.CursorPointer),
						s.Hover(s.Background(cHover)), uiMotion).
					Tooltip(func() string {
						if b := a.currentBranchPeek(); b != "" {
							return "Git · " + b
						}
						return "版本控制"
					}()).
					Menu(func(m *ui.Menu) {
						m.Item("提交…").OnClick(func() { a.showLeft("git") })
						m.Item("刷新").OnClick(func() { a.refreshGit() })
						m.Separator()
						a.gitBranchMenu(m)
						m.Separator()
						m.Item("显示更改").OnClick(func() { a.showLeft("git") })
					}).
					Children(func() {
						iconEl(chromeIcon("git-branch"), 15, cTextMuted)
						ui.Text(func() string {
							if b := a.currentBranch(); b != "" {
								return b
							}
							return "版本控制"
						}).Style(s.FontSize(12), s.TextColor(cTextSecond),
							s.NoWrap(true), s.Ellipsis("…"), s.MaxWidth(180), s.MinWidth(0))
						iconEl("chevron-down", 11, cTextMuted)
					})
			})

			ui.Spacer().Style(s.Grow(1))

			a.runWidget()
			a.titleBarRight()
			a.windowControls()
		})
}

// runWidget is the run configuration selector and its buttons.
func (a *App) runWidget() {
	ui.Row().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
		ui.Row().
			Style(s.Height(28), s.Radius(6), s.PaddingX(8), s.Gap(5), s.Align(s.Center), s.Cursor(s.CursorPointer),
				s.Hover(s.Background(cHover)), uiMotion).
			Tooltip("运行配置").
			Menu(func(m *ui.Menu) {
				cfg := a.runConfig.Peek()
				if tasks := a.svc.RunTasks(); len(tasks) > 0 {
					m.Item("工作区任务 (.orbit/run.json)").Disabled(true)
					for _, t := range tasks {
						t := t
						m.Item(t.Name + "  —  " + t.Command).
							Checked(cfg == t.Name || cfg == t.Command).
							OnClick(func() { a.runConfig.Set(t.Name) })
					}
					m.Separator()
				}
				m.Item(cfg).Checked(true).Disabled(cfg == "")
				m.Separator()
				for _, c := range a.runPresets() {
					c := c
					m.Item(c).OnClick(func() { a.runConfig.Set(c) })
				}
				m.Separator()
				m.Item("运行").Shortcut(ui.Cmd, ui.KeyF5).OnClick(a.run)
			}).
			Children(func() {
				ui.Text(func() string {
					cfg := a.runConfig.Get()
					if cfg == "" {
						return "添加配置"
					}
					return cfg
				}).Style(s.FontSize(12), s.TextColor(cText),
					s.NoWrap(true), s.Ellipsis("…"), s.MaxWidth(180), s.MinWidth(0)).Tooltip("运行配置")
				iconEl("chevron-down", 12, cTextMuted)
			})

		// Running while a process is alive restarts it: the tooltip says so
		// and the button shows the spinner; stop stays available beside it.
		iconButtonBase("运行", 28, 28, radiusSM, a.run, func() {
			ui.Show(func() bool { return a.running.Get() }, func() {
				iconEl("loader-circle", 15, cSuccess)
			}, func() {
				iconEl("play", 15, cSuccess)
			})
		})

		ui.Show(func() bool { return a.running.Get() }, func() {
			iconButtonBase("停止", 28, 28, radiusSM, a.stopRun, func() {
				iconEl("square", 13, cDanger)
			})
		})

		iconButtonBase("调试", 28, 28, radiusSM, func() {
			a.toast("调试器在此版本中不可用")
		}, func() { iconEl("bug", 15, cTextSecond) })

		ui.ButtonBase().
			Label("更多运行操作").Tooltip("更多运行操作").
			Style(s.Width(28), s.Height(28), s.Radius(radiusSM), s.Cursor(s.CursorPointer),
				s.Hover(s.Background(cHover)), uiMotionFast).
			Menu(func(m *ui.Menu) {
				m.Item("运行 '" + a.runConfig.Peek() + "'").OnClick(a.run)
				m.Item("停止").Disabled(!a.running.Peek()).OnClick(a.stopRun)
				m.Separator()
				m.Item("清除输出").OnClick(a.clearRun)
				m.Item("显示运行输出").OnClick(func() {
					a.bottomTool.Set("run")
					a.bottomOpen.Set(true)
				})
			}).
			Children(func() { iconEl("more-horizontal", 16, cTextSecond) })
	})
}

func (a *App) runPresets() []string {
	p := a.project.Peek()
	if p == nil {
		return nil
	}
	out := []string{}
	add := func(c string) {
		for _, x := range out {
			if x == c {
				return
			}
		}
		out = append(out, c)
	}
	if exists(filepath.Join(p.Root, "go.mod")) {
		add("go run .")
		add("go test ./...")
		add("go vet ./...")
	}
	if exists(filepath.Join(p.Root, "Cargo.toml")) {
		add("cargo run")
		add("cargo test")
	}
	if exists(filepath.Join(p.Root, "package.json")) {
		add("npm run dev")
		add("npm run build")
	}
	if exists(filepath.Join(p.Root, "pyproject.toml")) || exists(filepath.Join(p.Root, "main.py")) {
		add("python main.py")
	}
	return out
}

// clearRun clears the Run console. A live pseudo-terminal console gets the
// standard clear-screen sequence so a full-screen program redraws instead of
// leaving stale cells, and its screen model is rebased to the requested size
// so the button is never a no-op; the line-buffered fallback simply drops
// the collected lines.
func (a *App) clearRun() {
	if sess := a.currentRunConsole(); sess != nil {
		sess.mu.Lock()
		w := sess.widget
		live := sess.pty != nil
		sess.mu.Unlock()
		if w != nil && live {
			if err := sess.clear(); err != nil {
				a.errorToast(err)
				return
			}
			a.toast("已清屏")
			return
		}
	}
	a.runMu.Lock()
	a.output = nil
	a.runMu.Unlock()
	a.runVersion.Update(func(v int) int { return v + 1 })
	a.toast("已清除输出")
}

// titleBarRight holds the search and settings buttons of the bar.
func (a *App) titleBarRight() {
	ui.Row().Style(s.Gap(2), s.Align(s.Center), s.PaddingRight(4)).Children(func() {
		toolButton("search", "搜索", false, func() { a.showLeft("search") })
		ui.ButtonBase().
			Label("设置与更多").Tooltip("设置与更多").
			Style(s.Width(26), s.Height(26), s.Radius(radiusSM), s.Cursor(s.CursorPointer),
				s.Hover(s.Background(cHover)), uiMotionFast).
			Menu(a.mainSettingsMenu).
			Children(func() { iconEl(expuiBase("general/settings"), 16, cTextMuted) })
	})
}

// statusBar is the window's status line: the path of the active file at
// the left, the editor's state and the branch at the right.
func (a *App) activeTabR() *tab {
	a.tabs.Get()
	a.active.Get()
	return a.activeTab()
}

func (a *App) statusBar() {
	statusIcon := func(name, tooltip string, onClick func()) ui.Element {
		return iconButtonBase(tooltip, 22, 22, radiusXS, onClick, func() {
			iconEl(chromeIcon(name), 15, cTextSecond)
		})
	}
	sbText := func(text func() string, tooltip string, menu func(*ui.Menu)) ui.Element {
		el := ui.Row().
			Style(s.Height(22), s.Radius(5), s.PaddingX(5), s.Align(s.Center), s.Cursor(s.CursorPointer),
				s.Hover(s.Background(cHover)), uiMotion).
			Tooltip(tooltip)
		if menu != nil {
			el.Menu(menu)
		}
		el.Children(func() {
			ui.Text(text).Style(s.FontSize(11.5), s.TextColor(cTextSecond), s.NoWrap(true), s.Ellipsis("…"), s.MaxWidth(160))
		})
		return el
	}
	ui.Row().
		Style(s.Height(densityStatusHeight), s.Width(s.Fill), s.MinWidth(0), s.PaddingLeft(10), s.PaddingRight(6), s.Gap(5), s.Align(s.Center)).
		Children(func() {
			// project crumb: a plain name with a file open, folder icon otherwise
			ui.Show(func() bool { return a.activeTabR() == nil }, func() {
				ui.Row().
					Style(s.Height(22), s.Radius(5), s.PaddingX(5), s.Gap(5), s.Align(s.Center),
						s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), uiMotion).
					Tooltip(func() string {
						if p := a.project.Peek(); p != nil {
							return p.Root
						}
						return ""
					}()).
					OnClick(func() { a.showLeft("project") }).
					Children(func() {
						iconEl("folder", 14, cTextSecond)
						ui.Text(func() string {
							if p := a.project.Get(); p != nil {
								return p.Name
							}
							return ""
						}).Style(s.FontSize(11.5), s.TextColor(cTextSecond),
							s.NoWrap(true), s.Ellipsis("…"), s.MaxWidth(160), s.MinWidth(0))
					})
			})
			ui.Show(func() bool { return a.activeTabR() != nil }, func() {
				ui.Row().
					Style(s.Height(22), s.Radius(5), s.PaddingX(5), s.Align(s.Center),
						s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), uiMotion).
					Tooltip(func() string {
						if p := a.project.Get(); p != nil {
							return p.Root
						}
						return ""
					}()).
					OnClick(func() { a.showLeft("project") }).
					Children(func() {
						ui.Text(func() string {
							if p := a.project.Get(); p != nil {
								return p.Name
							}
							return ""
						}).Style(s.FontSize(11.5), s.TextColor(cTextSecond),
							s.NoWrap(true), s.Ellipsis("…"), s.MaxWidth(160), s.MinWidth(0))
					})
			})

			// directory crumbs
			ui.Show(func() bool {
				t := a.activeTabR()
				return t != nil && strings.Contains(filepath.ToSlash(t.rel), "/")
			}, func() {
				ui.For(func() []string {
					a.tick.Get()
					t := a.activeTabR()
					if t == nil {
						return nil
					}
					parts := strings.Split(filepath.ToSlash(t.rel), "/")
					if len(parts) == 1 {
						return nil
					}
					return parts[:len(parts)-1]
				}, func(p string) string { return p }, func(p string) {
					ui.Row().
						Style(s.Height(22), s.Radius(5), s.PaddingX(4), s.Gap(3), s.Align(s.Center),
							s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), uiMotion).
						Tooltip(p).
						OnClick(func() { a.showLeft("project") }).
						Children(func() {
							iconEl("chevron-right", 10, cTextFaint)
							ui.Text(p).Style(s.FontSize(11.5), s.TextColor(cTextSubtle))
						})
				})
				ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
					iconEl("chevron-right", 10, cTextFaint)
					iconEl(fileIconName(func() string {
						if t := a.activeTabR(); t != nil {
							return t.name
						}
						return ""
					}()), 13, cLink)
					ui.Text(func() string {
						if t := a.activeTabR(); t != nil {
							return t.name
						}
						return ""
					}).Style(s.FontSize(11.5), s.TextColor(cText))
				})
			})

			ui.Spacer().Style(s.Grow(1))
			a.indexStatusBar()

			// problems: errors and warnings counted separately, each opens
			// the Problems tool window (IDEA/Zed style status indicators).
			openProblems := func() {
				a.bottomTool.Set("problems")
				a.bottomOpen.Set(true)
				if t := a.activeTab(); t != nil {
					a.loadDiagnostics(t.path)
				}
			}
			ui.Show(func() bool {
				errs, _ := problemCounts(a.problems.Get())
				return setProblemsPanel.Get() && errs > 0
			}, func() {
				ui.Row().
					Style(s.Height(22), s.Radius(5), s.PaddingX(5), s.Gap(4), s.Align(s.Center), s.Cursor(s.CursorPointer),
						s.Hover(s.Background(cHover)), uiMotion).
					Tooltip("错误").
					OnClick(openProblems).
					Children(func() {
						iconEl("circle-x", 13, cDanger)
						ui.Text(func() string {
							errs, _ := problemCounts(a.problems.Get())
							return fmt.Sprint(errs)
						}).Style(s.FontSize(11.5), s.TextColor(cTextSecond))
					})
			})
			ui.Show(func() bool {
				_, warns := problemCounts(a.problems.Get())
				return setProblemsPanel.Get() && warns > 0
			}, func() {
				ui.Row().
					Style(s.Height(22), s.Radius(5), s.PaddingX(5), s.Gap(4), s.Align(s.Center), s.Cursor(s.CursorPointer),
						s.Hover(s.Background(cHover)), uiMotion).
					Tooltip("警告").
					OnClick(openProblems).
					Children(func() {
						iconEl("triangle-alert", 13, cWarning)
						ui.Text(func() string {
							_, warns := problemCounts(a.problems.Get())
							return fmt.Sprint(warns)
						}).Style(s.FontSize(11.5), s.TextColor(cTextSecond))
					})
			})

			// modal keymap mode indicator (Vim / Neovim / Helix)
			ui.Show(func() bool { return isModalKeymap(setKeymap.Get()) }, func() {
				sbText(func() string {
					switch setKeymap.Get() {
					case "neovim":
						return "NEOVIM · " + vimModeSig.Get()
					case "helix":
						return "HELIX · " + helixModeSig.Get()
					default:
						return "VIM · " + vimModeSig.Get()
					}
				}, "模式切换", func(m *ui.Menu) {
					helix := setKeymap.Peek() == "helix"
					cur := vimModeSig.Get()
					if helix {
						cur = helixModeSig.Get()
					}
					m.Item("普通模式").Checked(cur == "NORMAL").OnClick(func() {
						a.setModalMode("normal")
					})
					m.Item("插入模式").Checked(cur == "INSERT").OnClick(func() {
						a.setModalMode("insert")
					})
					if helix {
						m.Item("选择模式").Checked(cur == "SELECT").OnClick(func() {
							a.setModalMode("select")
						})
					} else {
						m.Item("可视模式").Checked(cur == "VISUAL" || cur == "VISUAL LINE").OnClick(func() {
							a.setModalMode("visual")
						})
					}
				})
			})

			// cursor position: click to go to a line
			ui.Show(func() bool { return a.activeTabR() != nil }, func() {
				ui.Box().
					Style(s.Height(22), s.Radius(5), s.PaddingX(5), s.Align(s.Center), s.Cursor(s.CursorPointer),
						s.Hover(s.Background(cHover)), uiMotion).
					Tooltip("转到行… Ctrl+G").
					OnClick(func() { a.gotoOpen.Set(true) }).
					Children(func() {
						ui.Text(func() string {
							a.tick.Get()
							t := a.activeTabR()
							if t == nil || t.st == nil {
								return ""
							}
							p := t.st.CursorPos()
							return fmt.Sprintf("%d:%d", p.Line+1, p.Col+1)
						}).Style(s.FontSize(11.5), s.TextColor(cTextSecond))
					})
			})

			// line endings
			sbText(func() string {
				if t := a.activeTabR(); t != nil {
					return activeEOL(t)
				}
				return "LF"
			}, "换行符", func(m *ui.Menu) {
				cur := "LF"
				if t := a.activeTabR(); t != nil {
					cur = activeEOL(t)
				}
				for _, eol := range []string{"LF", "CRLF", "CR"} {
					eol := eol
					m.Item(eol).Checked(eol == cur).OnClick(func() { a.setActiveEOL(eol) })
				}
			})

			// file encoding
			sbText(func() string {
				if t := a.activeTabR(); t != nil {
					return tabEncoding(t)
				}
				return textenc.UTF8
			}, "文件编码", func(m *ui.Menu) {
				cur := textenc.UTF8
				if t := a.activeTabR(); t != nil {
					cur = tabEncoding(t)
				}
				for _, enc := range statusEncodings {
					enc := enc
					m.Item(enc).Checked(enc == cur).OnClick(func() { a.setActiveEncoding(enc) })
				}
			})

			// indentation
			ui.Show(func() bool { return a.activeTabR() != nil }, func() {
				sbText(func() string {
					t := a.activeTabR()
					if t == nil {
						return ""
					}
					size, tabs := tabIndent(t)
					if tabs {
						return fmt.Sprintf("制表符长度: %d", size)
					}
					return fmt.Sprintf("空格: %d", size)
				}, "缩进", func(m *ui.Menu) {
					t := a.activeTabR()
					size, tabs := tabIndent(t)
					for _, n := range []int{2, 3, 4, 8} {
						n := n
						m.Item(fmt.Sprintf("%d", n)).Checked(n == size).OnClick(func() {
							a.setTabIndent(t, n, tabs)
						})
					}
					m.Separator()
					m.Item("使用制表符").Checked(tabs).OnClick(func() { a.setTabIndent(t, size, true) })
					m.Item("使用空格").Checked(!tabs).OnClick(func() { a.setTabIndent(t, size, false) })
					m.Separator()
					on := setIndentGuides.Peek()
					m.Item("显示缩进参考线").Checked(on).OnClick(func() { setIndentGuides.Set(!on) })
				})
			})

			// language mode menu: shows the active language and gives quick
			// access to the language service panel / reload.
			ui.Show(func() bool { return a.activeTabR() != nil }, func() {
				sbText(func() string {
					a.tick.Get()
					t := a.activeTabR()
					if t == nil {
						return ""
					}
					return languageLabel(t.lang)
				}, "语言模式", func(m *ui.Menu) {
					t := a.activeTabR()
					lang := ""
					if t != nil {
						lang = languageLabel(t.lang)
					}
					m.Item("当前语言：" + lang).Disabled(true)
					m.Separator()
					m.Item("语言服务器…").OnClick(func() {
						a.lspReload()
						lspOpen.Set(true)
					})
					m.Item("重新加载语言服务").OnClick(func() { a.lspReload() })
				})
			})

			// large-file read-only badge
			ui.Show(func() bool { t := a.activeTabR(); return t != nil && t.large }, func() {
				ui.Row().
					Style(s.Height(22), s.Radius(5), s.PaddingX(5), s.Align(s.Center),
						s.Background(cHover)).
					Tooltip(func() string {
						t := a.activeTabR()
						if t != nil && t.truncated {
							return "超过 32 MB 的文件只读预览前 16 MB，完整内容仍在磁盘上"
						}
						return "超过 8 MB 的文件以只读、无高亮模式打开以保持流畅"
					}()).
					Children(func() {
						ui.Text(func() string {
							t := a.activeTabR()
							if t != nil && t.truncated {
								return "大文件 · 只读 · 已截断"
							}
							return "大文件 · 只读"
						}).Style(s.FontSize(11.5), s.TextColor(cTextSecond))
					})
			})

			// language-service chip for any file with a configured server
			ui.Show(func() bool {
				t := a.activeTabR()
				return t != nil && lspLangKey(t.lang) != ""
			}, a.lspChip)

			// git branch
			ui.Show(func() bool {
				p := a.project.Get()
				return p != nil && p.IsGit
			}, func() {
				ui.Row().
					Style(s.Height(22), s.Radius(5), s.PaddingX(5), s.Gap(4), s.Align(s.Center), s.Cursor(s.CursorPointer),
						s.Hover(s.Background(cHover)), uiMotion).
					Tooltip(func() string {
						if b := a.currentBranchPeek(); b != "" {
							return "Git 分支：" + b
						}
						return "Git 分支"
					}()).
					Menu(func(m *ui.Menu) {
						m.Item("提交…").OnClick(func() { a.showLeft("git") })
						m.Item("刷新").OnClick(a.refreshGit)
						m.Separator()
						a.gitBranchMenu(m)
						m.Separator()
						m.Item("显示更改").OnClick(func() { a.showLeft("git") })
					}).
					Children(func() {
						iconEl(chromeIcon("git-branch"), 13, cTextSubtle)
						ui.Text(func() string { return a.currentBranch() }).Style(s.FontSize(11.5), s.TextColor(cTextSecond),
							s.NoWrap(true), s.Ellipsis("…"), s.MaxWidth(140), s.MinWidth(0))
						ui.Show(func() bool {
							p := a.project.Get()
							return p != nil && len(p.Changed) > 0
						}, func() {
							ui.Text(func() string {
								p := a.project.Get()
								if p == nil {
									return ""
								}
								n := len(p.Changed)
								if n > 99 {
									return "99+"
								}
								return fmt.Sprintf("%d", n)
							}).Style(s.FontSize(10), s.FontWeight(s.Medium), s.TextColor(cTextMuted),
								s.Padding(0, 4), s.Height(16), s.Radius(4), s.Background(cElev), s.AlignSelf(s.Center))
						})
					})
			})
			statusGroupSep()
			iconEl(chromeIcon("lock"), 12, cTextFaint)
			statusIcon("bell", "通知", func() { a.toggleRight("notifications") })
			statusIcon("terminal", "终端", func() { a.toggleBottom("terminal") })
			ui.Box().
				Style(s.Width(22), s.Height(22), s.Radius(5), s.Align(s.Center), s.Justify(s.Center),
					s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), uiMotion).
				Tooltip("设置与更多").
				Menu(a.mainSettingsMenu).
				Children(func() { iconEl(expuiBase("general/settings"), 16, cTextSecond) })
		})
}

// setModalMode switches the active tab's modal keymap state from the
// status-bar mode menu.
func (a *App) setModalMode(mode string) {
	t := a.activeTab()
	if t == nil || t.st == nil {
		return
	}
	switch setKeymap.Peek() {
	case "helix":
		h := helixStateFor(t)
		switch mode {
		case "insert":
			h.setMode(helixInsert)
		case "select":
			h.enterSelect(t.st)
		default:
			h.setMode(helixNormal)
		}
	case "vim", "neovim":
		v := vimStateFor(t)
		switch mode {
		case "insert":
			v.setMode(vimInsert)
		case "visual":
			v.enterVisual(t.st, false)
		default:
			v.setMode(vimNormal)
		}
	}
}

// problemCounts splits diagnostics into errors and warnings.
func problemCounts(issues []orbit.IssueInfo) (errs, warns int) {
	for _, is := range issues {
		switch strings.ToLower(is.Severity) {
		case "error", "err":
			errs++
		default:
			warns++
		}
	}
	return
}

// statusGroupSep is a subtle vertical divider between status bar groups.
func statusGroupSep() ui.Element {
	return ui.Box().Style(s.Width(1), s.Height(13), s.Background(cBorderStrong), s.MarginX(3), s.AlignSelf(s.Center))
}

// statusEncodings are the encodings listed in the status bar menu.
var statusEncodings = []string{
	"UTF-8", "UTF-8 with BOM", "UTF-16 LE", "UTF-16 BE", "GBK", "GB18030",
	"Big5", "ISO-8859-1", "Shift_JIS", "Windows-1252",
}

// tabEncoding returns the encoding a tab saves with, defaulting to the
// configured project encoding (or UTF-8) and applying the UTF-8 BOM option.
func tabEncoding(t *tab) string {
	enc := ""
	if t != nil {
		enc = t.encoding
	}
	if enc == "" {
		enc = defaultSaveEncoding()
	}
	if enc == textenc.UTF8 && setUtf8Bom.Peek() {
		enc = textenc.UTF8BOM
	}
	return enc
}

// setActiveEncoding switches the active tab's encoding; the buffer is written
// with it on the next save (and conversion is validated immediately).
func (a *App) setActiveEncoding(enc string) {
	t := a.activeTabR()
	if t == nil || enc == tabEncoding(t) {
		return
	}
	if !textenc.Supported(enc) {
		a.toast("编码不受支持：" + enc)
		return
	}
	if t.buf.Modified() {
		// Keep the edited text and convert it when saving.
		if _, err := textenc.Encode(t.buf.String(), enc); err != nil {
			a.toast("无法转换为 " + enc + "：" + err.Error())
			return
		}
		t.encoding = enc
		a.bump()
		a.toast("编码已切换为 " + enc + "，保存时按该编码写入")
		return
	}
	// An unmodified buffer can be re-decoded from disk with the chosen
	// encoding, which also lets the user correct a misdetected legacy file.
	raw, err := os.ReadFile(t.path)
	if err != nil {
		a.errorToast(err)
		return
	}
	text, err := textenc.DecodeAs(raw, enc)
	if err != nil {
		a.toast("无法按 " + enc + " 解码：" + err.Error())
		return
	}
	t.encoding = enc
	t.buf.Reset(text)
	t.buf.MarkSaved()
	a.bump()
	a.toast("已按 " + enc + " 重新解码")
}

// setTabIndent stores a per-tab indentation override and applies it.
func (a *App) setTabIndent(t *tab, size int, tabs bool) {
	if t == nil || size < 1 || size > 16 {
		return
	}
	t.indentSize = size
	t.indentTabs = tabs
	applyTabIndent(t)
	if t.st != nil {
		t.st.Refresh()
	}
	a.bump()
}

// activeEOL reports the line ending style of a tab's text.
func activeEOL(t *tab) string {
	text := t.buf.String()
	if strings.Contains(text, "\r\n") {
		return "CRLF"
	}
	if strings.Contains(text, "\r") {
		return "CR"
	}
	return "LF"
}

// setActiveEOL rewrites the active tab's line endings.
func (a *App) setActiveEOL(eol string) {
	t := a.activeTab()
	if t == nil {
		return
	}
	text := t.buf.String()
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	switch eol {
	case "CRLF":
		text = strings.ReplaceAll(text, "\n", "\r\n")
	case "CR":
		text = strings.ReplaceAll(text, "\n", "\r")
	}
	if text == t.buf.String() {
		return
	}
	t.buf.Reset(text)
	a.bump()
}

// indentInfo returns the default indentation of a language. The embedded
// OpenIDEA language table drives every language it defines; the switch only
// covers legacy display names and aliases the table does not know.
func indentInfo(langName string) (int, bool) {
	if l := langMeta(langName); l != nil && l.TabSize > 0 {
		return l.TabSize, !l.InsertSpaces
	}
	switch strings.ToLower(langName) {
	case "go", "makefile":
		return 4, true
	case "json", "yaml", "markdown", "html", "css", "scss", "typescript", "tsx",
		"javascript", "jsx":
		return 2, false
	case "c", "c++", "java", "kotlin":
		return 4, true
	}
	return 4, false
}

// languageLabel is the status bar's display name of a language.
func languageLabel(lang string) string {
	if l := langMeta(lang); l != nil && l.Name != "" {
		return l.Name
	}
	switch strings.ToLower(lang) {
	case "c++":
		return "C++"
	case "go":
		return "Go"
	case "typescript":
		return "TypeScript"
	case "javascript":
		return "JavaScript"
	case "json":
		return "JSON"
	case "markdown":
		return "Markdown"
	case "css":
		return "CSS"
	case "scss":
		return "SCSS"
	case "html":
		return "HTML"
	case "yaml":
		return "YAML"
	case "xml":
		return "XML"
	case "python":
		return "Python"
	case "java":
		return "Java"
	case "kotlin":
		return "Kotlin"
	case "rust":
		return "Rust"
	case "c":
		return "C"
	case "shell":
		return "Shell Script"
	case "powershell":
		return "PowerShell"
	case "sql":
		return "SQL"
	case "vim":
		return "Vim Script"
	case "toml":
		return "TOML"
	}
	return lang
}

// indentLabel describes the indentation of a language, as the status bar
// does.
func indentLabel(lang string) string {
	size, tabs := indentInfo(lang)
	if tabs {
		return fmt.Sprintf("制表符长度: %d", size)
	}
	return fmt.Sprintf("空格: %d", size)
}

// fileIconName picks the ExpUI icon of a file by its name for the status
// bar breadcrumb and headers.
func fileIconName(name string) string {
	return expuiPath(treeFileIcon(name))
}
