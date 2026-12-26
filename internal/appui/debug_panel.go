package appui

import (
	"encoding/json"
	"fmt"
	"net"
	"os/exec"
	"strings"
	"time"

	"orbit/internal/orbit"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// debugSession owns the dlv process and its DAP connection.
type debugSession struct {
	cmd    *exec.Cmd
	conn   net.Conn
	client *orbit.DAPClient
	addr   string
}

type debugLogWriter struct{ a *App }

func (w debugLogWriter) Write(p []byte) (int, error) {
	text := strings.TrimSpace(string(p))
	if text != "" {
		w.a.appendDebugOutput("adapter: " + text)
	}
	return len(p), nil
}

func (a *App) appendDebugOutput(line string) {
	postUI(func() {
		line = strings.TrimRight(line, "\r\n")
		a.debugOutput.Update(func(lines []string) []string {
			out := append([]string{}, lines...)
			out = append(out, line)
			if len(out) > 500 {
				out = out[len(out)-500:]
			}
			return out
		})
	})
}

// openDebugTool shows the debug tool window.
func (a *App) openDebugTool() {
	a.bottomTool.Set("debug")
	a.bottomOpen.Set(true)
}

// toggleBreakpointAtCursor adds or removes a breakpoint on the active line.
func (a *App) toggleBreakpointAtCursor() {
	t := a.activeTab()
	if t == nil || t.st == nil {
		a.toast("先打开一个源文件")
		return
	}
	line, _ := lspLineCol(t.buf.Snapshot(), t.st.Cursor())
	a.toggleBreakpoint(t.path, line)
}

func (a *App) toggleBreakpoint(path string, line int) {
	a.debugMu.Lock()
	lines := a.debugBreakpoints[path]
	next := make([]int, 0, len(lines)+1)
	found := false
	for _, ln := range lines {
		if ln == line {
			found = true
			continue
		}
		next = append(next, ln)
	}
	if !found {
		next = append(next, line)
	}
	if len(next) == 0 {
		delete(a.debugBreakpoints, path)
	} else {
		a.debugBreakpoints[path] = next
	}
	a.debugMu.Unlock()
	if found {
		a.toast(fmt.Sprintf("已移除断点 %s:%d", baseName(path), line))
	} else {
		a.toast(fmt.Sprintf("已添加断点 %s:%d", baseName(path), line))
	}
	// Push updated breakpoints to the running adapter.
	a.debugMu.Lock()
	sess := a.debugSess
	bps := make(map[string][]int, len(a.debugBreakpoints))
	for f, ls := range a.debugBreakpoints {
		bps[f] = append([]int{}, ls...)
	}
	a.debugMu.Unlock()
	if sess != nil && sess.client != nil {
		safeGo("appui goroutine", func() {
			for f, ls := range bps {
				_, _ = sess.client.SetBreakpoints(f, ls)
			}
		})
	}
	a.bump()
}

// startDebug launches `dlv dap` for the project and connects to it.
func (a *App) startDebug() {
	if a.debugRunning.Get() {
		return
	}
	if _, err := exec.LookPath("dlv"); err != nil {
		a.toast("未找到 dlv：请安装 Delve（go install github.com/go-delve/delve/cmd/dlv@latest）")
		return
	}
	p := a.project.Peek()
	if p == nil {
		a.toast("先打开一个项目")
		return
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		a.errorToast(err)
		return
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	a.debugRunning.Set(true)
	a.debugStopped.Set(false)
	a.debugStatus.Set("正在启动 dlv…")
	a.debugFrames.Set(nil)
	a.debugVars.Set(nil)
	a.debugOutput.Set([]string{"> dlv dap --listen " + addr + "  (" + p.Root + ")"})
	httpDebug := a
	safeGo("appui goroutine", func() {
		cmd := exec.Command("dlv", "dap", "--listen", addr)
		cmd.Dir = p.Root
		cmd.Stdout = debugLogWriter{a: httpDebug}
		cmd.Stderr = debugLogWriter{a: httpDebug}
		if err := cmd.Start(); err != nil {
			postUI(func() {
				a.debugRunning.Set(false)
				a.debugStatus.Set("启动失败")
				a.appendDebugOutput("启动 dlv 失败: " + err.Error())
			})
			return
		}
		var conn net.Conn
		for i := 0; i < 60; i++ {
			c, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
			if err == nil {
				conn = c
				break
			}
			time.Sleep(150 * time.Millisecond)
		}
		if conn == nil {
			_ = cmd.Process.Kill()
			postUI(func() {
				a.debugRunning.Set(false)
				a.debugStatus.Set("启动超时")
				a.appendDebugOutput("无法连接到 dlv DAP: " + addr)
			})
			return
		}
		sess := &debugSession{cmd: cmd, conn: conn, addr: addr}
		client := orbit.NewDAPClient(conn, func(event string, body json.RawMessage) {
			a.onDebugEvent(sess, event, body)
		})
		sess.client = client
		a.debugMu.Lock()
		a.debugSess = sess
		a.debugMu.Unlock()
		client.Start()
		if _, err := client.Initialize("go"); err != nil {
			a.failDebug(sess, "initialize: "+err.Error())
			return
		}
		launchArgs := map[string]any{
			"mode": "debug", "program": p.Root, "cwd": p.Root, "stopOnEntry": true,
			"output": "dap",
		}
		if err := client.Launch(launchArgs); err != nil {
			a.failDebug(sess, "launch: "+err.Error())
			return
		}
		a.debugMu.Lock()
		bps := make(map[string][]int, len(a.debugBreakpoints))
		for f, ls := range a.debugBreakpoints {
			bps[f] = append([]int{}, ls...)
		}
		a.debugMu.Unlock()
		for f, ls := range bps {
			_, _ = client.SetBreakpoints(f, ls)
		}
		if err := client.ConfigurationDone(); err != nil {
			// Some adapters reply before configurationDone is needed; keep going.
			a.appendDebugOutput("configurationDone: " + err.Error())
		}
		postUI(func() { a.debugStatus.Set("运行中") })
	})
}

func (a *App) failDebug(sess *debugSession, msg string) {
	a.appendDebugOutput(msg)
	a.debugMu.Lock()
	if a.debugSess == sess {
		a.debugSess = nil
	}
	a.debugMu.Unlock()
	if sess.client != nil {
		_ = sess.client.Close()
	}
	if sess.cmd != nil && sess.cmd.Process != nil {
		_ = sess.cmd.Process.Kill()
	}
	postUI(func() {
		a.debugRunning.Set(false)
		a.debugStopped.Set(false)
		a.debugStatus.Set("已失败")
	})
}

func (a *App) onDebugEvent(sess *debugSession, event string, body json.RawMessage) {
	switch event {
	case "stopped":
		var info struct {
			Reason      string `json:"reason"`
			ThreadID    int    `json:"threadId"`
			Text        string `json:"text"`
			Description string `json:"description"`
		}
		_ = json.Unmarshal(body, &info)
		thread := info.ThreadID
		if thread <= 0 {
			thread = a.debugThread.Peek()
		}
		postUI(func() {
			a.debugStopped.Set(true)
			a.debugThread.Set(thread)
			reason := info.Reason
			if reason == "" {
				reason = "paused"
			}
			a.debugStatus.Set("已暂停 · " + reason)
			a.appendDebugOutput("已暂停: " + strings.TrimSpace(reason+" "+info.Text+" "+info.Description))
		})
		go a.refreshDebugState(thread)
	case "continued":
		postUI(func() {
			a.debugStopped.Set(false)
			a.debugStatus.Set("运行中")
		})
	case "output":
		var info struct {
			Output   string `json:"output"`
			Category string `json:"category"`
		}
		_ = json.Unmarshal(body, &info)
		if info.Output != "" {
			line := strings.TrimRight(info.Output, "\r\n")
			if line != "" {
				a.appendDebugOutput(line)
			}
		}
	case "terminated", "exited":
		a.appendDebugOutput("调试会话已结束 (" + event + ")")
		postUI(func() { a.stopDebug() })
	case "breakpoint":
		// Breakpoint verification changes are informational.
	case "thread":
	case "module":
	case "loadedSource":
	case "capabilities":
	case "process":
	}
}

func (a *App) refreshDebugState(thread int) {
	a.debugMu.Lock()
	sess := a.debugSess
	a.debugMu.Unlock()
	if sess == nil || sess.client == nil {
		return
	}
	frames, err := sess.client.StackTrace(thread)
	if err != nil {
		a.appendDebugOutput("stackTrace: " + err.Error())
		return
	}
	vars := []orbit.DAPVariable{}
	if len(frames) > 0 {
		if scopes, err := sess.client.Scopes(frames[0].ID); err == nil {
			for _, sc := range scopes {
				if sc.VariablesReference == 0 {
					continue
				}
				if vs, err := sess.client.Variables(sc.VariablesReference); err == nil {
					for i := range vs {
						vs[i].Name = sc.Name + "." + vs[i].Name
					}
					vars = append(vars, vs...)
				}
			}
		}
	}
	postUI(func() {
		a.debugFrames.Set(frames)
		a.debugVars.Set(vars)
	})
}

func (a *App) debugContinue() {
	if !a.debugRunning.Get() {
		a.startDebug()
		return
	}
	a.debugMu.Lock()
	sess := a.debugSess
	a.debugMu.Unlock()
	if sess == nil || sess.client == nil {
		return
	}
	thread := a.debugThread.Peek()
	safeGo("appui goroutine", func() {
		if err := sess.client.Continue(thread); err != nil {
			a.appendDebugOutput("continue: " + err.Error())
		}
	})
}

func (a *App) debugStep(kind string) {
	a.debugMu.Lock()
	sess := a.debugSess
	a.debugMu.Unlock()
	if sess == nil || sess.client == nil {
		return
	}
	thread := a.debugThread.Peek()
	safeGo("appui goroutine", func() {
		var err error
		switch kind {
		case "next":
			err = sess.client.Next(thread)
		case "in":
			err = sess.client.StepIn(thread)
		default:
			err = sess.client.StepOut(thread)
		}
		if err != nil {
			a.appendDebugOutput(kind + ": " + err.Error())
		}
	})
}

func (a *App) stopDebug() {
	a.debugMu.Lock()
	sess := a.debugSess
	a.debugSess = nil
	a.debugMu.Unlock()
	if sess == nil {
		postUI(func() {
			a.debugRunning.Set(false)
			a.debugStopped.Set(false)
			a.debugStatus.Set("未启动")
		})
		return
	}
	safeGo("appui goroutine", func() {
		if sess.client != nil {
			_ = sess.client.Disconnect(true)
			_ = sess.client.Close()
		}
		if sess.cmd != nil && sess.cmd.Process != nil {
			_ = sess.cmd.Process.Kill()
			_ = sess.cmd.Wait()
		}
	})
	a.debugRunning.Set(false)
	a.debugStopped.Set(false)
	a.debugStatus.Set("未启动")
	a.debugFrames.Set(nil)
	a.debugVars.Set(nil)
}

// debugPanel is the debugger tool window.
func (a *App) debugPanel() {
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
		a.debugToolbar()
		divider()
		ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Basis(0), s.Grow(45), s.MinWidth(0), s.Height(s.Fill), s.PaddingLeft(8), s.PaddingRight(8), s.PaddingTop(6), s.Gap(4)).Children(func() {
				ui.Text("调用栈").Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(cTextMuted))
				a.debugFrameList()
			})
			ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(cBorderSubtle))
			ui.Column().Style(s.Basis(0), s.Grow(55), s.Height(s.Fill), s.PaddingLeft(8), s.PaddingRight(8), s.PaddingTop(6), s.Gap(4), s.MinWidth(0)).Children(func() {
				ui.Text("变量").Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(cTextMuted))
				a.debugVarList()
			})
		})
		divider()
		ui.Column().Style(s.Height(86), s.Width(s.Fill), s.PaddingLeft(8), s.PaddingRight(8), s.PaddingTop(4), s.Gap(2), s.Overflow(s.Clip)).Children(func() {
			ui.Text("调试输出").Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(cTextMuted))
			a.debugOutputView()
		})
	})
}

func (a *App) debugToolbar() {
	ui.Dynamic(func() { a.debugToolbarRow() })
}

func (a *App) debugToolbarRow() {
	ui.Row().
		Style(s.Width(s.Fill), s.PaddingLeft(8), s.PaddingRight(8), s.PaddingTop(6), s.PaddingBottom(6), s.Gap(6), s.Align(s.Center)).
		Children(func() {
			a.debugActionButton("启动", a.startDebug, !a.debugRunning.Get())
			a.debugActionButton("继续", a.debugContinue, !a.debugRunning.Get())
			a.debugActionButton("单步跳过", func() { a.debugStep("next") }, !a.debugStopped.Get())
			a.debugActionButton("单步进入", func() { a.debugStep("in") }, !a.debugStopped.Get())
			a.debugActionButton("单步跳出", func() { a.debugStep("out") }, !a.debugStopped.Get())
			a.debugActionButton("停止", a.stopDebug, !a.debugRunning.Get())
			ui.Spacer().Style(s.Grow(1))
			a.debugActionButton("切换断点", a.toggleBreakpointAtCursor, false)
			ui.Text(a.debugStatus.Get()).Style(s.FontSize(11), s.TextColor(cTextMuted), s.NoWrap(true), s.Ellipsis("…"))
		})
}

func (a *App) debugActionButton(label string, onClick func(), disabled bool) ui.Element {
	color := cText
	if disabled {
		color = cTextFaint
	}
	return ui.Box().
		Style(s.Height(24), s.Radius(5), s.PaddingX(8), s.Background(cElev), s.Align(s.Center), s.Justify(s.Center),
			s.BorderWidth(1), s.BorderColor(cBorder),
			s.Dynamic(func() s.Attr {
				if disabled {
					return s.Background(s.Transparent)
				}
				return s.Background(cElev)
			})).
		OnClick(func() {
			if !disabled {
				onClick()
			}
		}).
		Children(func() {
			ui.Text(label).Style(s.FontSize(11), s.TextColor(color))
		})
}

func (a *App) debugFrameList() {
	ui.Dynamic(func() { a.debugFrameListView() })
}

func (a *App) debugFrameListView() {
	frames := a.debugFrames.Get()
	if len(frames) == 0 {
		ui.Text("尚未暂停").Style(s.FontSize(11), s.TextColor(cTextFaint), s.PaddingTop(4))
		return
	}
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Gap(1)).Children(func() {
			for i, f := range frames {
				idx := i
				file := baseName(f.Source.Path)
				if file == "" {
					file = "?"
				}
				ui.Row().
					Style(s.Width(s.Fill), s.Height(24), s.PaddingX(5), s.Gap(6), s.Align(s.Center), s.Radius(4),
						s.Dynamic(func() s.Attr {
							if idx == 0 {
								return s.Background(cSelected)
							}
							return s.Background(s.Transparent)
						}),
						s.Hover(s.Background(cHover)), s.Cursor(s.CursorPointer)).
					OnClick(func() {
						a.openFileAt(f.Source.Path, f.Line-1, f.Column-1)
					}).
					Children(func() {
						iconEl("braces", 12, cTextMuted)
						ui.Text(f.Name).Style(s.Grow(1), s.FontSize(11.5), s.Font(fontMono), s.TextColor(cTextSecond), s.NoWrap(true), s.Ellipsis("…"))
						ui.Text(fmt.Sprintf("%s:%d", file, f.Line)).Style(s.FontSize(10.5), s.TextColor(cTextMuted))
					})
			}
		})
	})
}

func (a *App) debugVarList() {
	ui.Dynamic(func() { a.debugVarListView() })
}

func (a *App) debugVarListView() {
	vars := a.debugVars.Get()
	if len(vars) == 0 {
		ui.Text("无可见变量").Style(s.FontSize(11), s.TextColor(cTextFaint), s.PaddingTop(4))
		return
	}
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Gap(1)).Children(func() {
			for _, v := range vars {
				ui.Row().Style(s.Width(s.Fill), s.Height(24), s.PaddingX(5), s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Text(v.Name).Style(s.FontSize(11.5), s.Font(fontMono), s.TextColor(cTextSecond), s.NoWrap(true), s.Ellipsis("…"))
					ui.Text(v.Value).Style(s.Grow(1), s.FontSize(11.5), s.Font(fontMono), s.TextColor(cAccent), s.NoWrap(true), s.Ellipsis("…"))
				})
			}
		})
	})
}

func (a *App) debugOutputView() {
	ui.Dynamic(func() { a.debugOutputListView() })
}

func (a *App) debugOutputListView() {
	lines := a.debugOutput.Get()
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Gap(1)).Children(func() {
			for _, line := range lines {
				color := cTextSecond
				if strings.HasSuffix(line, "启动失败") || strings.Contains(line, "失败") || strings.Contains(line, "错误") {
					color = cDanger
				}
				ui.Text(line).Style(s.FontSize(11), s.Font(fontMono), s.TextColor(color))
			}
		})
	})
}

// openFileAt opens path and moves the caret to a 1-based line and column.
func (a *App) openFileAt(path string, line, col int) {
	if strings.TrimSpace(path) == "" {
		return
	}
	a.openFile(path)
	i, _ := a.tabFor(path)
	if i < 0 {
		return
	}
	a.setPaneActive(a.active, i)
	t := a.activeTab()
	if t == nil || t.st == nil {
		return
	}
	if line < 1 {
		line = 1
	}
	if col < 1 {
		col = 1
	}
	t.st.GoTo(editorPos(line, col))
	t.st.Refresh()
}
