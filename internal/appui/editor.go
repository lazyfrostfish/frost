package appui

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

var cachedEditorTheme *editor.Theme

// tabDragID is the value a tab row drags to reorder the strip.
type tabDragID string

// editorBg is the code surface color: darker than the island chrome in
// dark themes (IDEA Islands editor background), white in light themes.
func editorBg() s.Color {
	if p, ok := themePalettes[appliedThemeName]; ok && p.light {
		return cIsland
	}
	return cFrame
}

// editorTheme is the editor's colors, following the active palette.
func editorTheme() *editor.Theme {
	if cachedEditorTheme != nil {
		return cachedEditorTheme
	}
	t := editor.DefaultTheme(ui.Current().Theme())
	fillEditorTokens(t)
	cachedEditorTheme = t
	return cachedEditorTheme
}

// editorPos is a position in the editor, from a 1-based line and column.
func editorPos(line, col int) editor.Pos {
	if line < 1 {
		line = 1
	}
	if col < 1 {
		col = 1
	}
	return editor.Pos{Line: line - 1, Col: col - 1}
}

// newEditorState builds the editor of an open file with the current
// settings applied.
func (a *App) newEditorState(buf *editor.Buffer) *editor.State {
	st := &editor.State{
		Buffer:       buf,
		Theme:        editorTheme(),
		ContextMenu:  a.editorMenu,
		GutterDigits: 3,
		SmoothCaret:  true,
	}
	a.applyEditorSettings(&tab{st: st})
	return st
}

// editorView renders the bounded editor element of a tab: the editor itself
// plus the run glyph overlay and its click handling.
func (a *App) editorView(t *tab) ui.Element {
	el := editor.View(t.st).Style(s.Grow(1), s.Height(s.Fill))
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		runGlyphOverlay(p, r, t, a.currentProjectRoot())
	})
	return el
}

// editorArea is the tab strip and the editor of the active file, or two
// editor panes when split is enabled.
func (a *App) editorArea() {
	ui.Dynamic(func() {
		if !a.split.Get() {
			a.editorPane(a.active)
			return
		}
		dir := a.splitDir.Get()
		if dir == "down" {
			ui.SplitVertical(a.splitSize, func() { a.editorPane(a.active) }, func() { a.editorPane(a.splitActive) }).
				Gap(6).
				Reset(300).
				Limits(ui.SplitLimits{FirstMin: 160, SecondMin: 160, SecondMax: 1200})
		} else {
			ui.Split(a.splitSize, func() { a.editorPane(a.active) }, func() { a.editorPane(a.splitActive) }).
				Gap(6).
				Reset(520).
				Limits(ui.SplitLimits{FirstMin: 240, SecondMin: 200, SecondMax: 1600})
		}
	})
}

// editorPane renders one pane with its own tab strip and active file.
func (a *App) editorPane(pane *ui.Signal[int]) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(cIsland)).Children(func() {
		// Without open tabs the island is just the empty-editor hint, like
		// IDEA's editor window before the first file is opened: no blank
		// tab strip floating above it.
		ui.Show(func() bool { a.tabs.Get(); return len(a.tabs.Peek()) > 0 }, func() {
			a.editorTabs(pane)
			divider()
		})
		ui.Box().
			Style(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip), s.Background(editorBg())).
			Children(func() {
				ui.For(func() []*tab {
					tabs := a.tabs.Get()
					i := pane.Get()
					if i >= 0 && i < len(tabs) {
						return []*tab{tabs[i]}
					}
					return nil
				}, func(t *tab) string { return t.path }, func(t *tab) {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
						if isMarkdownTab(t) && mdPreviewSplit.Get() {
							a.markdownSplitView(t)
							return
						}
						if isMarkdownTab(t) && mdPreviewOpen.Get() {
							a.markdownFullView(t)
							return
						}
						a.editorBreadcrumb(t)
						ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.Position(s.Relative)).Children(func() {
							ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
								a.editorView(t)
								ui.Show(func() bool { return setMinimap.Get() }, func() {
									ui.Box().
										Style(s.Width(86), s.Height(s.Fill), s.Overflow(s.Clip), s.Background(editorBg())).
										Children(func() {
											editor.Minimap(t.st).Style(s.Width(86), s.Height(s.Fill))
										})
								})
							})
							a.diagnosticsBubble(t)
						})
					})
				})
				ui.Show(func() bool {
					tabs := a.tabs.Get()
					i := pane.Get()
					return i < 0 || i >= len(tabs)
				}, func() {
					if pane == a.active {
						a.emptyEditor()
					} else {
						a.emptySplitPane()
					}
				})
			})
	})
}

// editorBreadcrumb is the path bar above the code, IDEA/Trae style:
// project, folders and the file, each with its icon.
func (a *App) editorBreadcrumb(t *tab) {
	if !setBreadcrumbs.Peek() {
		return
	}
	rel := t.rel
	if rel == "" {
		if p := a.project.Peek(); p != nil {
			if r, err := filepath.Rel(p.Root, t.path); err == nil {
				rel = r
			}
		}
		if rel == "" {
			rel = t.name
		}
	}
	rel = filepath.ToSlash(rel)
	parts := strings.Split(rel, "/")
	ui.Row().
		Style(s.Height(28), s.Width(s.Fill), s.PaddingLeft(12), s.PaddingRight(12), s.Gap(3),
			s.Align(s.Center), s.Overflow(s.ClipX), s.Background(editorBg())).
		Children(func() {
			// project root
			rootName := ""
			if p := a.project.Peek(); p != nil {
				rootName = p.Name
			}
			if rootName != "" {
				ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
					imageEl(expuiBase("toolwindows/project@20x20"), 14)
					ui.Text(rootName).Style(s.FontSize(11.5), s.TextColor(cTextMuted), s.NoWrap(true))
				})
				breadcrumbSep()
			}
			for i, part := range parts {
				i, part := i, part
				last := i == len(parts)-1
				ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
					if last {
						imageEl(expuiPath(treeFileIcon(part)), 14)
					} else {
						imageEl(expuiBase(folderIconBase(part)), 14)
					}
					ui.Text(part).Style(s.FontSize(11.5), s.NoWrap(true), s.TextColor(func() s.Color {
						if last {
							return cTextSecond
						}
						return cTextMuted
					}()))
				})
				if !last {
					breadcrumbSep()
				}
			}
			if canPreview(t.path) || isMarkdownTab(t) {
				ui.Spacer().Style(s.Grow(1))
				ui.Show(func() bool { return isMarkdownTab(t) }, func() {
					a.markdownViewButtons(t)
				})
				ui.Show(func() bool { return canPreview(t.path) }, func() {
					iconButtonBase("预览文件", 22, 22, radiusXS, func() { a.openPreview(t.path) }, func() {
						iconEl("eye", 13, cTextMuted)
					})
				})
			}
		})
}

// markdownViewButtons are the three view switches shown in the breadcrumb of
// a Markdown document: source (plain editor), split (editor + preview) and
// rendered preview.
func (a *App) markdownViewButtons(t *tab) ui.Element {
	mode := func() string {
		if mdPreviewOpen.Peek() {
			return "preview"
		}
		if mdPreviewSplit.Peek() {
			return "split"
		}
		return "source"
	}
	btn := func(id, icon, tip string) ui.Element {
		return ui.ButtonBase().Label(tip).Tooltip(tip).TabStop(false).
			Style(s.Width(22), s.Height(22), s.Radius(radiusXS), s.Align(s.Center), s.Justify(s.Center),
				s.Cursor(s.CursorPointer), uiMotionFast,
				s.Dynamic(func() s.Attr {
					if mode() == id {
						return s.Of(s.Background(cSelected), s.Hover(s.Background(cSelected)))
					}
					return s.Of(s.Background(s.Transparent), s.Hover(s.Background(cHover)))
				})).
			OnClick(func() {
				switch id {
				case "source":
					mdPreviewOpen.Set(false)
					mdPreviewSplit.Set(false)
				case "split":
					mdPreviewSplit.Set(!mdPreviewSplit.Peek())
					mdPreviewOpen.Set(false)
				case "preview":
					mdPreviewOpen.Set(!mdPreviewOpen.Peek())
					mdPreviewSplit.Set(false)
				}
			}).
			Children(func() {
				iconElDyn(icon, 13, func() s.Color {
					if mode() == id {
						return cAccent
					}
					return cTextMuted
				})
			})
	}
	return ui.Row().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
		btn("source", "pencil", "源码视图")
		btn("split", "panel-left", "分栏预览（左编辑 / 右预览）")
		btn("preview", "eye", "渲染预览")
	})
}

func breadcrumbSep() {
	imageEl(expuiBase("general/chevronRight"), 11)
}

// diagnosticsBubble is the floating error/warning badge at the top-right of
// the editor: it counts the active file's diagnostics and opens the Problems
// panel when clicked.
func (a *App) diagnosticsBubble(t *tab) {
	ui.Dynamic(func() {
		if t == nil {
			return
		}
		errs, warns := 0, 0
		for _, is := range a.problems.Get() {
			if !samePath(is.Path, t.path) {
				continue
			}
			if strings.EqualFold(is.Severity, "error") {
				errs++
			} else {
				warns++
			}
		}
		if errs == 0 && warns == 0 {
			return
		}
		right := float32(10)
		if setMinimap.Get() {
			right = 96
		}
		tone := cWarning
		if errs > 0 {
			tone = cDanger
		}
		ui.Row().
			Style(s.Position(s.Absolute), s.Top(8), s.Right(right), s.Height(24), s.PaddingX(7), s.Radius(7),
				s.Gap(5), s.Align(s.Center), s.Background(cPopup), s.BorderWidth(1), s.BorderColor(tone.Alpha(0.55)),
				s.Shadow(s.BoxShadow{X: 0, Y: 3, Blur: 10, Spread: -2, Color: s.RGBA(0, 0, 0, 0.35)}),
				s.Cursor(s.CursorPointer), s.Hover(s.Background(cElev)), uiMotionFast).
			Tooltip("点击打开问题面板").
			OnClick(func() {
				a.bottomOpen.Set(true)
				a.bottomTool.Set("problems")
				a.loadDiagnostics(t.path)
			}).
			Children(func() {
				if errs > 0 {
					iconEl("circle-x", 13, cDanger)
					ui.Text(fmt.Sprint(errs)).Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(cTextStrong))
				}
				if warns > 0 {
					iconEl("triangle-alert", 13, cWarning)
					ui.Text(fmt.Sprint(warns)).Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(cTextSecond))
				}
				iconEl("chevron-down", 10, cTextFaint)
			})
	})
}

// emptySplitPane leaves the second pane empty when only one file is open.
func (a *App) emptySplitPane() {
	ui.Column().
		Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).
		Children(func() {
			iconEl("panel-right", 32, cTextFaint)
			ui.Text("拆分视图").Style(s.FontSize(13), s.TextColor(cTextMuted))
			ui.Text("在标签页上右键，或使用命令面板分屏显示").Style(s.FontSize(12), s.TextColor(cTextFaint))
		})
}

// Tab strip metrics. A tab box follows the terminal tab treatment: a 26 DIP
// card with radius 6, 1px border, left/right padding (8+4), two 4px gaps,
// a 12px icon and an 18px close button around its name. The strip uses the
// same 34 DIP header height and 10+6 horizontal padding as the other island
// headers; its two tool buttons are 26px square.
const (
	tabStripPad       = 16 // left 10 + right 6
	tabStripGap       = 2
	tabStripActionW   = 26
	tabStripOverflowW = 26
	tabStripTabChrome = 52
	tabStripTabMax    = 220
	tabStripSlack     = 2
)

// tabNameWidths caches measured tab names by theme font and name.
var tabNameWidths sync.Map

// tabNameWidth measures a tab name at its label's font so the strip can
// tell which tabs fit.
func tabNameWidth(name string) float32 {
	font := ui.Current().Theme().Font
	key := font + "\x00" + name
	if w, ok := tabNameWidths.Load(key); ok {
		return w.(float32)
	}
	w := ui.Current().ShapeText(name, s.FontSize(12), 0).Width
	tabNameWidths.Store(key, w)
	return w
}

// tabOuterWidth is the width a tab asks for: its name plus the strip
// chrome, capped at the tab's MaxWidth.
func tabOuterWidth(t *tab) float32 {
	w := tabStripTabChrome + tabNameWidth(t.name)
	if w > tabStripTabMax {
		w = tabStripTabMax
	}
	return w
}

// tabStripRange tells which tabs the strip shows at the given width
// ([start, end) in open order) and whether the overflow button appears.
// Before the first layout the width is zero and every tab shows, as it
// did without overflow. When all tabs fit they all show; otherwise the
// window that fits shifts to keep the active tab in view, and the
// overflow button lists every open tab.
func (a *App) tabStripRange(pane *ui.Signal[int], width float32) (start, end int, overflow bool) {
	tabs := a.tabs.Get()
	n := len(tabs)
	if n == 0 {
		return 0, 0, false
	}
	if width <= 0 {
		return 0, n, false
	}
	prefix := make([]float32, n+1)
	for i, t := range tabs {
		prefix[i+1] = prefix[i] + tabOuterWidth(t)
	}
	// No overflow: pad, every tab, gaps between all children, actions.
	needAll := tabStripPad + prefix[n] + tabStripGap*float32(n+1) + tabStripActionW
	if needAll <= width-tabStripSlack {
		return 0, n, false
	}
	// Overflow: pad, k tabs, gaps around the spacer/overflow/actions, both
	// buttons.
	fit := 0
	for k := 1; k < n; k++ {
		need := tabStripPad + prefix[k] + tabStripGap*float32(k+2) + tabStripOverflowW + tabStripActionW
		if need > width-tabStripSlack {
			break
		}
		fit = k
	}
	if fit == 0 {
		return 0, 0, true
	}
	active := pane.Get()
	if active < 0 || active >= n {
		active = 0
	}
	start = active - fit + 1
	if start < 0 {
		start = 0
	}
	if last := n - fit; start > last {
		start = last
	}
	return start, start + fit, true
}

// tabOverflowMenu fills the overflow menu with every open tab: the active
// one is checked, unsaved tabs carry a dirty dot, and choosing a tab makes
// it active in the pane.
func (a *App) tabOverflowMenu(pane *ui.Signal[int], m *ui.Menu) {
	tabs := a.tabs.Get()
	active := pane.Get()
	for i, t := range tabs {
		i := i
		modified := t.buf != nil && t.buf.Modified()
		tip := t.rel
		if modified {
			if tip != "" {
				tip += " · "
			}
			tip += "未保存"
		}
		item := m.Item(t.name).ID(t.path).Tooltip(tip).Checked(i == active)
		if modified {
			item.Trailing("●")
		}
		item.OnClick(func() { a.setPaneActive(pane, i) })
	}
}

// editorTabs is the strip of open files above a pane.
func (a *App) editorTabs(pane *ui.Signal[int]) {
	strip := ui.Row().
		Style(s.Height(densityHeaderHeight), s.Width(s.Fill), s.PaddingLeft(10), s.PaddingRight(6), s.Gap(2),
			s.Align(s.Center), s.Overflow(s.ClipX))
	stripSize := strip.Size()
	strip.Children(func() {
		ui.For(func() []*tab {
			a.tick.Get()
			return a.tabs.Get()
		}, func(t *tab) string { return t.path }, func(t *tab) {
			ui.Show(func() bool {
				i, _ := a.tabFor(t.path)
				if i < 0 {
					return false
				}
				start, end, _ := a.tabStripRange(pane, stripSize.Get().Width)
				return i >= start && i < end
			}, func() {
				active := func() bool {
					i, _ := a.tabFor(t.path)
					return i >= 0 && i == pane.Get()
				}
				ui.Row().
					Group().
					Role(ui.RoleTab).
					Label(t.name).
					AccessSelected(active).
					Focusable().FocusRing(false).
					OnKey(func(k ui.KeyEvent) bool {
						if (k.Key == ui.KeyEnter || k.Key == ui.KeySpace) && k.Mods == 0 {
							if i, _ := a.tabFor(t.path); i >= 0 {
								a.setPaneActive(pane, i)
							}
							return true
						}
						return false
					}).
					Style(s.Height(26), s.MaxWidth(tabStripTabMax), s.NoShrink(true), s.Radius(radiusSM),
						s.PaddingLeft(8), s.PaddingRight(4), s.Gap(4), s.Align(s.Center), s.Cursor(s.CursorPointer),
						s.BorderWidth(1), s.BorderColor(s.Transparent), s.Position(s.Relative), s.Overflow(s.Clip),
						s.Dynamic(func() s.Attr {
							if a.tabDragPath.Peek() == t.path {
								return s.Of(s.Background(s.Transparent), s.Opacity(0.45))
							}
							if a.tabDropPath.Peek() == t.path {
								return s.Of(s.Background(cHoverStrong), s.BorderColor(s.Transparent))
							}
							if active() {
								return s.Of(s.Background(cTabSel), s.BorderColor(cTabBorder))
							}
							return s.Of(s.Background(s.Transparent), s.BorderColor(s.Transparent))
						}),
						s.Hover(s.Background(cHover)), uiMotion).
					Tooltip(t.rel).
					OnClick(func() {
						if i, _ := a.tabFor(t.path); i >= 0 {
							a.setPaneActive(pane, i)
						}
					}).
					ContextMenu(func(m *ui.Menu) {
						if i, _ := a.tabFor(t.path); i >= 0 {
							a.tabMenu(m, i)
						}
					}).
					DragFrom(func() any { return tabDragID(t.path) }).
					DragStartDistance(6).
					DragLook(s.Opacity(1), s.Background(cTabSel), s.Radius(radiusSM)).
					OnDragging(func(on bool) {
						if on {
							a.tabDragPath.Set(t.path)
						} else if a.tabDragPath.Peek() == t.path {
							a.tabDragPath.Set("")
						}
					}).
					OnDragOver(func(_ tabDragID, over bool) {
						if over {
							a.tabDropPath.Set(t.path)
						} else if a.tabDropPath.Peek() == t.path {
							a.tabDropPath.Set("")
						}
					}).
					OnDrop(func(id tabDragID, _ ui.Point) {
						a.tabDropPath.Set("")
						a.tabDragPath.Set("")
						from, _ := a.tabFor(string(id))
						to, _ := a.tabFor(t.path)
						if from >= 0 && to >= 0 {
							a.reorderTab(from, to)
						}
					}).
					OnPointer(func(ev ui.PointerEvent) {
						if ev.Kind == ui.PointerRelease && ev.Button == 2 {
							if i, _ := a.tabFor(t.path); i >= 0 {
								a.closeTab(i)
							}
						}
					}).
					Children(func() {
						// active tab accent underline, matching the terminal tabs
						ui.Show(active, func() {
							ui.Box().Style(s.Position(s.Absolute), s.Left(6), s.Right(6), s.Bottom(0), s.Height(2),
								s.Radius(1), s.Background(cAccent))
						})
						iconElDyn(fileIconName(t.name), 12, func() s.Color {
							if active() {
								return cAccent
							}
							return cTextMuted
						})
						ui.Text(t.name).
							Style(s.FontSize(11.5), s.NoWrap(true), s.Ellipsis("…"),
								s.Dynamic(func() s.Attr {
									if active() {
										return s.TextColor(cTextStrong)
									}
									return s.TextColor(cTextMuted)
								}))
						// Close button doubles as the unsaved dirty dot: when
						// modified show a dot that swaps to the × on hover.
						ui.ButtonBase().
							Label("关闭 "+t.name).TabStop(false).
							Style(s.Width(18), s.Height(18), s.Radius(4), s.AlignSelf(s.Center),
								s.Position(s.Relative),
								s.Cursor(s.CursorPointer), s.Hover(s.Background(cHoverStrong))).
							Tooltip("关闭").
							OnClick(func() {
								if i, _ := a.tabFor(t.path); i >= 0 {
									a.closeTab(i)
								}
							}).
							Children(func() {
								modified := t.buf != nil && t.buf.Modified()
								if modified {
									ui.Box().Style(s.Position(s.Absolute), s.Width(7), s.Height(7), s.Radius(4),
										s.Left(5.5), s.Top(5.5), s.Background(cTextSecond),
										s.Of(s.Opacity(1), s.GroupHover(s.Opacity(0))))
								}
								ui.Box().
									Style(s.Position(s.Absolute), s.Left(3), s.Top(3), s.Width(12), s.Height(12), s.Align(s.Center), s.Justify(s.Center),
										s.Dynamic(func() s.Attr {
											if modified {
												return s.Of(s.Opacity(0), s.GroupHover(s.Opacity(1)))
											}
											if active() {
												return s.Of(s.Opacity(1), s.GroupHover(s.Opacity(1)))
											}
											return s.Of(s.Opacity(0), s.GroupHover(s.Opacity(1)))
										})).
									Children(func() { iconEl("x", 12, cTextMuted) })
							})
					})
			})
		})
		ui.Spacer().Style(s.Grow(1))
		ui.Show(func() bool {
			_, _, overflow := a.tabStripRange(pane, stripSize.Get().Width)
			return overflow
		}, func() {
			toolButton("more-horizontal", "所有打开的标签", false, nil).
				PopoverMenuButton(func(m *ui.Menu) { a.tabOverflowMenu(pane, m) },
					ui.PopoverMenuButtonOptions{Placement: ui.Placement{Align: s.End}})
		})
		ui.Show(func() bool { a.tabs.Get(); return len(a.tabs.Peek()) > 0 }, func() {
			toolButton("chevron-down", "编辑器操作", false, nil).ContextMenu(func(m *ui.Menu) {
				m.Item("全部保存").Shortcut(ui.Cmd, ui.KeyS).OnClick(a.saveAll)
				m.Item("向右拆分").Shortcut(ui.Cmd, ui.KeyBackslash).OnClick(func() { a.toggleSplit("right") })
				m.Item("向下拆分").Shortcut(ui.Cmd|ui.Alt, ui.KeyBackslash).OnClick(func() { a.toggleSplit("down") })
				m.Item("关闭拆分").OnClick(func() { a.split.Set(false) })
				m.Separator()
				m.Item("关闭全部").OnClick(a.closeAllTabs)
				m.Item("转到行…").Shortcut(ui.Cmd, ui.KeyL).OnClick(func() { a.gotoOpen.Set(true) })
			})
		})
	})
}

// emptyEditor is the island's state without an open file.
func (a *App) emptyEditor() {
	ui.Column().
		Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(10)).
		Children(func() {
			iconEl("file-code", 44, cTextFaint)
			ui.Text("打开文件开始编辑").Style(s.FontSize(15), s.FontWeight(s.Medium), s.TextColor(cTextMuted))
			ui.Column().Style(s.Gap(6), s.MarginTop(6)).Children(func() {
				hintRow(ui.Cmd, ui.KeyO, "打开项目")
				hintRow(ui.Cmd, ui.KeyP, "文件查找器")
				hintRow(ui.Cmd|ui.Alt, ui.KeyP, "Television 查找")
				hintRow(ui.Cmd, ui.KeyF, "在项目中搜索")
				hintRow(ui.Cmd, ui.KeyL, "转到行")
			})
			ui.Text("双击左侧项目树中的文件").Style(s.FontSize(12), s.TextColor(cTextFaint)).Style(s.MarginTop(8))
		})
}

func hintRow(mod ui.Modifiers, key ui.Key, label string) {
	ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Width(s.Fill), s.Justify(s.End)).Children(func() {
		ui.Row().
			Style(s.Height(21), s.Radius(5), s.PaddingX(7), s.Background(cElev),
				s.BorderWidth(1), s.BorderColor(cBorder), s.Align(s.Center)).
			Children(func() {
				ui.Text(ui.ShortcutText(mod, key)).Style(s.FontSize(10.5), s.TextColor(cTextSecond), s.Font(fontMono))
			})
		ui.Text(label).Style(s.FontSize(12), s.TextColor(cTextMuted), s.MinWidth(120))
	})
}
