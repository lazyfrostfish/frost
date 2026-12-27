package appui

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"orbit/internal/lang"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// refItem is one reference location shown in the References panel.
type refItem struct {
	Path string
	Rel  string
	Line int
	Col  int
}

// lspLangKey maps the editor's display language to the LSP language id.
func lspLangKey(langName string) string {
	key := strings.ToLower(strings.TrimSpace(langName))
	if key == "" {
		return ""
	}
	if l := lang.ByID(key); l != nil && len(l.Servers) > 0 {
		return l.ID
	}
	if id := lang.LanguageByName(langName); id != "" {
		if l := lang.ByID(id); l != nil && len(l.Servers) > 0 {
			return l.ID
		}
	}
	switch key {
	case "go", "go module", "go.mod", "go workspace", "go.work":
		return "go"
	case "python":
		return "python"
	case "rust":
		return "rust"
	case "typescript", "javascript", "typescript jsx", "javascript jsx":
		return "typescript"
	}
	return ""
}

// lspDisplayLang is the display name LSPStart accepts for an LSP key.
func lspDisplayLang(key string) string {
	if l := lang.ByID(key); l != nil && l.Name != "" {
		return l.Name
	}
	switch key {
	case "go":
		return "Go"
	case "python":
		return "Python"
	case "rust":
		return "Rust"
	case "typescript":
		return "TypeScript"
	}
	return key
}

// lspServerName is the user-visible name of the language server for a tab.
func lspServerName(langName string) string {
	key := lspLangKey(langName)
	if key != "" {
		if e := lang.ServerCommandsFor(key); len(e) > 0 {
			return e[0].Command
		}
	}
	return ""
}

func (a *App) lspReadyFor(t *tab) bool {
	if t == nil || t.st == nil {
		return false
	}
	if lspLangKey(t.lang) == "" {
		a.toast("当前语言暂不支持该操作")
		return false
	}
	return true
}

func samePath(a, b string) bool {
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}

func (a *App) tabByPath(path string) *tab {
	for _, t := range a.tabs.Peek() {
		if samePath(t.path, path) {
			return t
		}
	}
	return nil
}

// beginRename opens the rename dialog with the symbol under the cursor.
func (a *App) beginRename() {
	t := a.activeTab()
	if !a.lspReadyFor(t) {
		return
	}
	snap := t.buf.Snapshot()
	text := snap.String()
	start, end := wordRangeAt(snap, t.st.Cursor())
	if start < 0 {
		start = 0
	}
	if end > len(text) {
		end = len(text)
	}
	if start > end {
		start, end = end, start
	}
	word := text[start:end]
	if word == "" || !isWordRune([]rune(word)[0]) {
		a.toast("将光标放在要重命名的符号上")
		return
	}
	a.dlgTarget.Set(word)
	a.dlgInput.Set(word)
	a.renameSymOpen.Set(true)
}

// applyRename asks the language server for a workspace rename and applies
// the returned edits to open tabs and on-disk files.
func (a *App) applyRename(newName string) {
	t := a.activeTab()
	if t == nil {
		return
	}
	newName = strings.TrimSpace(newName)
	if newName == "" {
		a.toast("请输入新的名字")
		return
	}
	snap := t.buf.Snapshot()
	line, col := lspLineCol(snap, t.st.Cursor())
	path := t.path
	openTabs := append([]*tab(nil), a.tabs.Peek()...)
	openText := make(map[string]string, len(openTabs))
	for _, tb := range openTabs {
		if tb.buf != nil && !tb.large {
			openText[tb.path] = tb.buf.Snapshot().String()
		}
	}
	a.toast("正在重命名…")
	safeGo("appui goroutine", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		edits, err := a.svc.LSPRename(ctx, path, line, col, newName)
		if err != nil {
			a.notifyError(err)
			return
		}
		if len(edits) == 0 {
			a.notifyToast("没有可重命名的符号")
			return
		}
		total := 0
		for p, list := range edits {
			total += len(list)
			text := ""
			for tp, tt := range openText {
				if samePath(tp, p) {
					text = tt
					break
				}
			}
			if text == "" {
				if info, err := a.svc.ReadEditorFile(p); err == nil && !info.Large {
					text = info.Text
				}
			}
			if text == "" {
				continue
			}
			tmp := editor.NewBuffer(text)
			applyLSPEdits(tmp, list)
			if err := a.svc.SaveFile(p, tmp.String()); err != nil {
				a.notifyError(err)
			}
		}
		postUI(func() {
			for p, list := range edits {
				if tb := a.tabByPath(p); tb != nil && tb.st != nil && !tb.large {
					applyLSPEdits(tb.buf, list)
					tb.buf.MarkSaved()
					a.lspDidSave(tb)
				}
			}
			a.bump()
			a.applyLight(a.svc.Refresh())
			if cur := a.activeTab(); cur != nil {
				a.loadDiagnostics(cur.path)
			}
			a.toast("已重命名 " + newName + "（" + strconv.Itoa(total) + " 处）")
		})
	})
}

// formatActiveSync formats the active Go document immediately.
func (a *App) formatActiveSync() {
	t := a.activeTab()
	if t == nil {
		return
	}
	if lspLangKey(t.lang) == "" {
		a.toast("当前语言暂不支持格式化")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	edits, err := a.svc.LSPFormat(ctx, t.path)
	if err != nil {
		a.errorToast(err)
		return
	}
	if len(edits) == 0 {
		a.toast("无需格式化")
		return
	}
	applyLSPEdits(t.buf, edits)
	a.toast("已格式化 " + t.name)
}

// findReferences looks up usages of the symbol at the cursor and opens
// the References panel with the result.
func (a *App) findReferences() {
	t := a.activeTab()
	if !a.lspReadyFor(t) {
		return
	}
	snap := t.buf.Snapshot()
	line, col := lspLineCol(snap, t.st.Cursor())
	path := t.path
	root := ""
	if p := a.project.Peek(); p != nil {
		root = p.Root
	}
	a.toast("正在查找引用…")
	safeGo("appui goroutine", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		locs, err := a.svc.LSPReferences(ctx, path, line, col, true)
		if err != nil {
			a.notifyError(err)
			return
		}
		items := make([]refItem, 0, len(locs))
		for _, loc := range locs {
			rel := loc.Path
			if root != "" {
				if r, err := filepath.Rel(root, loc.Path); err == nil {
					rel = filepath.ToSlash(r)
				}
			}
			items = append(items, refItem{Path: loc.Path, Rel: rel, Line: loc.Line, Col: loc.Col})
		}
		postUI(func() {
			a.refs.Set(items)
			a.bottomOpen.Set(true)
			a.bottomTool.Set("refs")
			if len(items) == 0 {
				a.toast("没有找到引用")
			} else {
				a.toast("找到 " + strconv.Itoa(len(items)) + " 处引用")
			}
		})
	})
}

// referencesPanel lists the locations of the last Find References.
func (a *App) referencesPanel() {
	ui.Column().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		items := a.refs.Get()
		if len(items) == 0 {
			ui.Text("没有引用结果，将光标放在符号上按 Shift+F12").
				Style(s.FontSize(12), s.TextColor(cTextFaint), s.Padding(12))
			return
		}
		ui.Text(fmt.Sprintf("%d 处引用", len(items))).
			Style(s.FontSize(11.5), s.TextColor(cTextSecond), s.PaddingLeft(10), s.PaddingTop(6))
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.Padding(4)).Children(func() {
			ui.For(func() []refItem { return a.refs.Get() },
				func(r refItem) string { return fmt.Sprintf("%s:%d:%d", r.Path, r.Line, r.Col) },
				func(r refItem) {
					ui.Row().
						Style(s.Height(26), s.Width(s.Fill), s.Radius(6), s.PaddingX(8), s.Gap(8), s.Align(s.Center),
							s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), uiMotion).
						Tooltip(r.Path).
						OnClick(func() {
							a.openFile(r.Path)
							if t := a.activeTab(); t != nil && t.st != nil {
								t.st.GoTo(editorPos(r.Line, r.Col))
							}
						}).
						Children(func() {
							iconEl(fileIconName(baseName(r.Rel)), 13, cLink)
							ui.Text(r.Rel).Style(s.FontSize(12), s.TextColor(cText), s.NoWrap(true), s.Ellipsis("…"))
							ui.Spacer().Style(s.Grow(1))
							ui.Text(fmt.Sprintf("%d:%d", r.Line, r.Col)).Style(s.FontSize(11), s.TextColor(cTextFaint))
						})
				})
		})
	})
}
