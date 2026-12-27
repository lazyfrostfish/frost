package appui

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"orbit/internal/orbit"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// runPanel shows the output of the run configuration as an interactive
// console: a live terminal view when the run is backed by a pseudo terminal
// (typing goes directly into the program by clicking the output), plus a
// line-buffered output fallback and a status strip. The header strip is bound
// to a.running/a.runExit; the body (console or output lines) is built in an
// inner Dynamic so streamed lines do not rebuild the console element or the
// stdin input (which would drop their focus).
func (a *App) runPanel() {
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Background(cFrame)).Children(func() {
		ui.Dynamic(func() {
			running := a.running.Get()
			exit := a.runExit.Get()
			sess := a.currentRunConsole()
			hasConsole := false
			if sess != nil {
				sess.mu.Lock()
				hasConsole = sess.widget != nil
				sess.mu.Unlock()
			}
			ui.Dynamic(func() {
				a.runPanelBody(running, exit, sess, hasConsole)
			})
		})
	})
}

// runPanelBody is the run panel under its reactive state: the empty hint,
// the live PTY console with the status strip, or the line output with the
// status strip and the stdin row while running.
func (a *App) runPanelBody(running bool, exit int, sess *runPtySession, hasConsole bool) {
	lines := a.runLines()
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Background(cFrame)).Children(func() {
		if len(lines) == 0 && !running && !hasConsole {
			ui.Column().
				Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(9)).
				Children(func() {
					ui.Box().
						Style(s.Width(42), s.Height(42), s.Radius(12), s.Background(cElev),
							s.BorderWidth(1), s.BorderColor(cBorderSubtle), s.Align(s.Center), s.Justify(s.Center)).
						Children(func() { iconEl("play", 20, cSuccess) })
					ui.Text("运行控制台").Style(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(cTextSecond))
					ui.Text("按 "+ui.ShortcutText(ui.Cmd, ui.KeyF5)+" 运行当前文件或配置，输出会实时显示在这里").
						Style(s.FontSize(11.5), s.TextColor(cTextMuted))
					ui.Box().Style(s.Height(4))
					ui.Row().
						Style(s.Height(30), s.PaddingX(14), s.Radius(8), s.Background(cAccent), s.Gap(6), s.Align(s.Center),
							s.Justify(s.Center), s.Cursor(s.CursorPointer), s.Hover(s.Background(cAccentHover)), motionFast).
						OnClick(a.run).
						Children(func() {
							iconEl("play", 12, cWhite)
							ui.Text("运行当前文件").Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(cWhite))
						})
				})
			return
		}

		// a run backed by a pseudo terminal renders its live terminal view:
		// typing goes straight into the program by clicking the console.
		if hasConsole && sess != nil {
			ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).
				ContextMenu(func(m *ui.Menu) {
					m.Item("复制全部输出").Shortcut(ui.Cmd, ui.KeyC).OnClick(a.copyRunOutput)
					m.Separator()
					m.Item("重新运行").Shortcut(ui.Cmd, ui.KeyF5).OnClick(a.run)
					m.Item("清除屏幕").OnClick(a.clearRun)
				}).
				Children(func() {
					ui.Box().
						Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.PaddingLeft(10), s.PaddingRight(8),
							s.PaddingTop(8), s.PaddingBottom(6), s.Background(editorBg())).
						Children(func() { a.runConsoleView(sess) })
					a.runStatusStrip(running, exit, lines, true)
				})
			return
		}

		a.runStatusStrip(running, exit, lines, false)

		// selectable output region
		ui.ScrollView().
			Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Background(cFrame)).
			Selectable().
			ContextMenu(func(m *ui.Menu) {
				m.Item("复制全部输出").Shortcut(ui.Cmd, ui.KeyC).OnClick(a.copyRunOutput)
				m.Separator()
				m.Item("重新运行").Shortcut(ui.Cmd, ui.KeyF5).OnClick(a.run)
				m.Item("清除输出").OnClick(a.clearRun)
			}).
			Children(func() {
				ui.Column().
					Style(s.Width(s.Fill), s.PaddingLeft(12), s.PaddingRight(14), s.PaddingTop(8), s.PaddingBottom(10), s.Gap(1)).
					Children(func() {
						ui.For(func() []orbit.RunLine {
							a.runVersion.Get()
							return a.runLines()
						}, func(l orbit.RunLine) string { return l.Stream + l.Text }, func(l orbit.RunLine) {
							prefix := " "
							prefixColor := cTextFaint
							color := cText
							switch l.Stream {
							case "stderr":
								prefix = "✕"
								prefixColor = cDanger
								color = cDanger
							case "system":
								prefix = "•"
								prefixColor = cLink
								color = cTextMuted
							case "input":
								prefix = "›"
								prefixColor = cAccent
								color = cAccent
							}
							ui.Row().
								Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(8), s.PaddingY(1),
									s.Dynamic(func() s.Attr {
										if l.Stream == "system" || l.Stream == "stderr" {
											return s.Background(s.Transparent)
										}
										return s.Background(s.Transparent)
									})).
								Children(func() {
									ui.Text(prefix).
										Style(s.FontSize(11), s.Font(fontMono), s.TextColor(prefixColor), s.Width(12), s.NoWrap(true), s.Shrink(0))
									ui.Text(l.Text).
										Style(s.FontSize(12.5), s.Font(fontMono), s.TextColor(color), s.LineHeight(1.5),
											s.Grow(1), s.MinWidth(0))
								})
						})
						if running {
							ui.Row().
								Style(s.Width(s.Fill), s.Gap(8), s.PaddingTop(4), s.Align(s.Center)).
								Children(func() {
									ui.Box().Style(s.Width(12))
									ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(cAccent))
									ui.Text("进程运行中…").Style(s.FontSize(11.5), s.Font(fontMono), s.TextColor(cTextFaint))
								})
						}
					})
			})

		// interactive stdin row for the line-buffered fallback (when no
		// pseudo terminal could be created); only while a process runs.
		if running {
			ui.Row().
				Style(s.Height(36), s.Width(s.Fill), s.PaddingLeft(12), s.PaddingRight(10), s.Gap(8), s.Align(s.Center),
					s.Background(cIsland), s.BorderWidth(1, 0, 0, 0), s.BorderColor(cBorderSubtle)).
				Children(func() {
					ui.Text("›").Style(s.FontSize(14), s.Font(fontMono), s.TextColor(cAccent), s.Width(12), s.Shrink(0))
					ui.Box().
						Style(s.Grow(1), s.Height(26), s.Radius(6), s.Background(cInput), s.BorderWidth(1),
							s.BorderColor(cBorder), s.PaddingX(8), s.Align(s.Center)).
						Children(func() {
							ui.TextInputBase(a.runInput).
								Placeholder("输入内容后回车发送到程序标准输入…").
								OnSubmit(a.sendRunInput).
								Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Height(22), s.Padding(0),
									s.FontSize(12), s.Font(fontMono), s.TextColor(cText), s.Background(s.Transparent), s.BorderWidth(0))
						})
					ui.Row().
						Style(s.Height(26), s.PaddingX(10), s.Radius(6), s.Gap(5), s.Align(s.Center), s.Justify(s.Center),
							s.Background(cAccent), s.Cursor(s.CursorPointer), s.Hover(s.Background(cAccentHover)), motionFast).
						OnClick(a.sendRunInput).
						Children(func() {
							iconEl("corner-down-right", 12, cWhite)
							ui.Text("发送").Style(s.FontSize(11.5), s.TextColor(cWhite))
						})
				})
		}
	})
}

// runStatusInfo is the run status strip's state dot, label colour and text.
type runStatusInfo struct {
	dot   s.Color
	color s.Color
	label string
}

// runStatusStrip is the thin status line above the run output: run state,
// a hint for the console type and the line count.
func (a *App) runStatusStrip(running bool, exit int, lines []orbit.RunLine, live bool) {
	cur, hint := runStatusFor(running, exit, live)
	ui.Row().
		Style(s.Height(30), s.Width(s.Fill), s.MinWidth(0), s.PaddingLeft(12), s.PaddingRight(10), s.Gap(8), s.Align(s.Center),
			s.Background(cFrame), s.BorderWidth(0, 0, 1, 0), s.BorderColor(cBorderSubtle)).
		Children(func() {
			iconEl("terminal", 13, cTextMuted)
			ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Shrink(0), s.Background(cur.dot))
			ui.Text(cur.label).Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(cur.color),
				s.NoWrap(true), s.Shrink(0))
			ui.Text(hint).Style(s.FontSize(11), s.TextColor(cTextFaint), s.NoWrap(true), s.Ellipsis("…"),
				s.Grow(1), s.MinWidth(0))
			if !live {
				ui.Text(fmt.Sprintf("%d 行", len(lines))).Style(s.FontSize(11), s.TextColor(cTextFaint),
					s.NoWrap(true), s.Shrink(0))
			}
		})
}

// runStatusFor decides the status strip's look and hint for the run state.
// A running process shows "运行中"; a finished one shows "已退出" or the
// non-zero exit code in the danger colour. The hint matches the console
// type: a PTY console is typed into directly, the plain fallback uses the
// stdin row while running.
func runStatusFor(running bool, exit int, live bool) (runStatusInfo, string) {
	st := runStatusInfo{dot: cSuccess, color: cTextSecond, label: "已退出"}
	hint := "右键输出可复制全部文本，或点击工具栏复制按钮"
	switch {
	case running:
		st.dot, st.label = cWarning, "运行中"
		if live {
			hint = "程序正在终端中运行，点击控制台即可键入输入；右键可复制、清屏或重新运行"
		} else {
			hint = "程序正在运行，可在下方输入并回车发送到标准输入"
		}
	case exit != 0:
		st.dot, st.color, st.label = cDanger, cDanger, fmt.Sprintf("退出码 %d", exit)
		if live {
			hint = "进程已退出，可按 F5 或右键重新运行；右键可复制或清除屏幕"
		}
	case live:
		hint = "进程已退出，可按 F5 或右键重新运行；右键可复制或清除屏幕"
	}
	return st, hint
}

// problemsPanel lists what the analyzers reported for the project.
func (a *App) problemsPanel() {
	items := a.problems.Get()
	ui.Column().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		if len(items) == 0 {
			ui.Column().
				Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).
				Children(func() {
					iconEl("circle-check", 26, cSuccess)
					ui.Text("没有检测到问题").Style(s.FontSize(12.5), s.TextColor(cTextMuted))
				})
			return
		}
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.Padding(6)).Children(func() {
			ui.For(func() []orbit.IssueInfo {
				return a.problems.Get()
			}, func(i orbit.IssueInfo) string { return fmt.Sprintf("%s:%d:%s", i.Path, i.Line, i.Message) }, func(i orbit.IssueInfo) {
				icon := "circle-alert"
				color := cWarning
				if strings.EqualFold(i.Severity, "error") {
					icon = "circle-x"
					color = cDanger
				}
				ui.Row().
					Style(s.Height(26), s.Width(s.Fill), s.Radius(6), s.PaddingX(6), s.Gap(8), s.Align(s.Center),
						s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), uiMotion).
					Tooltip(i.Path).
					OnClick(func() {
						a.openFile(i.Path)
						if t := a.activeTab(); t != nil && t.st != nil {
							t.st.GoTo(editorPos(i.Line, i.Col))
						}
					}).
					Children(func() {
						iconEl(icon, 13, color)
						ui.Text(i.Message).Style(s.FontSize(12), s.TextColor(cText), s.Ellipsis("…"), s.NoWrap(true))
						ui.Spacer().Style(s.Grow(1))
						ui.Text(fmt.Sprintf("%s:%d", baseName(i.Rel), i.Line)).
							Style(s.FontSize(11.5), s.TextColor(cTextFaint))
					})
			})
		})
	})
}

// searchPanel is the Search tool window: the query and its matches.
func (a *App) searchPanel() {
	ui.Column().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Row().
			Style(s.Height(30), s.Width(s.Fill), s.Gap(6), s.PaddingLeft(8), s.PaddingRight(8), s.Align(s.Center)).
			Children(func() {
				ui.Box().
					Style(s.Grow(1), s.Height(24), s.Radius(5), s.Background(cInput), s.PaddingX(6), s.Align(s.Center)).
					Children(func() {
						ui.TextInputBase(a.searchQuery).
							Placeholder("在项目中搜索").
							OnSubmit(a.search).
							AutoFocus().
							Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Height(22), s.Padding(0),
								s.FontSize(12), s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(cText))
					})
				ui.Box().
					Style(s.Width(24), s.Height(24), s.Radius(5), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
						s.Dynamic(func() s.Attr {
							if a.searchCase.Get() {
								return s.Background(cSelected)
							}
							return s.Background(s.Transparent)
						}),
						s.Hover(s.Background(cHover)), uiMotion).
					Tooltip("区分大小写").
					OnClick(func() {
						a.searchCase.Update(func(v bool) bool { return !v })
						a.search()
					}).
					Children(func() {
						iconEl("case-sensitive", 14, cTextSecond)
					})
				searchToggle(a.searchWord, "whole-word", "全词匹配", a.search)
				searchToggle(a.searchRegex, "command", "正则表达式", a.search)
			})
		divider()
		ui.Show(func() bool { return len(a.panelSearch.hits.Get()) > 0 }, func() {
			ui.Row().
				Style(s.Height(26), s.Width(s.Fill), s.PaddingLeft(10), s.PaddingRight(8), s.Align(s.Center)).
				Children(func() {
					ui.Text(func() string { return fmt.Sprintf("%d 个结果", len(a.panelSearch.hits.Get())) }).
						Style(s.FontSize(11), s.TextColor(cTextFaint))
				})
		})
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.Padding(6)).Children(func() {
			ui.Show(func() bool { return len(a.panelSearch.hits.Get()) == 0 }, func() {
				ui.Text("没有匹配的结果").
					Style(s.FontSize(12), s.TextColor(cTextFaint), s.Padding(8))
			}, func() {
				ui.For(a.panelSearch.hits.Get, func(h orbit.SearchHit) string { return fmt.Sprintf("%s:%d:%d", h.Path, h.Line, h.Col) }, func(h orbit.SearchHit) {
					ui.Row().
						Style(s.Height(26), s.Width(s.Fill), s.Radius(6), s.PaddingX(6), s.Gap(6), s.Align(s.Center),
							s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), uiMotion).
						Tooltip(h.Path).
						OnClick(func() {
							a.openFile(h.Path)
							if t := a.activeTab(); t != nil && t.st != nil {
								t.st.GoTo(editorPos(h.Line, h.Col))
							}
						}).
						Children(func() {
							iconEl(fileIconName(baseName(h.Rel)), 13, cLink)
							ui.Column().Style(s.Grow(1), s.Gap(1)).Children(func() {
								ui.Text(baseName(h.Rel)).
									Style(s.FontSize(12), s.TextColor(cText), s.NoWrap(true), s.Ellipsis("…"))
								searchHitSnippet(h)
							})
							ui.Text(fmt.Sprint(h.Line)).Style(s.FontSize(11), s.TextColor(cTextFaint))
						})
				})
			})
		})
	})
}

// gitPanel is the Commit tool window, styled after JetBrains' Commit
// tool window: a toolbar, grouped file changes with checkboxes, and the
// commit message area at the bottom.
func (a *App) gitPanel() {
	// refresh once per project: the Effect depends on the project only,
	// not on gitDet, so the writes of refreshGit do not re-trigger it.
	ui.Effect(func() {
		a.project.Get()
		a.refreshGit()
	})
	ui.Dynamic(func() {
		a.gitTab.Get()
		d := a.gitDet.Get()
		ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
			if !d.IsGit {
				ui.Column().
					Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).
					Children(func() {
						iconEl("git-branch", 26, cTextFaint)
						ui.Text("这个项目没有使用 Git").Style(s.FontSize(12.5), s.TextColor(cTextMuted))
						ui.Text("打开文件夹后，Git 操作会显示在这里").
							Style(s.FontSize(11.5), s.TextColor(cTextFaint))
					})
				return
			}
			if a.gitTab.Get() == "stash" {
				ui.Column().
					Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).
					Children(func() {
						iconEl("archive", 24, cTextFaint)
						ui.Text("暂无贮藏的更改").Style(s.FontSize(12.5), s.TextColor(cTextMuted))
						ui.Text("使用 git stash 暂藏当前的更改").Style(s.FontSize(11.5), s.TextColor(cTextFaint))
					})
				return
			}
			// toolbar: branch and the git actions
			ui.Row().
				Style(s.Height(32), s.Width(s.Fill), s.Gap(2), s.PaddingLeft(8), s.PaddingRight(6), s.Align(s.Center)).
				Children(func() {
					ui.Row().
						Style(s.Height(24), s.PaddingX(6), s.Radius(5), s.Gap(4), s.Align(s.Center),
							s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), uiMotion).
						Tooltip("切换分支").
						Menu(func(m *ui.Menu) { a.gitBranchMenu(m) }).
						Children(func() {
							iconEl("git-branch", 13, cTextMuted)
							ui.Text(d.Branch).Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(cText))
							iconEl("chevron-down", 10, cTextFaint)
						})
					ui.Spacer().Style(s.Grow(1))
					a.blameToolbarButton()
					toolButton("refresh-cw", "刷新", a.gitBusy.Get(), func() { a.refreshGit() })
					toolButton("check", "全部暂存", a.gitBusy.Get(), func() {
						a.gitRun("全部暂存", a.svc.GitStageAll)
					})
					toolButton("undo-2", "全部取消", a.gitBusy.Get(), func() {
						a.gitRun("全部取消", a.svc.GitUnstageAll)
					})
					toolButton("arrow-up", "推送", a.gitBusy.Get(), func() { a.gitRun("推送", func() error { return a.svc.GitPush(context.Background()) }) })
					toolButton("arrow-down", "拉取", a.gitBusy.Get(), func() { a.gitRun("拉取", func() error { return a.svc.GitPull(context.Background()) }) })
				})
			divider()

			// grouped file changes
			ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.PaddingTop(4), s.PaddingBottom(4)).Children(func() {
				if len(d.Staged) == 0 && len(d.Unstaged) == 0 && len(d.Untracked) == 0 {
					ui.Column().
						Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8), s.Padding(14)).
						Children(func() {
							iconEl("check", 22, cSuccess)
							ui.Text("工作区是干净的").Style(s.FontSize(12.5), s.TextColor(cTextMuted))
						})
					commits := a.gitLog.Get()
					if len(commits) > 0 {
						graph := buildCommitGraph(commits)
						ui.Column().Style(s.Width(s.Fill), s.Gap(2), s.MarginTop(4), s.PaddingX(6)).Children(func() {
							ui.Text("最近提交").Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(cTextMuted), s.PaddingLeft(4), s.PaddingBottom(2))
							for i, c := range commits {
								c := c
								row := graph[i]
								ui.Row().
									Style(s.Width(s.Fill), s.PaddingX(6), s.PaddingY(3), s.Radius(6), s.Gap(4), s.Hover(s.Background(cHover)), uiMotion).
									Tooltip(c.Hash + " · " + c.Author + " · " + c.When).
									Children(func() {
										graphRowEl(row)
										ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
											ui.Row().Style(s.Width(s.Fill), s.Gap(5), s.Align(s.Center)).Children(func() {
												ui.Text(c.Subject).Style(s.Grow(1), s.MinWidth(0), s.FontSize(12), s.TextColor(cText), s.NoWrap(true), s.Ellipsis("…"))
												if c.Refs != "" {
													ui.Row().Style(s.Height(16), s.PaddingX(5), s.Radius(4), s.Background(s.RGBA(255, 255, 255, 0.08)), s.Align(s.Center)).
														Children(func() {
															ui.Text(c.Refs).Style(s.FontSize(9.5), s.TextColor(cLink), s.NoWrap(true), s.Ellipsis("…"), s.MaxWidth(110))
														})
												}
											})
											ui.Text(c.Hash+" · "+c.Author+" · "+c.When).
												Style(s.FontSize(10.5), s.TextColor(cTextFaint), s.NoWrap(true), s.Ellipsis("…"))
										})
									})
							}
						})
					}
				} else {
					a.gitFileGroup("staged", "已暂存", d.Staged, true)
					a.gitFileGroup("changed", "更改", d.Unstaged, false)
					a.gitFileGroup("untracked", "未跟踪的文件", d.Untracked, false)
				}
			})
			divider()

			// commit area: message + commit buttons
			ui.Column().
				Style(s.Width(s.Fill), s.PaddingLeft(10), s.PaddingRight(10), s.PaddingTop(8), s.PaddingBottom(8), s.Gap(8)).
				Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
						gitCheck(len(d.Staged) > 0 && len(d.Unstaged) == 0 && len(d.Untracked) == 0)
						ui.Text("修改").Style(s.FontSize(11.5), s.TextColor(cTextSecond))
						ui.Text(func() string {
							n := len(d.Staged) + len(d.Unstaged) + len(d.Untracked)
							if n == 0 {
								return ""
							}
							return fmt.Sprintf("· %d 个文件", n)
						}).Style(s.FontSize(11), s.TextColor(cTextFaint))
					})
					ui.Box().
						Style(s.Width(s.Fill), s.Height(96), s.Radius(8), s.Background(cInput), s.BorderWidth(1), s.BorderColor(cBorder), s.Overflow(s.Clip)).
						Children(func() {
							ui.TextAreaBase(a.gitMsg).
								Placeholder("提交消息").
								Lines(3, 6).
								OnSubmit(a.gitCommit).
								Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Padding(7), s.Radius(8),
									s.Background(s.Transparent), s.FontSize(12), s.TextColor(cText), s.BorderWidth(0))
						})
					ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
						primaryButton("提交", func() { a.gitCommit() })
						ui.Button("提交并推送…").
							OnClick(func() { a.gitCommitPush() }).
							Disabled(func() bool { return a.gitBusy.Get() })
						ui.Spacer().Style(s.Grow(1))
						ui.Box().
							Style(s.Width(26), s.Height(26), s.Radius(6), s.Align(s.Center), s.Justify(s.Center),
								s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), uiMotion).
							Tooltip("Git 设置").
							Menu(func(m *ui.Menu) {
								m.Item("刷新状态").OnClick(func() { a.refreshGit() })
								m.Item("新建分支…").OnClick(func() { a.newBranchOpen.Set(true) })
								m.Separator()
								m.Item("打开设置").OnClick(func() { a.openSettings("features") })
							}).
							Children(func() { iconEl("settings", 14, cTextMuted) })
					})
				})
		})
	})
}

// gitFileGroup is one collapsible group of changed files in the commit
// tool window.
func (a *App) gitFileGroup(key, title string, files []orbit.GitFile, staged bool) {
	if len(files) == 0 {
		return
	}
	ck := "gitcol:" + key
	open := !a.expanded.Has(ck)
	ui.Column().Style(s.Width(s.Fill), s.Gap(0), s.MarginBottom(2)).Children(func() {
		ui.Row().
			Style(s.Height(28), s.Width(s.Fill), s.PaddingLeft(6), s.PaddingRight(8), s.Gap(6), s.Align(s.Center),
				s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), uiMotion).
			OnClick(func() {
				if open {
					a.expanded.Add(ck)
				} else {
					a.expanded.Delete(ck)
				}
				a.bump()
			}).
			Children(func() {
				iconEl(chevronName(open), 11, cTextMuted)
				gitCheck(true)
				ui.Text(title).Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(cTextSecond))
				ui.Text(fmt.Sprintf("%d 个文件", len(files))).Style(s.FontSize(11), s.TextColor(cTextFaint))
			})
		if !open {
			return
		}
		for _, f := range files {
			f := f
			ui.Row().
				Style(s.Height(26), s.Width(s.Fill), s.Radius(6), s.PaddingLeft(28), s.PaddingRight(8), s.Gap(6),
					s.Align(s.Center), s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), uiMotion).
				Tooltip(f.Path).
				OnClick(func() { a.openFile(f.Path) }).
				Children(func() {
					// checkbox: clicking toggles the file's staged state
					ui.Box().
						Style(s.Width(16), s.Height(16), s.Align(s.Center), s.Justify(s.Center)).
						OnClick(func() {
							if staged {
								a.gitRun("取消暂存", func() error { return a.svc.GitUnstage(f.Rel) })
							} else {
								a.gitRun("暂存", func() error { return a.svc.GitStage(f.Rel) })
							}
						}).
						Children(func() { gitCheck(staged) })
					ic := expuiPath(treeFileIcon(filepath.Base(f.Rel)))
					ui.Box().
						Style(s.Width(16), s.Height(16), s.Align(s.Center), s.Justify(s.Center)).
						Children(func() { iconEl(ic, 16, cTextMuted) })
					nameColor := cText
					switch gitStatusKind(f.Status) {
					case "added":
						nameColor = cSuccess
					case "deleted":
						nameColor = cTextMuted
					case "modified":
						nameColor = cLink
					case "untracked":
						nameColor = cDanger
					}
					ui.Text(baseName(f.Rel)).
						Style(s.Grow(1), s.FontSize(12), s.TextColor(nameColor), s.NoWrap(true), s.Ellipsis("…"))
					dir := ""
					if n := len(baseName(f.Rel)); n < len(f.Rel) {
						dir = f.Rel[:len(f.Rel)-n]
					}
					if dir != "" {
						ui.Text(dir).
							Style(s.FontSize(10.5), s.TextColor(cTextFaint), s.NoWrap(true), s.Ellipsis("…"), s.MaxWidth(110))
					}
					ui.ButtonBase().Label("查看差异 "+f.Rel).Tooltip("查看差异").
						Style(s.Width(22), s.Height(22), s.Radius(radiusXS), s.Cursor(s.CursorPointer),
							s.Hover(s.Background(cHover)), uiMotionFast).
						OnClick(func() { a.openGitDiff(f.Rel, staged) }).
						Children(func() { iconEl("git-pull-request", 13, cTextMuted) })
					if !staged {
						lspIconBtn("trash-2", "丢弃更改", func() {
							a.gitRun("丢弃更改", func() error { return a.svc.GitDiscard(f.Rel) })
						}).Disabled(func() bool { return a.gitBusy.Get() })
					}
				})
		}
	})
}

// gitCheck draws a small checkbox used by the commit tool window.
func gitCheck(checked bool) ui.Element {
	if checked {
		return ui.Box().
			Style(s.Width(14), s.Height(14), s.Radius(3), s.Background(cAccent), s.Align(s.Center), s.Justify(s.Center)).
			Children(func() { iconEl("check", 10, cWhite) })
	}
	return ui.Box().
		Style(s.Width(14), s.Height(14), s.Radius(3), s.Background(s.Transparent),
			s.BorderWidth(1), s.BorderColor(cBorderStrong))
}

// gitStatusKind folds a porcelain status into added/modified/deleted/untracked.
func gitStatusKind(status string) string {
	code := byte(' ')
	if len(status) > 0 {
		code = status[0]
	}
	if len(status) >= 2 && (code == ' ' || code == '?') && status[1] != ' ' && status[1] != '?' {
		code = status[1]
	}
	switch code {
	case 'A':
		return "added"
	case 'D':
		return "deleted"
	case '?':
		return "untracked"
	}
	return "modified"
}

// gitCommitPush commits the staged changes and pushes the branch.
func (a *App) gitCommitPush() {
	msg := strings.TrimSpace(a.gitMsg.Peek())
	if msg == "" {
		a.toast("请输入提交说明")
		return
	}
	if len(a.gitDet.Peek().Staged) == 0 {
		a.toast("没有已暂存的更改")
		return
	}
	if a.gitBusy.Peek() {
		return
	}
	a.gitBusy.Set(true)
	go func() {
		err := a.svc.GitCommit(msg)
		if err == nil {
			err = a.svc.GitPush(context.Background())
		}
		if err == nil {
			postUI(func() {
				a.gitMsg.Set("")
				a.gitBusy.Set(false)
				a.refreshGit()
				a.toast("提交并推送已完成")
			})
		} else {
			a.notifyError(err)
			postUI(func() { a.gitBusy.Set(false) })
		}
	}()
}

// gitSection is one block of the git panel: its header and its rows.
func (a *App) gitSection(title string, files []orbit.GitFile, staged bool) {
	if len(files) == 0 {
		return
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(2), s.MarginBottom(6)).Children(func() {
		ui.Row().
			Style(s.Height(26), s.Width(s.Fill), s.PaddingLeft(8), s.PaddingRight(6), s.Gap(6), s.Align(s.Center)).
			Children(func() {
				ui.Text(title).
					Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(cTextSecond), s.LetterSpacing(0.2))
				ui.Text(fmt.Sprint(len(files))).Style(s.FontSize(11), s.TextColor(cTextFaint))
				ui.Spacer().Style(s.Grow(1))
				lspIconBtn("refresh-cw", "刷新", func() { a.refreshGit() })
			})
		for _, f := range files {
			f := f
			ui.Row().
				Style(s.Height(26), s.Width(s.Fill), s.Radius(6), s.PaddingX(8), s.Gap(8), s.Align(s.Center),
					s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), uiMotion).
				Tooltip(f.Path).
				OnClick(func() { a.openFile(f.Path) }).
				Children(func() {
					label, color := gitBadge(f.Status)
					ui.Text(label).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(color), s.Width(14))
					ui.Text(f.Rel).Style(s.FontSize(12), s.TextColor(cText), s.NoWrap(true), s.Ellipsis("…"))
					ui.Spacer().Style(s.Grow(1))
					if staged {
						lspIconBtn("minus", "取消暂存", func() { a.gitRun("取消暂存", func() error { return a.svc.GitUnstage(f.Rel) }) }).
							Disabled(func() bool { return a.gitBusy.Get() })
					} else {
						lspIconBtn("plus", "暂存", func() { a.gitRun("暂存", func() error { return a.svc.GitStage(f.Rel) }) }).
							Disabled(func() bool { return a.gitBusy.Get() })
					}
				})
		}
	})
}

// gitBadge maps a porcelain status code to the badge shown before a file.
func gitBadge(status string) (string, s.Color) {
	code := byte(' ')
	if len(status) > 0 {
		code = status[0]
	}
	if len(status) >= 2 && (code == ' ' || code == '?') && status[1] != ' ' && status[1] != '?' {
		code = status[1]
	}
	switch code {
	case 'A':
		return "A", cSuccess
	case 'D':
		return "D", cDanger
	case 'R', 'C':
		return string(code), cLink
	case '?':
		return "U", cSuccess
	case ' ':
		return "M", cWarning
	}
	return "M", cWarning
}

// gitCommit commits the staged changes with the message in the field.
func (a *App) gitCommit() {
	msg := strings.TrimSpace(a.gitMsg.Peek())
	if msg == "" {
		a.toast("请输入提交说明")
		return
	}
	if len(a.gitDet.Peek().Staged) == 0 {
		a.toast("没有已暂存的更改")
		return
	}
	text := strings.TrimSpace(a.gitMsg.Peek())
	a.gitRun("提交", func() error {
		return a.svc.GitCommit(text)
	})
}

// gitRun runs one git command in the background and refreshes the panel
// when it settles; the message is the success toast, empty for none.
func (a *App) gitRun(done string, run func() error) {
	if a.gitBusy.Peek() {
		return
	}
	a.gitBusy.Set(true)
	go func() {
		err := run()
		st := a.svc.Refresh()
		postUI(func() {
			a.tree.Set(st.Tree)
			if err == nil {
				if done == "提交" {
					a.gitMsg.Set("")
				}
				a.toast(done + " 已完成")
				a.refreshGit()
				return
			}
			a.gitBusy.Set(false)
			a.errorToast(err)
		})
	}()
}

// refreshGit reads the working tree status and publishes it, together
// with the branch list and recent commits of the repository. The git
// child processes run off the UI thread, so opening a project or
// refreshing never blocks a frame; results of an older refresh are
// discarded when a newer one started or the project changed.
func (a *App) refreshGit() {
	gen := a.gitGen.Add(1)
	root := ""
	if p := a.project.Peek(); p != nil {
		root = p.Root
	}
	if root == "" {
		a.gitBusy.Set(false)
		a.gitDet.Set(orbit.GitDetailed{})
		a.git.Set(orbit.GitInfo{})
		a.gitBranches.Set(nil)
		a.gitLog.Set(nil)
		return
	}
	a.gitBusy.Set(true)
	go func() {
		det := a.svc.GitStatusDetailed()
		trace("git detailed ready")
		postUI(func() {
			if a.gitGen.Load() != gen {
				return
			}
			if p := a.project.Peek(); p == nil || p.Root != root {
				return
			}
			a.gitDet.Set(det)
			a.git.Set(gitInfoOf(det))
			a.gitBusy.Set(false)
			if !det.IsGit {
				a.gitBranches.Set(nil)
				a.gitLog.Set(nil)
			}
			a.refreshDiffBases()
		})
		if !det.IsGit || a.gitGen.Load() != gen {
			return
		}
		branches, _ := a.svc.GitBranches()
		log := a.svc.GitLog(30)
		trace("git branches/log ready")
		postUI(func() {
			if a.gitGen.Load() != gen {
				return
			}
			if p := a.project.Peek(); p == nil || p.Root != root {
				return
			}
			a.gitBranches.Set(branches)
			a.gitLog.Set(log)
		})
	}()
}

// checkoutBranch switches the repository to another local branch.
func (a *App) checkoutBranch(name string) {
	name = strings.TrimSpace(name)
	if name == "" || name == a.gitDet.Peek().Branch {
		return
	}
	a.gitRun("切换分支", func() error {
		_, err := a.svc.GitSwitchBranch(name)
		return err
	})
}

// currentBranch returns the branch shown in the git widgets, preferring
// the live status over the project snapshot.
func (a *App) currentBranch() string {
	if d := a.gitDet.Get(); d.IsGit && d.Branch != "" {
		return d.Branch
	}
	if p := a.project.Get(); p != nil {
		return p.Branch
	}
	return ""
}

// currentBranchPeek is currentBranch without reactive subscription; for
// one-off tooltip text computed while a component is being built.
func (a *App) currentBranchPeek() string {
	if d := a.gitDet.Peek(); d.IsGit && d.Branch != "" {
		return d.Branch
	}
	if p := a.project.Peek(); p != nil {
		return p.Branch
	}
	return ""
}

// gitBranchMenu fills a menu with the local branches and the new-branch
// action; selecting a branch switches to it.
func (a *App) gitBranchMenu(m *ui.Menu) {
	cur := a.currentBranch()
	branches := a.gitBranches.Get()
	if len(branches) == 0 {
		m.Item("没有可切换的分支").Disabled(true)
	} else {
		for _, b := range branches {
			b := b
			m.Item(b).Checked(b == cur).OnClick(func() { a.checkoutBranch(b) })
		}
	}
	m.Separator()
	m.Item("新建分支…").OnClick(func() { a.newBranchOpen.Set(true) })
}

// createBranch creates a branch and switches to it.
func (a *App) createBranch(name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	a.gitRun("新建分支", func() error { return a.svc.GitCreateBranch(name) })
}

// searchToggle is one toggle button of the search panel's option row.
func searchToggle(sig *ui.Signal[bool], icon, tip string, onToggle func()) {
	ui.Box().
		Style(s.Width(24), s.Height(24), s.Radius(5), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
			s.Dynamic(func() s.Attr {
				if sig.Get() {
					return s.Background(cSelected)
				}
				return s.Background(s.Transparent)
			}),
			s.Hover(s.Background(cHover)), uiMotion).
		Tooltip(tip).
		OnClick(func() {
			sig.Update(func(v bool) bool { return !v })
			onToggle()
		}).
		Children(func() {
			iconEl(icon, 14, cTextSecond)
		})
}

// gitInfoOf folds a detailed status back into the flat widget info.
func gitInfoOf(d orbit.GitDetailed) orbit.GitInfo {
	if !d.IsGit {
		return orbit.GitInfo{}
	}
	all := make([]orbit.GitFile, 0, len(d.Staged)+len(d.Unstaged)+len(d.Untracked))
	all = append(all, d.Staged...)
	all = append(all, d.Unstaged...)
	all = append(all, d.Untracked...)
	return orbit.GitInfo{IsGit: true, Branch: d.Branch, Changed: all}
}

// gitDetailedEqual reports whether two working-tree snapshots are the same.
func gitDetailedEqual(a, b orbit.GitDetailed) bool {
	if a.IsGit != b.IsGit || a.Branch != b.Branch {
		return false
	}
	return gitSliceEqual(a.Staged, b.Staged) && gitSliceEqual(a.Unstaged, b.Unstaged) && gitSliceEqual(a.Untracked, b.Untracked)
}

func gitSliceEqual(a, b []orbit.GitFile) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Path != b[i].Path || a[i].Rel != b[i].Rel || a[i].Status != b[i].Status {
			return false
		}
	}
	return true
}

// structurePanel outlines the symbols of the active file.
func (a *App) structurePanel() {
	ui.Column().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		t := a.activeTab()
		if t == nil {
			ui.Text("没有打开的文件").Style(s.FontSize(12), s.TextColor(cTextFaint), s.Padding(10))
			return
		}
		syms := outline(t.buf.String(), t.lang)
		if len(syms) == 0 {
			ui.Text("没有检测到符号").Style(s.FontSize(12), s.TextColor(cTextFaint), s.Padding(10))
			return
		}
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.Padding(4)).Children(func() {
			for _, sym := range syms {
				sym := sym
				ui.Row().
					Style(s.Height(26), s.Width(s.Fill), s.Radius(6), s.PaddingLeft(8), s.Gap(6), s.Align(s.Center),
						s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), uiMotion).
					OnClick(func() {
						if tab := a.activeTab(); tab != nil && tab.st != nil {
							tab.st.GoTo(editorPos(sym.Line, 0))
						}
					}).
					Children(func() {
						iconEl(sym.Icon, 13, cLink)
						ui.Text(sym.Name).Style(s.FontSize(12), s.TextColor(cText), s.NoWrap(true), s.Ellipsis("…"))
						ui.Spacer().Style(s.Grow(1))
						ui.Text(fmt.Sprint(sym.Line)).Style(s.FontSize(11), s.TextColor(cTextFaint))
					})
			}
		})
	})
}

// symbol is one entry of the structure view.
type symbol struct {
	Name string
	Icon string
	Line int
}

// outline finds the declarations of a file by its language.
func outline(text, lang string) []symbol {
	var out []symbol
	lines := strings.Split(text, "\n")
	add := func(name, icon string, line int) {
		name = strings.TrimSpace(name)
		if name == "" || len(out) > 400 {
			return
		}
		out = append(out, symbol{Name: name, Icon: icon, Line: line})
	}
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		lineNo := i + 1
		switch lang {
		case "Go":
			switch {
			case strings.HasPrefix(line, "func "):
				add(declName(strings.TrimPrefix(line, "func ")), "package", lineNo)
			case strings.HasPrefix(line, "type "):
				add(declName(strings.TrimPrefix(line, "type ")), "hash", lineNo)
			}
		case "Rust":
			for _, kw := range []string{"fn ", "struct ", "enum ", "trait ", "impl ", "mod "} {
				pub := strings.HasPrefix(line, "pub ") || strings.HasPrefix(line, "pub(crate) ")
				body := line
				if pub {
					body = strings.TrimPrefix(strings.TrimPrefix(line, "pub(crate) "), "pub ")
				}
				if strings.HasPrefix(body, kw) {
					add(declName(strings.TrimPrefix(body, kw)), "hash", lineNo)
				}
			}
		case "JavaScript", "TypeScript", "TSX", "JSX":
			for _, kw := range []string{"function ", "class ", "interface ", "type ", "const ", "let ", "export function ", "export class ", "export const "} {
				if strings.HasPrefix(line, kw) {
					rest := strings.TrimPrefix(line, "export ")
					rest = strings.TrimPrefix(rest, kw)
					add(declName(rest), "hash", lineNo)
					break
				}
			}
		case "Python":
			for _, kw := range []string{"def ", "class ", "async def "} {
				if strings.HasPrefix(line, kw) {
					add(declName(strings.TrimPrefix(strings.TrimPrefix(line, "async "), kw)), "hash", lineNo)
					break
				}
			}
		case "Java", "C", "C++", "C#":
			icon := "hash"
			if strings.Contains(line, "(") && strings.Contains(line, ")") && !strings.HasPrefix(line, "//") &&
				!strings.HasPrefix(line, "*") && !strings.Contains(line, "=") {
				if idx := strings.Index(line, "("); idx > 0 {
					name := line[:idx]
					if j := strings.LastIndex(name, " "); j >= 0 {
						name = name[j+1:]
					}
					add(name, icon, lineNo)
				}
			}
		case "JSON":
			if strings.HasSuffix(line, "{") || strings.HasSuffix(line, "[") {
				if idx := strings.Index(line, "\""); idx >= 0 {
					if end := strings.Index(line[idx+1:], "\""); end > 0 {
						add(line[idx+1:idx+1+end], "braces", lineNo)
					}
				}
			}
		}
	}
	return out
}

// declName keeps the name of a declaration's head.
func declName(s string) string {
	s = strings.TrimSpace(s)
	for _, cut := range []string{"{", "(", ":", "=", ";"} {
		if idx := strings.Index(s, cut); idx > 0 {
			s = s[:idx]
		}
	}
	if idx := strings.Index(s, " "); idx > 0 {
		s = s[:idx]
	}
	return strings.TrimSpace(s)
}

// baseName is the last element of a slash path.
func baseName(p string) string {
	if idx := strings.LastIndexAny(p, "/\\"); idx >= 0 {
		return p[idx+1:]
	}
	return p
}

// searchHitSnippet renders one hit's line with the matched text highlighted.
func searchHitSnippet(h orbit.SearchHit) ui.Element {
	line := h.Text
	ms, me := h.MatchStart, h.MatchEnd
	if ms < 0 {
		ms = 0
	}
	if me > len(line) {
		me = len(line)
	}
	if ms > me {
		ms, me = 0, 0
	}
	pre, mid, suf := line[:ms], line[ms:me], line[me:]
	if r := []rune(pre); len(r) > 48 {
		pre = "…" + string(r[len(r)-48:])
	}
	if r := []rune(suf); len(r) > 64 {
		suf = string(r[:64]) + "…"
	}
	return ui.Row().Style(s.Width(s.Fill), s.NoWrap(true), s.Align(s.Center)).Children(func() {
		if pre != "" {
			ui.Text(pre).Style(s.FontSize(11), s.TextColor(cTextFaint), s.NoWrap(true))
		}
		if mid != "" {
			ui.Text(mid).Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(cTextStrong), s.Background(cSelected), s.Radius(3))
		}
		if suf != "" {
			ui.Text(suf).Style(s.FontSize(11), s.TextColor(cTextFaint), s.NoWrap(true))
		}
	})
}
