package appui

import (
	"fmt"
	"strings"

	"orbit/internal/orbit"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// openDBTool shows the database tool window.
func (a *App) openDBTool() {
	a.bottomTool.Set("database")
	a.bottomOpen.Set(true)
}

// dbPanel is the SQL client tool window backed by local CLI clients.
func (a *App) dbPanel() {
	ui.Dynamic(func() {
		ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
			a.dbToolbar()
			divider()
			ui.Column().Style(s.Height(88), s.Width(s.Fill), s.PaddingLeft(10), s.PaddingRight(10), s.PaddingTop(6), s.PaddingBottom(6), s.Gap(4)).Children(func() {
				ui.Text("SQL").Style(s.FontSize(11), s.TextColor(cTextMuted))
				ui.Box().
					Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Radius(7), s.Background(cInput),
						s.BorderWidth(1), s.BorderColor(cBorder), s.Overflow(s.Clip)).
					Children(func() {
						ui.TextAreaBase(a.dbSQL).
							Placeholder("SELECT * FROM ...").
							Lines(3, 12).
							Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Padding(7), s.Radius(7),
								s.Background(s.Transparent), s.Font(fontMono), s.FontSize(11.5), s.TextColor(cText), s.BorderWidth(0))
					})
			})
			divider()
			a.dbResultView()
		})
	})
}

func (a *App) dbToolbar() {
	ui.Row().
		Style(s.Height(36), s.Width(s.Fill), s.PaddingLeft(8), s.PaddingRight(8), s.Gap(6), s.Align(s.Center)).
		Children(func() {
			ui.Box().
				Style(s.Width(96), s.Height(26), s.Radius(6), s.PaddingX(8), s.Background(cInput),
					s.BorderWidth(1), s.BorderColor(cBorder), s.Align(s.Center), s.Gap(4),
					s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), uiMotion).
				Menu(func(m *ui.Menu) {
					for _, item := range [][2]string{{"sqlite", "SQLite"}, {"postgres", "PostgreSQL"}, {"mysql", "MySQL"}} {
						kind, label := item[0], item[1]
						m.Item(label).OnClick(func() { a.dbKind.Set(kind) })
					}
				}).
				Children(func() {
					ui.Text(dbKindLabel(a.dbKind.Get())).Style(s.Grow(1), s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(cText))
					iconEl("chevron-down", 11, cTextMuted)
				})
			ui.Box().
				Style(s.Grow(1), s.Height(26), s.Radius(6), s.Background(cInput), s.BorderWidth(1), s.BorderColor(cBorder),
					s.PaddingX(7), s.Align(s.Center)).
				Children(func() {
					ui.TextInputBase(a.dbTarget).
						Placeholder(dbTargetPlaceholder(a.dbKind.Get())).
						Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Height(24), s.Padding(0),
							s.FontSize(12), s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(cText))
				})
			ui.Show(func() bool { return !a.dbBusy.Get() }, func() {
				primaryButton("运行", a.runDBQuery)
			})
			ui.Show(func() bool { return a.dbBusy.Get() }, func() {
				ui.Text("执行中…").Style(s.FontSize(11.5), s.TextColor(cTextMuted))
			})
		})
}

func dbKindLabel(kind string) string {
	switch kind {
	case "postgres":
		return "PostgreSQL"
	case "mysql":
		return "MySQL"
	default:
		return "SQLite"
	}
}

func dbTargetPlaceholder(kind string) string {
	switch kind {
	case "postgres":
		return "postgres://user:pass@host:5432/db"
	case "mysql":
		return "mysql://user:pass@host:3306/db"
	default:
		return "数据库文件路径（留空为 :memory:）"
	}
}

func (a *App) dbResultView() {
	resp := a.dbOutput.Get()
	if resp == nil {
		ui.Column().
			Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(6)).
			Children(func() {
				iconEl("database", 22, cTextFaint)
				ui.Text("输入 SQL 后点击运行").Style(s.FontSize(12), s.TextColor(cTextMuted))
				ui.Text("使用本机的 sqlite3 / psql / mysql 客户端执行，无需内置驱动").
					Style(s.FontSize(11), s.TextColor(cTextFaint))
			})
		return
	}
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.PaddingLeft(10), s.PaddingRight(10), s.PaddingTop(6), s.Gap(4)).Children(func() {
		if resp.Err != "" {
			ui.Text("错误 · "+resp.Err).Style(s.FontSize(11.5), s.TextColor(cDanger), s.NoWrap(true), s.Ellipsis("…"))
		} else {
			ui.Text(fmt.Sprintf("完成 · %d ms", resp.DurationMs)).Style(s.FontSize(11.5), s.TextColor(cSuccess))
		}
		ui.Box().
			Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Radius(7), s.Background(cInput),
				s.BorderWidth(1), s.BorderColor(cBorder), s.Overflow(s.Clip)).
			Children(func() {
				ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Padding(8)).Children(func() {
					ui.Text(strings.TrimRight(resp.Output, "\n")).Style(s.FontSize(11), s.Font(fontMono), s.TextColor(cText))
				})
			})
	})
}

func (a *App) runDBQuery() {
	if a.dbBusy.Peek() {
		return
	}
	req := orbit.DBRequest{
		Kind:   a.dbKind.Peek(),
		Target: a.dbTarget.Peek(),
		Query:  a.dbSQL.Peek(),
	}
	if strings.TrimSpace(req.Query) == "" {
		a.toast("请输入 SQL 语句")
		return
	}
	a.dbBusy.Set(true)
	safeGo("appui goroutine", func() {
		res := orbit.DBRun(req)
		postUI(func() {
			r := res
			a.dbOutput.Set(&r)
			a.dbBusy.Set(false)
		})
	})
}
