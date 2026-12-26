package appui

import (
	"strconv"
	"strings"
	"sync"

	"orbit/internal/term"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// terminalSessions owns every live shell, keyed by id. Package-level state:
// App's fields belong to app.go, which is out of this file's ownership.
var (
	termMu       sync.Mutex
	termNextID   = 1
	termSessions = map[int]*term.Session{}
	termActive   = ui.NewSignal(0)
	termSeqSig   = ui.NewSignal(0)
	// termSplit is the terminal pane layout: "none", "right" (side by side) or
	// "down" (stacked). termSecond is the session shown in the secondary pane.
	termSplit  = ui.NewSignal("none")
	termSecond = ui.NewSignal(0)
	termList   = ui.NewSignalFunc([]int{}, func(a, b []int) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	})
)

// termPublish syncs the signal list with the live sessions.
func termPublish() {
	termMu.Lock()
	ids := make([]int, 0, len(termSessions))
	for id := range termSessions {
		ids = append(ids, id)
	}
	termMu.Unlock()
	// keep a stable order
	for i := 0; i < len(ids); i++ {
		for j := i + 1; j < len(ids); j++ {
			if ids[j] < ids[i] {
				ids[i], ids[j] = ids[j], ids[i]
			}
		}
	}
	termList.Set(ids)
	termSeqSig.Set(termSeqSig.Get() + 1)
	if len(ids) == 0 {
		termActive.Set(0)
		termSecond.Set(0)
		termSplit.Set("none")
		return
	}
	if !contains(ids, termActive.Get()) {
		termActive.Set(ids[len(ids)-1])
	}
	if second := termSecond.Get(); second != 0 && (!contains(ids, second) || second == termActive.Get()) {
		termSecond.Set(0)
		for _, id := range ids {
			if id != termActive.Get() {
				termSecond.Set(id)
				break
			}
		}
		if termSecond.Get() == 0 {
			termSplit.Set("none")
		}
	}
}

func contains(xs []int, v int) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

// startTerminal creates a shell session in the project root and returns its
// id. It does not change the active pane; callers decide how to select it.
func (a *App) startTerminal(shell string) (int, bool) {
	root := ""
	if p := a.project.Peek(); p != nil {
		root = p.Root
	}
	termMu.Lock()
	id := termNextID
	termNextID++
	sess, err := term.StartSession(root, shell, 100, 30)
	if err != nil {
		termMu.Unlock()
		a.errorToast(err)
		return 0, false
	}
	termSessions[id] = sess
	termMu.Unlock()
	safeGo("appui goroutine", func() {
		<-sess.Done()
		postUI(func() {
			termMu.Lock()
			if termSessions[id] == sess {
				delete(termSessions, id)
			}
			termMu.Unlock()
			termPublish()
		})
	})
	termPublish()
	return id, true
}

// startCommandTerminal starts a one-off command in the project root as an
// active terminal tab and returns its session id.
func (a *App) startCommandTerminal(command, title string) (int, bool) {
	root := ""
	if p := a.project.Peek(); p != nil {
		root = p.Root
	}
	termMu.Lock()
	id := termNextID
	termNextID++
	sess, err := term.StartCommandSession(root, command, title, 100, 30)
	if err != nil {
		termMu.Unlock()
		a.errorToast(err)
		return 0, false
	}
	termSessions[id] = sess
	termMu.Unlock()
	safeGo("appui goroutine", func() {
		<-sess.Done()
		postUI(func() {
			termMu.Lock()
			if termSessions[id] == sess {
				delete(termSessions, id)
			}
			termMu.Unlock()
			termPublish()
		})
	})
	termPublish()
	return id, true
}

// openTerminal starts a new shell session in the project root and makes it the
// active terminal tab.
func (a *App) openTerminal(shell string) {
	id, ok := a.startTerminal(shell)
	if !ok {
		return
	}
	termActive.Set(id)
	a.bottomOpen.Set(true)
	a.bottomTool.Set("terminal")
}

// toggleTerminalSplit turns the terminal into a two-pane split (right = side
// by side, down = stacked). Clicking the same mode again returns to a single
// pane. A secondary shell is started when none is available.
func (a *App) toggleTerminalSplit(mode string) {
	a.bottomOpen.Set(true)
	a.bottomTool.Set("terminal")
	if termSplit.Peek() == mode {
		termSplit.Set("none")
		return
	}
	if termSplit.Peek() == "none" {
		ids := termList.Peek()
		if len(ids) == 0 {
			a.openTerminal(defaultShell())
			ids = termList.Peek()
		}
		active := termActive.Peek()
		second := 0
		for _, id := range ids {
			if id != active && termSessionByID(id) != nil {
				second = id
				break
			}
		}
		if second == 0 {
			if id, ok := a.startTerminal(defaultShell()); ok {
				second = id
			}
		}
		if second == 0 {
			return
		}
		termSecond.Set(second)
	}
	termSplit.Set(mode)
}

// swapTermPanes exchanges the primary and secondary terminal panes.
func (a *App) swapTermPanes() {
	primary := termActive.Peek()
	second := termSecond.Peek()
	if second == 0 || termSessionByID(second) == nil {
		return
	}
	termActive.Set(second)
	termSecond.Set(primary)
}

// closeSplitPane closes the secondary shell and returns to a single pane.
func (a *App) closeSplitPane() {
	id := termSecond.Peek()
	termSplit.Set("none")
	termSecond.Set(0)
	if id != 0 {
		a.closeTerminalByID(id)
	}
}

// toggleTerminal shows or hides the terminal tool window (Alt+F12), starting
// a PowerShell session the first time it is shown.
func (a *App) toggleTerminal() {
	if a.bottomOpen.Peek() && a.bottomTool.Peek() == "terminal" {
		a.bottomOpen.Set(false)
		return
	}
	a.bottomOpen.Set(true)
	a.bottomTool.Set("terminal")
	if len(termList.Peek()) == 0 {
		a.openTerminal(defaultShell())
	}
}

// closeTerminalByID ends one session.
func (a *App) closeTerminalByID(id int) {
	termMu.Lock()
	sess := termSessions[id]
	delete(termSessions, id)
	termMu.Unlock()
	if sess != nil {
		_ = sess.Close()
	}
	termPublish()
}

// terminalTabStrip is the inline title, tab list and action buttons of the
// terminal tool window. Tabs follow the editor tab treatment (active card
// plus accent underline); the actions use the same 26 DIP icon buttons and
// ExpUI icon set as the workbench panel headers.
func (a *App) terminalTabStrip() {
	ui.Row().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
		ui.Text("终端").Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(cTextSecond), s.LetterSpacing(0.2))
		ui.Spacer().Style(s.Width(6))
		ui.For(func() []int {
			termSeqSig.Get()
			return termList.Get()
		}, func(id int) string { return strconv.Itoa(id) }, func(id int) {
			if termSessionByID(id) == nil {
				return
			}
			title := termTitle(id)
			isActive := func() bool { return id == termActive.Get() }
			ui.Row().
				Group().
				Role(ui.RoleTab).Label(title).AccessSelected(isActive).
				Focusable().FocusRing(false).
				Tooltip("切换到 "+title).
				OnKey(func(k ui.KeyEvent) bool {
					if (k.Key == ui.KeyEnter || k.Key == ui.KeySpace) && k.Mods == 0 {
						termActive.Set(id)
						return true
					}
					return false
				}).
				Style(s.Height(26), s.Radius(6), s.PaddingLeft(8), s.PaddingRight(4), s.Gap(4), s.Align(s.Center),
					s.Cursor(s.CursorPointer), s.Position(s.Relative), s.Overflow(s.Clip),
					s.BorderWidth(1), s.BorderColor(s.Transparent),
					s.Dynamic(func() s.Attr {
						if isActive() {
							return s.Of(s.Background(cTabSel), s.BorderColor(cTabBorder))
						}
						return s.Of(s.Background(s.Transparent), s.BorderColor(s.Transparent))
					}),
					s.Hover(s.Background(cHover)), uiMotion).
				OnClick(func() { termActive.Set(id) }).
				Children(func() {
					ui.Show(isActive, func() {
						ui.Box().Style(s.Position(s.Absolute), s.Left(6), s.Right(6), s.Bottom(0), s.Height(2),
							s.Radius(1), s.Background(cAccent))
					})
					iconElDyn("square-terminal", 12, func() s.Color {
						if isActive() {
							return cAccent
						}
						return cTextMuted
					})
					ui.Text(title).Style(s.FontSize(11.5), s.NoWrap(true), s.MaxWidth(150), s.Ellipsis("…"),
						s.Dynamic(func() s.Attr {
							if isActive() {
								return s.TextColor(cTextStrong)
							}
							return s.TextColor(cTextSecond)
						}))
					ui.Show(isActive, func() {
						ui.ButtonBase().
							Label("关闭 "+title).TabStop(false).
							Style(s.Width(18), s.Height(18), s.Radius(4), s.AlignSelf(s.Center),
								s.Cursor(s.CursorPointer), s.Hover(s.Background(cHoverStrong)), uiMotionFast).
							Tooltip("关闭终端").
							OnClick(func() { a.closeTerminalByID(id) }).
							Children(func() { iconEl("x", 12, cTextMuted) })
					})
				})
		})
		ui.Spacer().Style(s.Width(2))
		termToolButton("plus", "新建终端", false, func() { a.openTerminal(defaultShell()) })
		termToolButton("chevron-down", "选择终端类型", false, nil).Menu(a.terminalNewMenu)
		termActionDivider()
		termToolButton("trash-2", "清空终端", false, func() { a.clearTerminal(termActive.Peek()) })
		termToolButton("copy", "复制终端内容", false, func() { a.copyTerminal(termActive.Peek()) })
		termActionDivider()
		a.terminalSplitButton("right", "panel-right", "左右分屏")
		a.terminalSplitButton("down", "panel-bottom", "上下分屏")
	})
}

// termActionDivider groups terminal toolbar actions without a heavy rule.
func termActionDivider() ui.Element {
	return ui.Box().Style(s.Width(1), s.Height(14), s.Background(cBorder), s.MarginX(2))
}

// terminalSplitButton is the split toggle shown in the terminal header. It
// highlights while the matching split layout is active.
func (a *App) terminalSplitButton(mode, iconName, label string) {
	ui.ButtonBase().
		Label(label).Tooltip(label).TabStop(false).
		Style(s.Width(26), s.Height(26), s.Radius(radiusSM), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(cHover)), s.Pressed(s.Background(cHoverStrong)), uiMotionFast,
			s.Dynamic(func() s.Attr {
				if termSplit.Get() == mode {
					return s.Background(cSelected)
				}
				return s.Background(s.Transparent)
			})).
		OnClick(func() { a.toggleTerminalSplit(mode) }).
		Children(func() {
			iconElDyn(chromeIcon(iconName), 16, func() s.Color {
				if termSplit.Get() == mode {
					return cAccent
				}
				return cIcon
			})
		})
}

// terminalNewMenu lists the shells a new terminal can start, mirroring the
// down-arrow next to the terminal tab strip.
func (a *App) terminalNewMenu(m *ui.Menu) {
	m.Item("PowerShell").OnClick(func() { a.openTerminal("powershell") })
	m.Item("CMD").OnClick(func() { a.openTerminal("cmd") })
	m.Item("WSL").OnClick(func() { a.openTerminal("wsl") })
	m.Separator()
	m.Item("左右分屏").OnClick(func() { a.toggleTerminalSplit("right") })
	m.Item("上下分屏").OnClick(func() { a.toggleTerminalSplit("down") })
	if termSplit.Peek() != "none" {
		m.Item("取消分屏").OnClick(func() { termSplit.Set("none") })
	}
	m.Separator()
	m.Item("远程会话（SSH / WSL）…").OnClick(a.openRemoteDialog)
	m.Item("Television 查找文件").OnClick(a.openTelevisionFiles)
	m.Separator()
	m.Item("设置").Shortcut(ui.Cmd|ui.Alt, ui.KeyS).OnClick(func() { a.openSettings("shortcuts") })
}

// terminalPanel is the bottom tool body: the active shell's view, or two
// panes when a split layout is active. The live tab strip lives in the bottom
// panel header (terminalTabStrip).
func (a *App) terminalPanel() {
	ensureTermFonts()
	ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.Overflow(s.Clip)).Children(func() {
		ui.Dynamic(func() {
			termSeqSig.Get()
			mode := termSplit.Get()
			active := termActive.Get()
			second := termSecond.Get()
			if mode == "none" || second == 0 || termSessionByID(second) == nil {
				a.termPane(active)
				return
			}
			if mode == "right" {
				ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip)).Children(func() {
					ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip)).Children(func() {
						a.termPane(active)
					})
					ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(cBorder))
					ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip)).Children(func() {
						a.termPaneHeader(second)
						ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.Overflow(s.Clip)).Children(func() {
							a.termPane(second)
						})
					})
				})
				return
			}
			ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip)).Children(func() {
				ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.Overflow(s.Clip)).Children(func() {
					a.termPane(active)
				})
				ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(cBorder))
				ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Overflow(s.Clip)).Children(func() {
					a.termPaneHeader(second)
					ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.Overflow(s.Clip)).Children(func() {
						a.termPane(second)
					})
				})
			})
		})
	})
}

// termViewKey identifies the visual configuration of a terminal session's
// widget: theme, console palette, font and size. The widget element is only
// rebuilt when one of these changes, so a theme switch on an unrelated part
// of the window does not tear down this pane's element and lose its
// keyboard focus.
type termViewKey struct {
	theme   int
	console string
	dark    bool
	family  string
	size    float64
	bg      s.Color
	fg      s.Color
	ansi    [16]uint32
}

// termPaneView renders one shell or the empty-terminal placeholder.
func (a *App) termPaneView(id int) {
	sess := termSessionByID(id)
	if sess == nil {
		a.termEmptyState()
		return
	}
	ui.DynamicOn(func() termViewKey {
		family := terminalFont()
		size := setTerminalSize.Get()
		fg, ansi := terminalPalette(setConsoleTheme.Get(), isDarkTheme())
		return termViewKey{
			theme:   themeVersion.Get(),
			console: setConsoleTheme.Get(),
			dark:    isDarkTheme(),
			family:  family,
			size:    size,
			bg:      editorBg(),
			fg:      fg,
			ansi:    ansi,
		}
	}, func(k termViewKey) {
		family := k.family
		if family == "" {
			family = fontTerm
		}
		ui.Box().
			Style(s.Grow(1), s.Width(s.Fill), s.PaddingLeft(10), s.PaddingRight(8), s.PaddingTop(8), s.PaddingBottom(4), s.Background(k.bg)).
			Children(func() {
				sess.Widget().ViewOnTheme(family, float32(k.size), k.bg, k.fg, k.ansi).
					Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill))
			})
	})
}

// terminalPalette returns the default foreground and 16 ANSI colors of a
// console color preset. "theme" follows Orbit's active theme; the named sets
// mirror Godot, GitHub Dark, One Dark and Solarized terminal palettes.
func terminalPalette(name string, dark bool) (s.Color, [16]uint32) {
	switch name {
	case "godot":
		return s.Hex("#CDCFD2"), [16]uint32{
			0x1D2229, 0xFF7085, 0x42FFC2, 0xFFEDA1, 0x57B3FF, 0xFF8CCC, 0x8FFFD8, 0xCDCFD2,
			0x6B7480, 0xFF9A9A, 0x7FFFD4, 0xFFF3C4, 0x8FCBFF, 0xFFB3D6, 0xB3FFE8, 0xFFFFFF,
		}
	case "github":
		return s.Hex("#D1D5DA"), [16]uint32{
			0x586069, 0xEA4A5A, 0x34D058, 0xFFEA7F, 0x2188FF, 0xB392F0, 0x39C5CF, 0xD1D5DA,
			0x959DA5, 0xF97583, 0x85E89D, 0xFFEA7F, 0x79B8FF, 0xB392F0, 0x56D4DD, 0xFAFBFC,
		}
	case "one-dark":
		return s.Hex("#ABB2BF"), [16]uint32{
			0x282C34, 0xE06C75, 0x98C379, 0xE5C07B, 0x61AFEF, 0xC678DD, 0x56B6C2, 0xABB2BF,
			0x5C6370, 0xE06C75, 0x98C379, 0xE5C07B, 0x61AFEF, 0xC678DD, 0x56B6C2, 0xFFFFFF,
		}
	case "solarized":
		if dark {
			return s.Hex("#93A1A1"), [16]uint32{
				0x073642, 0xDC322F, 0x859900, 0xB58900, 0x268BD2, 0xD33682, 0x2AA198, 0xEEE8D5,
				0x002B36, 0xCB4B16, 0x586E75, 0x657B83, 0x839496, 0x6C71C4, 0x93A1A1, 0xFDF6E3,
			}
		}
		return s.Hex("#586E75"), [16]uint32{
			0x073642, 0xDC322F, 0x859900, 0xB58900, 0x268BD2, 0xD33682, 0x2AA198, 0xEEE8D5,
			0x002B36, 0xCB4B16, 0x586E75, 0x657B83, 0x839496, 0x6C71C4, 0x93A1A1, 0xFDF6E3,
		}
	}
	// Follow the active Orbit theme's accent colors.
	var ansi [16]uint32
	pick := func(c s.Color) uint32 { return uint32(c.R)<<16 | uint32(c.G)<<8 | uint32(c.B) }
	ansi[0] = 0x191A1C
	ansi[1] = pick(cDanger)
	ansi[2] = pick(cSuccess)
	ansi[3] = pick(cWarning)
	ansi[4] = pick(cLink)
	ansi[5] = pick(cAccent)
	ansi[6] = pick(cGuideActive)
	ansi[7] = pick(cText)
	ansi[8] = pick(cTextMuted)
	ansi[9] = 0xFF8F95
	ansi[10] = 0x7BD488
	ansi[11] = 0xF0B855
	ansi[12] = pick(cLink)
	ansi[13] = 0xD7A8F2
	ansi[14] = 0x5AD8C2
	ansi[15] = 0xFFFFFF
	if !dark {
		ansi[0] = 0x1F2328
		ansi[9] = pick(cDanger)
		ansi[10] = pick(cSuccess)
		ansi[11] = pick(cWarning)
	}
	return cText, ansi
}

// termPaneHeader is the slim title bar of the secondary split pane with its
// own copy, clear, swap and close controls, matching the main toolbar.
func (a *App) termPaneHeader(id int) {
	ui.Row().
		Style(s.Height(28), s.Width(s.Fill), s.PaddingLeft(10), s.PaddingRight(6), s.Gap(6),
			s.Align(s.Center), s.Background(cElev)).
		Children(func() {
			iconEl("square-terminal", 12, cAccent)
			ui.Text(termTitle(id)).Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(cTextSecond),
				s.NoWrap(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0)).Tooltip(termTitle(id))
			termMiniButton("copy", "复制终端内容", func() { a.copyTerminal(id) })
			termMiniButton("trash-2", "清空终端", func() { a.clearTerminal(id) })
			termMiniButton("refresh-cw", "交换分屏窗格", a.swapTermPanes)
			termMiniButton("x", "关闭分屏", a.closeSplitPane)
		})
}

func termSessionByID(id int) *term.Session {
	termMu.Lock()
	defer termMu.Unlock()
	return termSessions[id]
}

// termTitle names a session tab after its shell.
func termTitle(id int) string {
	sess := termSessionByID(id)
	if sess == nil {
		return "终端"
	}
	switch sess.Shell {
	case "", "powershell":
		return "PowerShell"
	case "cmd":
		return "CMD"
	case "wsl":
		return "WSL"
	}
	if rest, ok := strings.CutPrefix(sess.Shell, "ssh:"); ok {
		return "ssh " + rest
	}
	if rest, ok := strings.CutPrefix(sess.Shell, "wsl:"); ok && strings.TrimSpace(rest) != "" {
		return "WSL · " + strings.TrimSpace(rest)
	}
	if sess.Shell == "tv" {
		return "Television"
	}
	return sess.Shell
}

// primaryButton is the accent action button.
func primaryButton(label string, onClick func()) ui.Element {
	return ui.Box().
		Style(s.Height(26), s.Radius(6), s.PaddingX(12), s.Background(cAccent), s.Align(s.Center), s.Justify(s.Center),
			s.Cursor(s.CursorPointer), s.Hover(s.Background(cAccentHover)), uiMotion).
		OnClick(onClick).
		Children(func() {
			ui.Text(label).Style(s.FontSize(12), s.TextColor(s.Hex("#ffffff")))
		})
}

// secondaryButton is the quiet action button.
func secondaryButton(label string, onClick func()) ui.Element {
	return ui.Box().
		Style(s.Height(26), s.Radius(6), s.PaddingX(12), s.Background(cElev), s.Align(s.Center), s.Justify(s.Center),
			s.Cursor(s.CursorPointer), s.Hover(s.Background(cHoverStrong)), uiMotion).
		OnClick(onClick).
		Children(func() {
			ui.Text(label).Style(s.FontSize(12), s.TextColor(cText))
		})
}
