package appui

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"orbit/internal/orbit"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// Global search (double-Shift "Search Everywhere") state. Package-level like
// the palette: the dialog mounts once in the window view and follows these
// signals.
var (
	globalSearchOpen = ui.NewSignal(false)
	gsQuery          = ui.NewSignal("")
	gsCategory       = ui.NewSignal("all")
	gsSel            = ui.NewSignal(0)
)

var (
	lastShiftAt   time.Time
	lastShiftCode ui.KeyCode
)

var gsCategories = []struct{ id, label, icon string }{
	{"all", "全部", "sparkles"},
	{"files", "文件", "file"},
	{"symbols", "符号", "hash"},
	{"commands", "命令", "command"},
	{"text", "文本", "file-text"},
	{"recent", "最近", "undo-2"},
}

// globalSearchResult is one row of the global search popup.
type globalSearchResult struct {
	kind   string
	title  string
	detail string
	path   string
	line   int
	icon   string
	run    func()
}

// handleDoubleShift opens the global search when Shift is tapped twice in
// quick succession. It is installed on the window's root element so it sees
// the raw modifier key events that no shortcut can name.
func handleDoubleShift(k ui.KeyEvent) bool {
	if k.Code != ui.CodeShiftLeft && k.Code != ui.CodeShiftRight {
		lastShiftAt = time.Time{}
		return false
	}
	if k.Repeat {
		return false
	}
	now := time.Now()
	if !lastShiftAt.IsZero() && now.Sub(lastShiftAt) < 420*time.Millisecond {
		lastShiftAt = time.Time{}
		lastShiftCode = 0
		openGlobalSearch()
		return true
	}
	lastShiftAt = now
	lastShiftCode = k.Code
	return false
}

func openGlobalSearch() {
	gsQuery.Set("")
	gsCategory.Set("all")
	gsSel.Set(0)
	globalSearchOpen.Set(true)
}

// mountGlobalSearch draws the Search Everywhere dialog in the window view.
func (a *App) mountGlobalSearch() {
	ui.DialogBase(globalSearchOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.42)), s.Align(s.Center), s.Justify(s.Start), s.PaddingTop(64))
		panel.
			Style(s.Width(720), s.MaxWidth(s.Percent(94)), s.Height(452), s.MaxHeight(s.Percent(92)),
				s.Padding(0), s.Gap(0), s.Radius(14), s.Background(cPopup), s.BorderWidth(1),
				s.BorderColor(cBorderStrong), s.Shadow(s.BoxShadow{X: 0, Y: 18, Blur: 48, Spread: -8, Color: s.RGBA(0, 0, 0, 0.6)}),
				s.Overflow(s.Clip), dialogMotion)
		search := newTextSearch()
		ui.OnCleanup(search.stop)
		type request struct{ root, query string }
		ui.Watch(func() request {
			cat := gsCategory.Get()
			project := a.project.Get()
			if !globalSearchOpen.Get() || (cat != "all" && cat != "text") || project == nil || a.projectLoading.Get() {
				return request{}
			}
			return request{project.Root, gsQuery.Get()}
		}, func(req, _ request) {
			search.start(a.svc, req.query, a.searchOptions(), 10)
		})
		ui.Watch(gsQuery.Get, func(_, _ string) { gsSel.Set(0) })
		// Text matches arrive asynchronously. Keep file and symbol ranking
		// independent so they are computed only once per query.
		local := ui.NewMemoFunc(func() []globalSearchResult {
			return a.globalSearchResults(gsQuery.Get(), gsCategory.Get())
		}, func(_, _ []globalSearchResult) bool { return false })
		results := ui.NewMemoFunc(func() []globalSearchResult {
			rows := local.Get()
			return a.withTextResults(rows[:len(rows):len(rows)], gsCategory.Get(), search.hits.Get())
		}, func(_, _ []globalSearchResult) bool { return false })

		var input *ui.TextInputElement
		field := ui.Row().Style(s.Width(s.Fill), s.PaddingLeft(16), s.PaddingRight(12), s.PaddingTop(13), s.PaddingBottom(13),
			s.Gap(10), s.Align(s.Center)).
			Children(func() {
				iconEl("search", 18, cTextMuted)
				input = ui.TextInput(gsQuery).
					Placeholder("搜索文件、符号、命令或文本…（Esc 关闭）").
					OnSubmit(func() { chooseGlobalSearch(results.Peek(), gsSel.Peek()) })
				input.Style(s.Grow(1), s.MinWidth(0), s.Height(28), s.Padding(0), s.Background(s.Transparent),
					s.BorderWidth(0), s.FontSize(15), s.TextColor(cText))
				input.Label("全局搜索").Focus()
				ui.Box().
					Style(s.Height(22), s.PaddingX(7), s.Radius(5), s.Background(cElev), s.BorderWidth(1),
						s.BorderColor(cBorder), s.Align(s.Center), s.Justify(s.Center)).
					Children(func() {
						ui.Text("双击 Shift").Style(s.FontSize(10), s.TextColor(cTextFaint))
					})
			})
		field.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 {
				return false
			}
			switch k.Key {
			case ui.KeyDown:
				stepGlobalSearch(results.Peek(), 1)
				return true
			case ui.KeyUp:
				stepGlobalSearch(results.Peek(), -1)
				return true
			}
			return false
		})
		ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(cBorder))

		// Category tabs.
		ui.Row().Style(s.Width(s.Fill), s.PaddingLeft(10), s.PaddingRight(10), s.PaddingTop(7), s.PaddingBottom(7), s.Gap(3), s.Align(s.Center)).
			Children(func() {
				for _, c := range gsCategories {
					c := c
					ui.Row().
						Style(s.Height(28), s.PaddingX(10), s.Radius(7), s.Gap(5), s.Align(s.Center), s.Cursor(s.CursorPointer),
							s.Dynamic(func() s.Attr {
								if gsCategory.Get() == c.id {
									return s.Of(s.Background(cSelected), s.TextColor(cAccent))
								}
								return s.Of(s.Background(s.Transparent), s.Hover(s.Background(cHover)))
							})).
						OnClick(func() {
							gsCategory.Set(c.id)
							gsSel.Set(0)
						}).
						Children(func() {
							iconElDyn(c.icon, 12, func() s.Color {
								if gsCategory.Peek() == c.id {
									return cAccent
								}
								return cTextMuted
							})
							ui.Text(c.label).Style(s.FontSize(12), s.Dynamic(func() s.Attr {
								if gsCategory.Get() == c.id {
									return s.Of(s.FontWeight(s.Medium), s.TextColor(cTextStrong))
								}
								return s.Of(s.FontWeight(s.Regular), s.TextColor(cTextSecond))
							}))
						})
				}
				ui.Spacer().Style(s.Grow(1))
				ui.Text(func() string {
					return fmt.Sprintf("%d 个结果", len(results.Get()))
				}).Style(s.FontSize(11), s.TextColor(cTextFaint))
			})
		ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(cBorderSubtle))

		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Background(cPopup)).Children(func() {
			ui.Show(func() bool { return len(results.Get()) == 0 }, func() {
				ui.Column().Style(s.Width(s.Fill), s.PaddingY(42), s.Gap(8), s.Align(s.Center)).Children(func() {
					iconEl("search", 24, cTextFaint)
					ui.Text("没有匹配的结果").Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(cTextSecond))
					ui.Text("试试文件名、符号名、命令关键词或项目文本").Style(s.FontSize(11.5), s.TextColor(cTextFaint))
				})
			})
			// Compare only visible data. Actions are closures, so look them up
			// from the current result list when a row is clicked.
			type row struct {
				index                     int
				title, detail, icon, path string
				line                      int
			}
			ui.Column().Style(s.Width(s.Fill), s.Padding(6), s.Gap(1)).Children(func() {
				ui.For(func() []row {
					rows := results.Get()
					out := make([]row, len(rows))
					for i, r := range rows {
						out[i] = row{i, r.title, r.detail, r.icon, r.path, r.line}
					}
					return out
				}, func(r row) int { return r.index }, func(r row) {
					i := r.index
					ui.Row().
						Style(s.Width(s.Fill), s.Height(40), s.Radius(7), s.PaddingLeft(10), s.PaddingRight(10), s.Gap(9), s.Align(s.Center),
							s.Cursor(s.CursorPointer), s.Position(s.Relative),
							s.Dynamic(func() s.Attr {
								if i == gsSel.Get() {
									return s.Of(s.Background(cSelected), s.TextColor(cTextStrong))
								}
								return s.Background(s.Transparent)
							}),
							s.Hover(s.Background(cHover)), uiMotionFast).
						OnClick(func() { chooseGlobalSearch(results.Peek(), i) }).
						Children(func() {
							ui.Show(func() bool { return i == gsSel.Get() }, func() {
								ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(7), s.Bottom(7), s.Width(2), s.Radius(1), s.Background(cAccent))
							})
							ui.Box().
								Style(s.Width(26), s.Height(26), s.Radius(7), s.Background(cElev), s.BorderWidth(1), s.BorderColor(cBorderSubtle),
									s.Align(s.Center), s.Justify(s.Center), s.Shrink(0)).
								Children(func() { iconEl(r.icon, 14, cTextSecond) })
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
								ui.Text(r.title).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(cTextStrong), s.NoWrap(true), s.Ellipsis("…"))
								if r.detail != "" {
									ui.Text(r.detail).Style(s.FontSize(10.5), s.TextColor(cTextMuted), s.NoWrap(true), s.Ellipsis("…"))
								}
							})
							if r.path != "" {
								ui.Text(func() string {
									if r.line > 0 {
										return fmt.Sprintf("%s:%d", r.path, r.line)
									}
									return r.path
								}()).Style(s.FontSize(10.5), s.TextColor(cTextFaint), s.NoWrap(true), s.Ellipsis("…"), s.MaxWidth(240))
							}
							ui.Text(func() string {
								if i == gsSel.Get() {
									return "Enter"
								}
								return ""
							}).Style(s.FontSize(9.5), s.Font(cMonoSetting()), s.TextColor(cTextFaint), s.Width(32), s.Shrink(0))
						})
				})
			})
		})
		ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(cBorderSubtle))
		ui.Row().Style(s.Width(s.Fill), s.Height(28), s.PaddingLeft(12), s.PaddingRight(12), s.Gap(10), s.Align(s.Center), s.Background(cElev)).Children(func() {
			completionHint("↑↓", "选择")
			completionHint("Enter", "打开")
			completionHint("Esc", "关闭")
			ui.Spacer().Style(s.Grow(1))
			ui.Text("双击 Shift 全局搜索").Style(s.FontSize(10), s.TextColor(cTextFaint))
		})
	})
}

func cMonoSetting() string {
	if f := strings.TrimSpace(setEditorFont.Peek()); f != "" {
		return f
	}
	return fontMono
}

// stepGlobalSearch moves the selected row by delta, clamped to the results.
func stepGlobalSearch(rows []globalSearchResult, delta int) {
	if len(rows) == 0 {
		return
	}
	next := gsSel.Peek() + delta
	if next < 0 {
		next = 0
	}
	if next >= len(rows) {
		next = len(rows) - 1
	}
	gsSel.Set(next)
}

// chooseGlobalSearch runs the result at index i and closes the popup.
func chooseGlobalSearch(rows []globalSearchResult, i int) {
	if i < 0 || i >= len(rows) {
		return
	}
	r := rows[i]
	globalSearchOpen.Set(false)
	if r.run != nil {
		r.run()
	}
}

// globalSearchResults builds the ranked result list for a query and category.
func (a *App) globalSearchResults(query, cat string) []globalSearchResult {
	q := strings.ToLower(strings.TrimSpace(query))
	terms := palTerms(q)
	var out []globalSearchResult
	want := func(kind string) bool { return cat == "all" || cat == kind }

	var entries []fileFinderEntry
	if want("files") || (want("recent") && q == "") {
		entries = fileFinderEntries(a.tree.Get())
	}

	// Recent/open files.
	if want("recent") {
		tabs := a.tabs.Get()
		for i := len(tabs) - 1; i >= 0; i-- {
			t := tabs[i]
			title := t.rel
			if title == "" {
				title = t.name
			}
			if q != "" && !gsMatch(title+" "+t.path, terms) {
				continue
			}
			tt := t
			out = append(out, globalSearchResult{
				kind: "recent", title: title, detail: "打开的标签页 · " + t.lang,
				path: tt.name, line: 0, icon: "undo-2",
				run: func() { a.openFile(tt.path) },
			})
		}
		if q == "" {
			// With an empty query show project files at the bottom too.
			for _, e := range entries {
				if len(out) >= 14 {
					break
				}
				e := e
				out = append(out, globalSearchResult{
					kind: "files", title: e.name, detail: filepath.ToSlash(filepath.Dir(e.rel)), path: e.rel, icon: "file",
					run: func() { a.openFile(e.path) },
				})
			}
		}
	}

	// Files.
	if want("files") {
		type scored struct {
			e     fileFinderEntry
			score int
		}
		var files []scored
		for _, e := range entries {
			if q != "" {
				score, ok := gsScore(e.name+" "+e.rel, terms)
				if !ok {
					continue
				}
				files = append(files, scored{e, score})
			} else {
				if len(files) == 40 {
					break
				}
				files = append(files, scored{e, 1000 - len(strings.ToLower(e.name))})
			}
		}
		sort.SliceStable(files, func(i, j int) bool { return files[i].score > files[j].score })
		for i, f := range files {
			if i >= 14 {
				break
			}
			e := f.e
			out = append(out, globalSearchResult{
				kind: "files", title: e.name, detail: filepath.ToSlash(filepath.Dir(e.rel)), path: e.rel,
				icon: expuiPath(treeFileIcon(e.name)),
				run:  func() { a.openFile(e.path) },
			})
		}
	}

	// Workspace symbols from open tabs (and the active file's outline).
	if want("symbols") {
		count := 0
	tabs:
		for _, t := range a.tabs.Get() {
			if t.large || t.buf == nil {
				continue
			}
			for _, sym := range outline(t.buf.String(), t.lang) {
				if q != "" && !gsMatch(sym.Name, terms) {
					continue
				}
				out = append(out, globalSearchResult{
					kind: "symbols", title: sym.Name, detail: t.lang + " 符号 · " + t.name,
					path: t.rel, line: sym.Line, icon: chromeIcon(sym.Icon),
					run: func() {
						a.openFile(t.path)
						if nt := a.activeTab(); nt != nil && nt.st != nil {
							nt.st.GoTo(editor.Pos{Line: max(sym.Line-1, 0), Col: 0})
							nt.st.Refresh()
						}
					},
				})
				count++
				if count == 12 {
					break tabs
				}
			}
		}
	}

	// Commands through the palette's own registry.
	if want("commands") && pal.app != nil && pal.pal != nil {
		patterns := pal.paletteRows(pal.items(), q, "commands", false, palRecent.Peek())
		n := 0
		for _, row := range patterns {
			if row.header || row.item.Disabled || row.actionID == "" {
				continue
			}
			if n >= 12 {
				break
			}
			actionID := row.actionID
			title := row.item.Title
			detail := row.item.Detail
			icon := row.icon
			if icon == "" {
				icon = "command"
			}
			fn := pal.actions[actionID]
			if fn == nil {
				continue
			}
			n++
			out = append(out, globalSearchResult{
				kind: "commands", title: title, detail: detail, icon: icon,
				run: func() {
					pal.rememberRecent(actionID)
					fn()
				},
			})
		}
	}

	return out
}

func (a *App) withTextResults(out []globalSearchResult, cat string, hits []orbit.SearchHit) []globalSearchResult {
	if cat == "text" || cat == "all" {
		for i, h := range hits {
			if i >= 10 {
				break
			}
			h := h
			line := strings.TrimSpace(h.Text)
			if r := []rune(line); len(r) > 90 {
				line = string(r[:90]) + "…"
			}
			out = append(out, globalSearchResult{
				kind: "text", title: baseName(h.Rel) + ":" + fmt.Sprint(h.Line), detail: line,
				path: h.Rel, line: h.Line, icon: "file-text",
				run: func() {
					a.openFile(h.Path)
					if t := a.activeTab(); t != nil && t.st != nil {
						t.st.GoTo(editorPos(h.Line, h.Col))
						t.st.Refresh()
					}
				},
			})
		}
	}

	if cat == "all" {
		// Keep the order recent/files/symbols/commands/text and cap the list.
		if len(out) > 26 {
			out = out[:26]
		}
	}
	return out
}

func gsMatch(text string, terms [][]rune) bool {
	_, ok := gsScore(text, terms)
	return ok
}

func gsScore(text string, terms [][]rune) (int, bool) {
	if len(terms) == 0 {
		return 0, true
	}
	total := 0
	low := strings.ToLower(text)
	for _, term := range terms {
		s, ok := palFuzzy(low, term)
		if !ok {
			return 0, false
		}
		total += s
	}
	return total, true
}
