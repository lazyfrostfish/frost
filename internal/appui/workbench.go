package appui

import (
	"orbit/internal/orbit"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// shellMotionReady keeps the first boot frame free of panel transitions.
// It is set after the real workbench has been on screen briefly.
var shellMotionReady = ui.NewSignal(false)

// island wraps content in the rounded panel of an IntelliJ island.
func island(fill bool, build func()) ui.Element {
	el := ui.Column().Style(s.Background(cIsland), s.Radius(10), s.Overflow(s.Clip))
	if shellMotionReady.Get() {
		el = el.Style(uiMotionPanel)
	}
	if fill {
		el = el.Style(s.Width(s.Fill), s.Height(s.Fill))
	}
	return el.Children(build)
}

// islandHeader is the title row of an island: the tool's name and its
// actions at the right.
func islandHeader(title string, actions func()) {
	ui.Row().
		Style(s.Height(densityHeaderHeight), s.Width(s.Fill), s.PaddingLeft(12), s.PaddingRight(6), s.Align(s.Center)).
		Children(func() {
			ui.Text(title).
				Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(cTextSecond), s.LetterSpacing(0.2))
			ui.Spacer().Style(s.Grow(1))
			if actions != nil {
				ui.Row().Style(s.Gap(1), s.Align(s.Center)).Children(actions)
			}
		})
}

// bootShell is the first frame of a project window: a text-free skeleton of
// the real chrome. It avoids building the full workbench, parsing icons or
// shaping fonts before the window is on screen, keeping cold start short.
func (a *App) bootShell() {
	leftW := a.leftSize.Peek()
	rightW := a.rightSize.Peek()
	leftOpen := a.leftOpen.Peek()
	rightOpen := a.rightOpen.Peek()
	pane := func(width float32, gap float32) ui.Element {
		return ui.Column().
			Style(s.Width(width), s.Height(s.Fill), s.Background(cIsland), s.Radius(10),
				s.Padding(14), s.Gap(gap))
	}
	bar := func(width, height, radius float32, c s.Color) ui.Element {
		return ui.Box().Style(s.Width(width), s.Height(height), s.Radius(radius), s.Background(c))
	}
	ui.Column().
		Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(cFrame)).
		Children(func() {
			ui.Row().
				Style(s.Height(densityTitleHeight), s.Width(s.Fill), s.PaddingLeft(10), s.PaddingRight(10),
					s.Gap(8), s.Align(s.Center)).
				Children(func() {
					bar(22, 22, 6, cElev)
					bar(104, 10, 5, cElev)
					ui.Spacer().Style(s.Grow(1))
					bar(84, 12, 6, cElev)
				})
			ui.Row().
				Style(s.Grow(1), s.Width(s.Fill), s.Gap(6), s.PaddingRight(6)).
				Children(func() {
					ui.Column().
						Style(s.Width(44), s.Height(s.Fill), s.PaddingTop(6), s.PaddingBottom(6), s.Gap(6), s.Align(s.Center)).
						Children(func() {
							for i := 0; i < 5; i++ {
								bar(22, 22, 6, cIsland)
							}
							ui.Spacer().Style(s.Grow(1))
							for i := 0; i < 3; i++ {
								bar(22, 22, 6, cIsland)
							}
						})
					if leftOpen {
						pane(leftW, 10).Children(func() {
							bar(112, 10, 5, cElev)
							bar(188, 8, 4, cHover)
							bar(164, 8, 4, cHover)
							bar(202, 8, 4, cHover)
							bar(142, 8, 4, cHover)
							bar(176, 8, 4, cHover)
						})
					}
					ui.Column().
						Style(s.Grow(1), s.Height(s.Fill), s.Background(cIsland), s.Radius(10)).
						Children(func() {
							ui.Row().
								Style(s.Height(36), s.Width(s.Fill), s.PaddingX(14), s.Gap(10), s.Align(s.Center)).
								Children(func() {
									bar(96, 10, 5, cElev)
									bar(68, 10, 5, cHover)
								})
							ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(cBorder))
							ui.Column().
								Style(s.Padding(18), s.Gap(13), s.Width(s.Fill)).
								Children(func() {
									for i, w := range []float32{240, 420, 320, 480, 280, 380, 220, 450} {
										color := cHover
										if i == 0 {
											color = cSelected
										}
										bar(w, 9, 4, color)
									}
								})
						})
					if rightOpen {
						pane(rightW, 10).Children(func() {
							bar(96, 10, 5, cElev)
							bar(170, 8, 4, cHover)
							bar(146, 8, 4, cHover)
							bar(184, 8, 4, cHover)
						})
					}
				})
			ui.Row().
				Style(s.Height(24), s.Width(s.Fill), s.PaddingX(12), s.Gap(8), s.Align(s.Center)).
				Children(func() {
					bar(64, 8, 4, cElev)
					ui.Spacer().Style(s.Grow(1))
					bar(44, 8, 4, cElev)
					bar(72, 8, 4, cElev)
				})
		})
}

// workbench is the whole window once a folder is open.
func (a *App) workbench() {
	ui.Column().
		Style(s.Width(s.Fill), s.Height(s.Fill),
			s.Dynamic(func() s.Attr {
				if setBackgroundImage.Get() != "" {
					return s.Background(s.Transparent)
				}
				return s.Background(cFrame)
			})).
		Children(func() {
			// The title bar keeps its own theme tick so hover-previewing a
			// theme from its menu does not rebuild the menu's anchor button
			// and close the open submenu.
			ui.Dynamic(func() {
				chromeThemeTick.Get()
				a.titleBar()
			})
			// Like Zed and Winc's project window: the left tool stripe runs
			// the full height, and the bottom dock lives inside the editor
			// column so it only spans half the window instead of the whole
			// frame.
			ui.Dynamic(func() {
				themeVersion.Get()
				ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					if setShowStripe.Get() {
						a.leftStripe()
					}
					ui.Split(a.leftSize, a.leftIsland, a.centerArea).
						Gap(6).
						Limits(ui.SplitLimits{FirstMin: 200, FirstMax: 560}).
						Collapsed(func() bool { return !a.leftOpen.Get() }).
						Style(s.Grow(1), s.Height(s.Fill))
				})
				if setShowStatusBar.Get() {
					a.statusBar()
				}
			})
		})
	// Window shortcuts come from the editable shortcut registry; the
	// reactive scope re-registers them whenever a recording changes.
	ui.Dynamic(func() {
		shortcutRev.Get()
		a.registerWindowShortcuts()
	})
}

// centerArea is the editor column plus the right tool window stripe. The
// bottom panel is nested in editorColumn so it stops at the editor's edge
// and never runs under the sidebars.
func (a *App) centerArea() {
	ui.Row().Style(s.Height(s.Fill), s.Width(s.Fill)).Children(func() {
		ui.Split(a.rightSize, a.editorColumn, a.rightIsland).
			Gap(6).
			Limits(ui.SplitLimits{SecondMin: 220, SecondMax: 520}).
			Second().
			Collapsed(func() bool { return !a.rightOpen.Get() }).
			Style(s.Grow(1), s.Height(s.Fill))
		if setShowStripe.Get() {
			a.rightStripe()
		}
	})
}

// editorColumn stacks the editor island over the bottom dock, both
// clipped to the editor column width with an island gap between them.
func (a *App) editorColumn() {
	ui.SplitVertical(a.bottomSize, a.editorIsland, a.bottomArea).
		Second().
		Gap(6).
		Reset(240).
		Limits(ui.SplitLimits{FirstMin: 160, SecondMin: 120, SecondMax: 560}).
		Collapsed(func() bool { return !a.bottomOpen.Get() }).
		Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill))
}

// bottomArea wraps the bottom island in the 6px gutter of the editor
// column (no side padding: the editor island above is its left/right
// edge, like Winc's card placement).
func (a *App) bottomArea() {
	ui.Box().
		Style(s.Width(s.Fill), s.Height(s.Fill), s.PaddingBottom(6)).
		Children(func() { a.bottomIsland() })
}

// leftStripe is the column of tool window buttons at the left edge.
func (a *App) leftStripe() {
	ui.Column().
		Style(s.Width(44), s.Height(s.Fill), s.PaddingTop(6), s.PaddingBottom(6), s.Gap(2),
			s.Align(s.Center)).
		Children(func() {
			ui.Show(func() bool { return a.hiddenTools.Get()&bitProject == 0 }, func() {
				a.stripeButton("folder", func() bool {
					return a.leftOpen.Get() && a.leftTool.Get() == "project"
				}, "项目 (Ctrl+P)", func() { a.toggleLeft("project") })
			})
			ui.Show(func() bool { return a.hiddenTools.Get()&bitGit == 0 }, func() {
				a.stripeButton("git-branch", func() bool {
					return a.leftOpen.Get() && a.leftTool.Get() == "git"
				}, "版本控制", func() { a.toggleLeft("git") })
			})
			ui.Box().Style(s.Width(20), s.Height(1), s.Background(cBorderStrong), s.MarginTop(4), s.MarginBottom(4))
			ui.Show(func() bool { return a.hiddenTools.Get()&bitStructure == 0 }, func() {
				a.stripeButton("list-tree", func() bool {
					return a.leftOpen.Get() && a.leftTool.Get() == "structure"
				}, "结构", func() { a.toggleLeft("structure") })
			})
			ui.Box().
				Style(s.Width(32), s.Height(32), s.Radius(6), s.Align(s.Center), s.Justify(s.Center),
					s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), uiMotion).
				Tooltip("更多工具窗口").
				Menu(a.moreToolsMenu).
				Children(func() { iconEl("more-horizontal", 16, cTextMuted) })
			ui.Spacer().Style(s.Grow(1))
			ui.Show(func() bool { return a.hiddenTools.Get()&bitRun == 0 }, func() {
				a.stripeButton("play", func() bool {
					return a.bottomOpen.Get() && a.bottomTool.Get() == "run"
				}, "运行", func() { a.toggleBottom("run") })
			})
			ui.Show(func() bool { return a.hiddenTools.Get()&bitTerminal == 0 }, func() {
				a.stripeButton("square-terminal", func() bool {
					return a.bottomOpen.Get() && a.bottomTool.Get() == "terminal"
				}, "终端 (Ctrl+`)", a.toggleTerminal)
			})
			ui.Show(func() bool { return a.hiddenTools.Get()&bitDebug == 0 }, func() {
				a.stripeButton("bug", func() bool {
					return a.bottomOpen.Get() && a.bottomTool.Get() == "debug"
				}, "调试", func() { a.toggleBottom("debug") })
			})
			ui.Show(func() bool { return a.hiddenTools.Get()&bitProblems == 0 }, func() {
				a.stripeButton("circle-x", func() bool {
					return a.bottomOpen.Get() && a.bottomTool.Get() == "problems"
				}, "问题", func() { a.toggleBottom("problems") })
			})
			ui.Show(func() bool { return a.hiddenTools.Get()&bitGitBottom == 0 }, func() {
				a.stripeButton("git-branch", func() bool {
					return a.bottomOpen.Get() && a.bottomTool.Get() == "git"
				}, "Git", func() { a.toggleBottom("git") })
			})
		})
}

// moreToolsMenu lists the other tool windows at a button of the stripe.
func (a *App) moreToolsMenu(m *ui.Menu) {
	m.Item("项目").Shortcut(ui.Cmd, ui.KeyP).OnClick(func() { a.showLeft("project") })
	m.Item("版本控制").OnClick(func() { a.showLeft("git") })
	m.Item("结构").OnClick(func() { a.showLeft("structure") })
	m.Item("搜索").Shortcut(ui.Cmd|ui.Shift, ui.KeyF).OnClick(func() { a.showLeft("search") })
	m.Separator()
	m.Item("终端").Shortcut(ui.Alt, ui.KeyF12).OnClick(a.toggleTerminal)
	m.Item("运行").Shortcut(ui.Cmd, ui.KeyF5).OnClick(func() {
		a.bottomOpen.Set(true)
		a.bottomTool.Set("run")
	})
	m.Item("问题").Shortcut(ui.Cmd|ui.Shift, ui.KeyM).OnClick(func() {
		a.bottomOpen.Set(true)
		a.bottomTool.Set("problems")
		if t := a.activeTab(); t != nil {
			a.loadDiagnostics(t.path)
		}
	})
	m.Item("TODO 项").OnClick(func() {
		a.bottomOpen.Set(true)
		a.bottomTool.Set("todos")
	})
	m.Item("Git").OnClick(func() {
		a.bottomOpen.Set(true)
		a.bottomTool.Set("git")
	})
	m.Item("HTTP 客户端").OnClick(a.openHTTPTool)
	m.Item("数据库").OnClick(a.openDBTool)
	m.Item("调试").OnClick(a.openDebugTool)
	m.Separator()
	m.Item("通知").OnClick(func() { a.toggleRight("notifications") })
	m.Item("AI 助手").OnClick(func() { a.toggleRight("ai") })
}

// gitToolHeader is the title strip of the Version Control tool window:
// the Commit and Shelf (stash) tabs of JetBrains' commit tool window.
func (a *App) gitToolHeader() {
	ui.Row().
		Style(s.Height(34), s.Width(s.Fill), s.PaddingLeft(8), s.PaddingRight(6), s.Gap(4), s.Align(s.Center)).
		Children(func() {
			for _, tab := range [][2]string{{"commit", "提交"}, {"stash", "贮藏"}} {
				key, label := tab[0], tab[1]
				ui.Box().
					Style(s.Height(24), s.PaddingX(10), s.Radius(6), s.Align(s.Center), s.Justify(s.Center),
						s.Cursor(s.CursorPointer),
						s.Dynamic(func() s.Attr {
							if a.gitTab.Get() == key {
								return s.Background(cSelected)
							}
							return s.Background(s.Transparent)
						}),
						s.Hover(s.Background(cHover)), uiMotion).
					OnClick(func() { a.gitTab.Set(key) }).
					Children(func() {
						ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Medium),
							s.Dynamic(func() s.Attr {
								if a.gitTab.Get() == key {
									return s.TextColor(cTextStrong)
								}
								return s.TextColor(cTextMuted)
							}))
					})
			}
			ui.Spacer().Style(s.Grow(1))
			toolButton("refresh-cw", "刷新", false, func() { a.refreshGit() })
			toolButton("minus", "隐藏", false, func() { a.leftOpen.Set(false) })
		})
}

// leftIsland is the panel of the active tool window.
func (a *App) leftIsland() {
	titles := map[string]string{"project": "项目", "search": "搜索", "git": "版本控制", "structure": "结构"}
	island(true, func() {
		ui.Dynamic(func() {
			tool := a.leftTool.Get()
			if tool == "git" {
				a.gitToolHeader()
			} else {
				islandHeader(titles[tool], func() {
					switch tool {
					case "project":
						toolButton("file-plus", "新建文件", false, func() {
							if dir := a.selectedDir(); dir != "" {
								a.dlgTarget.Set(dir)
								a.dlgInput.Set("")
								a.newFileOpen.Set(true)
							}
						})
						toolButton("chevron-down", "全部展开", false, a.expandAll)
						toolButton("chevron-up", "全部折叠", false, a.collapseAll)
						toolButton("refresh-cw", "刷新", false, a.refreshProject)
					case "git":
						toolButton("refresh-cw", "刷新", false, func() { a.refreshGit() })
					case "search":
						toolButton("x", "清除", false, func() {
							a.searchQuery.Set("")
							a.searchHits.Set(nil)
						})
					}
					ui.Spacer().Style(s.Width(2))
					toolButton("minus", "隐藏", false, func() { a.leftOpen.Set(false) })
				})
			}
		})
		divider()
		ui.DynamicOn(func() string { return a.leftTool.Get() }, func(tool string) {
			switch tool {
			case "search":
				a.searchPanel()
			case "git":
				a.gitPanel()
			case "structure":
				ui.Dynamic(func() {
					a.tabs.Get()
					a.active.Get()
					a.structurePanel()
				})
			default:
				a.projectPanel()
			}
		})
	})
}

// selectedDir is the folder new files go to: the selected one, else its
// folder, else the project's root.
func (a *App) selectedDir() string {
	p := a.project.Peek()
	if p == nil {
		return ""
	}
	sel := a.selected.Peek()
	if sel == "" {
		return p.Root
	}
	for _, e := range flattenTree(a.tree.Peek()) {
		if e.Path == sel {
			if e.Dir {
				return e.Path
			}
			return parentDir(e.Path)
		}
	}
	return p.Root
}

// editorIsland wraps the editor area in its island.
func (a *App) editorIsland() {
	island(true, func() { a.editorArea() })
}

// bottomIsland is the Run / Problems / Terminal panel under the editor.
func (a *App) bottomIsland() {
	titles := map[string]string{"run": "运行", "problems": "问题", "terminal": "终端", "todos": "TODO", "git": "提交", "refs": "引用", "http": "HTTP 客户端", "database": "数据库", "debug": "调试"}
	island(true, func() {
		ui.Dynamic(func() {
			tool := a.bottomTool.Get()
			a.running.Get() // refresh the run window's stop button state
			ui.Row().
				Style(s.Height(34), s.Width(s.Fill), s.PaddingLeft(10), s.PaddingRight(6), s.Gap(2), s.Align(s.Center)).
				Children(func() {
					if tool == "terminal" {
						a.terminalTabStrip()
					} else {
						ui.Text(titles[tool]).
							Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(cTextSecond), s.LetterSpacing(0.2))
					}
					ui.Spacer().Style(s.Grow(1))
					switch tool {
					case "run":
						toolButton("play", "重新运行", false, a.run)
						toolButton("copy", "复制输出", false, a.copyRunOutput)
						toolButton("trash-2", "清除输出", false, a.clearRun)
						toolButton("square", "停止", !a.running.Get(), a.stopRun)
					case "problems":
						toolButton("refresh-cw", "刷新", false, func() {
							if t := a.activeTab(); t != nil {
								a.loadDiagnostics(t.path)
							}
						})
					case "todos":
						toolButton("refresh-cw", "重新扫描", false, a.refreshTodos)
					case "git":
						toolButton("refresh-cw", "刷新", false, func() { a.refreshGit() })
					}
					toolButton("chevron-down", "隐藏", false, func() { a.bottomOpen.Set(false) })
				})
		})
		divider()
		ui.DynamicOn(func() string { return a.bottomTool.Get() }, func(tool string) {
			switch tool {
			case "problems":
				ui.Dynamic(func() { a.problemsPanel() })
			case "terminal":
				a.terminalPanel()
			case "todos":
				a.todosPanel()
			case "git":
				a.gitPanel()
			case "refs":
				ui.Dynamic(func() { a.referencesPanel() })
			case "http":
				a.httpPanel()
			case "database":
				a.dbPanel()
			case "debug":
				a.debugPanel()
			default:
				ui.Dynamic(func() { a.runPanel() })
			}
		})
	})
}

// rightIsland is the panel of the right tool window.
func (a *App) rightIsland() {
	titles := map[string]string{"notifications": "通知", "agents": "任务", "ai": "AI 助手"}
	island(true, func() {
		ui.Dynamic(func() {
			tool := a.rightTool.Get()
			islandHeader(titles[tool], func() {
				toolButton("x", "关闭", false, func() { a.rightOpen.Set(false) })
			})
			divider()
			switch tool {
			case "agents":
				a.emptyRight("sparkles", "暂无运行中的代理任务", "在这里可以查看后台任务和代理的运行情况")
			case "ai":
				a.emptyRight("message-square", "向 Orbit 提问", "选中代码后可以让它解释、重构或补全")
			default:
				a.emptyRight("bell", "没有新的通知", "构建、测试和检查的结果会显示在这里")
			}
		})
	})
}

func (a *App) emptyRight(icon, title, hint string) {
	ui.Column().
		Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8), s.Padding(18)).
		Children(func() {
			iconEl(icon, 28, cTextFaint)
			ui.Text(title).Style(s.FontSize(12.5), s.TextColor(cTextMuted))
			ui.Text(hint).Style(s.FontSize(11.5), s.TextColor(cTextFaint), s.TextAlign(s.Center), s.MaxLines(2))
		})
}

// rightStripe is the column of buttons at the right edge.
func (a *App) rightStripe() {
	ui.Column().
		Style(s.Width(44), s.Height(s.Fill), s.PaddingTop(6), s.PaddingBottom(6), s.Gap(2), s.Align(s.Center)).
		Children(func() {
			a.stripeButton("bell", func() bool {
				return a.rightOpen.Get() && a.rightTool.Get() == "notifications"
			}, "通知", func() { a.toggleRight("notifications") })
		})
}

// divider is a hairline between two rows of the workbench.
func divider() {
	ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(cBorderSubtle))
}

// flattenTree lists every entry of the tree, depth first.
func flattenTree(entries []orbit.TreeEntry) []orbit.TreeEntry {
	var out []orbit.TreeEntry
	var walk func(list []orbit.TreeEntry)
	walk = func(list []orbit.TreeEntry) {
		for _, e := range sortedTree(list) {
			out = append(out, e)
			if e.Dir {
				walk(e.Children)
			}
		}
	}
	walk(entries)
	return out
}

func parentDir(p string) string {
	if idx := lastIndexAny(p, "/\\"); idx > 0 {
		return p[:idx]
	}
	return p
}

func lastIndexAny(s, chars string) int {
	for i := len(s) - 1; i >= 0; i-- {
		for _, c := range chars {
			if rune(s[i]) == c {
				return i
			}
		}
	}
	return -1
}
