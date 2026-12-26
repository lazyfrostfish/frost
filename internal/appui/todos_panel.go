package appui

import (
	"fmt"
	"strings"
	"sync"

	"orbit/internal/orbit"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// todoItems holds the project's TODO/FIXME markers, scanned off the UI
// thread; todoMu guards the scan's bookkeeping.
var (
	todoItems = sliceSignal([]orbit.TodoItem{})
	todoBusy  = ui.NewSignal(false)
	todoMu    sync.Mutex
)

// refreshTodos rescans the project for markers in the background.
func (a *App) refreshTodos() {
	todoMu.Lock()
	if todoBusy.Peek() {
		todoMu.Unlock()
		return
	}
	todoBusy.Set(true)
	todoMu.Unlock()
	safeGo("appui goroutine", func() {
		items := a.svc.Todos()
		postUI(func() {
			todoItems.Set(items)
			todoBusy.Set(false)
		})
	})
}

// todosPanel is the TODO tool window: markers across the project, grouped
// by badge kind, each opening at its line.
func (a *App) todosPanel() {
	safeEffect(func() {
		// rescan when the project changes
		a.project.Get()
		a.refreshTodos()
	})
	ui.Dynamic(func() {
		items := todoItems.Get()
		ui.Column().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Row().
				Style(s.Height(28), s.Width(s.Fill), s.PaddingLeft(10), s.PaddingRight(6), s.Gap(6), s.Align(s.Center)).
				Children(func() {
					iconEl("circle-check", 13, cTextMuted)
					ui.Text("TODO").Style(s.FontSize(12), s.TextColor(cTextSecond))
					ui.Text(func() string {
						if todoBusy.Get() {
							return "扫描中…"
						}
						return fmt.Sprintf("%d 项", len(items))
					}).Style(s.FontSize(11.5), s.TextColor(cTextFaint))
					ui.Spacer().Style(s.Grow(1))
					toolButton("refresh-cw", "重新扫描", false, a.refreshTodos)
				})
			divider()
			if len(items) == 0 {
				ui.Column().
					Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).
					Children(func() {
						iconEl("circle-check", 26, cTextFaint)
						ui.Text("没有 TODO / FIXME 标记").Style(s.FontSize(12.5), s.TextColor(cTextMuted))
						ui.Text("在注释里写 TODO、FIXME 或 HACK，它们会出现在这里").
							Style(s.FontSize(11.5), s.TextColor(cTextFaint))
					})
				return
			}
			ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.Padding(4)).Children(func() {
				ui.For(func() []orbit.TodoItem {
					return todoItems.Get()
				}, func(t orbit.TodoItem) string {
					return fmt.Sprintf("%s:%d:%s:%s", t.Path, t.Line, t.Kind, t.Text)
				}, func(t orbit.TodoItem) {
					kind := strings.ToUpper(t.Kind)
					color := cLink
					switch kind {
					case "FIXME", "BUG":
						color = cDanger
					case "HACK", "XXX":
						color = cWarning
					case "NOTE":
						color = cSuccess
					}
					ui.Row().
						Style(s.Height(26), s.Width(s.Fill), s.Radius(6), s.PaddingX(8), s.Gap(8), s.Align(s.Center),
							s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), uiMotion).
						Tooltip(t.Path).
						OnClick(func() {
							a.openFile(t.Path)
							if tb := a.activeTab(); tb != nil && tb.st != nil {
								tb.st.GoTo(editorPos(t.Line, t.Col))
							}
						}).
						Children(func() {
							ui.Text(kind).
								Style(s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(color), s.Width(42)).
								Style(s.NoWrap(true))
							ui.Text(t.Text).Style(s.FontSize(12), s.TextColor(cText), s.NoWrap(true), s.Ellipsis("…"))
							ui.Spacer().Style(s.Grow(1))
							ui.Text(fmt.Sprintf("%s:%d", t.Rel, t.Line)).
								Style(s.FontSize(11.5), s.TextColor(cTextFaint), s.NoWrap(true))
						})
				})
			})
		})
	})
}
