package appui

import (
	"context"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"orbit/internal/core/lsp"

	"github.com/egoist/mygo/ui/command"
	"github.com/egoist/mygo/ui/editor"
)

// Palette modes for LSP features: the command palette doubles as the
// code-action picker and workspace-symbol search.
var (
	palActions = sliceSignal([]lsp.CodeAction{})
	palSymbols = sliceSignal([]lsp.WorkspaceSymbol{})

	palModeMu     sync.Mutex
	palActionPath string
	palActionLang string

	symMu    sync.Mutex
	symTimer *time.Timer
	symLast  string
)

// openWorkspaceSymbols opens the command palette in workspace-symbol mode
// (Ctrl+T). The items query the project's language servers as the user
// types.
func (a *App) openWorkspaceSymbols() {
	if pal.app == nil {
		return
	}
	if a.project.Peek() == nil {
		a.toast("打开项目后可用")
		return
	}
	symMu.Lock()
	symLast = ""
	if symTimer != nil {
		symTimer.Stop()
		symTimer = nil
	}
	symMu.Unlock()
	palSymbols.Set(nil)
	palMode.Set("symbols")
	st := pal.state()
	st.Label = "工作区符号"
	st.Placeholder = "输入符号名搜索…"
	st.EmptyText = "输入符号名开始搜索"
	st.Width, st.Height = 620, 360
	st.Query.Set("")
	st.Open.Set(true)
}

// openCodeActions asks the language server for code actions at the caret
// and opens the palette to pick one (Ctrl+.).
func (a *App) openCodeActions() {
	t := a.activeTab()
	if !a.lspReadyFor(t) {
		return
	}
	if pal.app == nil {
		return
	}
	snap := t.buf.Snapshot()
	line, col := lspLineCol(snap, t.st.Cursor())
	path, lang := t.path, t.lang
	safeGo("appui goroutine", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		acts, err := a.svc.LSPCodeActions(ctx, path, line, col)
		if err != nil {
			a.notifyError(err)
			return
		}
		postUI(func() {
			palActions.Set(acts)
			palModeMu.Lock()
			palActionPath, palActionLang = path, lang
			palModeMu.Unlock()
			if len(acts) == 0 {
				a.toast("没有可用的代码操作")
				return
			}
			palMode.Set("actions")
			st := pal.state()
			st.Label = "代码操作"
			st.Placeholder = "选择要应用的代码操作…"
			st.EmptyText = "没有可用的代码操作"
			st.Width, st.Height = 620, 360
			st.Query.Set("")
			st.Open.Set(true)
		})
	})
}

// scheduleWorkspaceSymbols debounces the palette query and refreshes the
// workspace symbols asynchronously.
func (a *App) scheduleWorkspaceSymbols(q string) {
	symMu.Lock()
	if q == symLast {
		symMu.Unlock()
		return
	}
	symLast = q
	if symTimer != nil {
		symTimer.Stop()
		symTimer = nil
	}
	if strings.TrimSpace(q) == "" {
		symMu.Unlock()
		return
	}
	symTimer = time.AfterFunc(160*time.Millisecond, func() {
		lang := "Go"
		if t := a.activeTab(); t != nil && lspLangKey(t.lang) != "" {
			lang = lspDisplayLang(lspLangKey(t.lang))
		}
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		syms, err := a.svc.LSPWorkspaceSymbols(ctx, lang, q)
		if err != nil {
			return
		}
		postUI(func() {
			symMu.Lock()
			same := symLast == q
			symMu.Unlock()
			if same {
				palSymbols.Set(syms)
			}
		})
	})
	symMu.Unlock()
}

// symbolPaletteItems builds the workspace-symbol palette entries.
func (a *App) symbolPaletteItems(h *paletteHost) []command.Item {
	q := ""
	if pal.pal != nil {
		q = pal.pal.Query.Get()
	}
	if strings.TrimSpace(q) != "" {
		a.scheduleWorkspaceSymbols(strings.TrimSpace(q))
	}
	if strings.TrimSpace(q) == "" {
		return nil
	}
	syms := palSymbols.Get()
	if len(syms) == 0 {
		return nil
	}
	out := make([]command.Item, 0, len(syms))
	root := ""
	if p := a.project.Peek(); p != nil {
		root = p.Root
	}
	for i, sm := range syms {
		sm := sm
		id := "sym:" + strconv.Itoa(i)
		h.actions[id] = func() {
			if sm.Path == "" {
				return
			}
			a.openFile(sm.Path)
			if nt := a.tabByPath(sm.Path); nt != nil && nt.st != nil {
				nt.st.GoTo(editor.Pos{Line: max(sm.Line-1, 0), Col: max(sm.Col-1, 0)})
				nt.st.Refresh()
			}
		}
		rel := sm.Path
		if root != "" {
			if r, err := filepath.Rel(root, sm.Path); err == nil {
				rel = filepath.ToSlash(r)
			}
		}
		detail := rel
		if sm.Container != "" {
			detail = sm.Container + " · " + rel
		}
		out = append(out, command.Item{
			ID:       id,
			Title:    sm.Name,
			Detail:   detail,
			Keywords: "symbol " + sm.Name + " " + sm.Container + " " + rel,
		})
	}
	return out
}

// actionPaletteItems builds the code-action palette entries.
func (a *App) actionPaletteItems(h *paletteHost) []command.Item {
	acts := palActions.Get()
	out := make([]command.Item, 0, len(acts))
	for i, act := range acts {
		act := act
		id := "action:" + strconv.Itoa(i)
		h.actions[id] = func() { a.applyCodeAction(act) }
		title := act.Title
		if act.Preferred {
			title = "★ " + title
		}
		detail := act.Kind
		if detail == "" {
			detail = "代码操作"
		}
		out = append(out, command.Item{
			ID:       id,
			Title:    title,
			Detail:   detail,
			Keywords: "code action quickfix refactor fix " + act.Kind + " " + act.Title,
		})
	}
	return out
}

// applyCodeAction applies one code action: workspace edits are written to
// open buffers and files, then its command (if any) is executed by the
// language server.
func (a *App) applyCodeAction(act lsp.CodeAction) {
	palModeMu.Lock()
	path, lang := palActionPath, palActionLang
	palModeMu.Unlock()
	target := a.tabByPath(path)
	if target == nil {
		target = a.activeTab()
	}
	if len(act.Edit) > 0 {
		for p, edits := range act.Edit {
			if tb := a.tabByPath(p); tb != nil && tb.buf != nil {
				if !tb.large {
					applyLSPEdits(tb.buf, edits)
				}
				continue
			}
			info, err := a.svc.ReadEditorFile(p)
			if err != nil || info.Large {
				continue
			}
			tmp := editor.NewBuffer(info.Text)
			applyLSPEdits(tmp, edits)
			if err := a.svc.SaveFile(p, tmp.String()); err != nil {
				a.notifyError(err)
			}
		}
		a.bump()
		a.applyLight(a.svc.Refresh())
		a.refreshDiffBases()
	}
	if act.Command == nil {
		if target != nil {
			snap := target.buf.Snapshot()
			a.fetchLSPDiagnostics(target, snap.String(), snap.Version())
			a.refreshInlays(target)
			a.loadDiagnostics(target.path)
		}
		a.toast("已应用: " + act.Title)
		return
	}
	display := lspDisplayLang(lspLangKey(lang))
	if display == "" {
		display = lang
	}
	cmd := act.Command.Command
	args := act.Command.Arguments
	safeGo("appui goroutine", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := a.svc.LSPExecuteCommand(ctx, display, cmd, args); err != nil {
			a.notifyError(err)
			return
		}
		postUI(func() {
			a.bump()
			a.applyLight(a.svc.Refresh())
			a.refreshDiffBases()
			if tb := a.tabByPath(path); tb != nil && tb.st != nil {
				snap := tb.buf.Snapshot()
				a.fetchLSPDiagnostics(tb, snap.String(), snap.Version())
				a.refreshInlays(tb)
				a.loadDiagnostics(tb.path)
			} else if path != "" {
				a.loadDiagnostics(path)
			}
			a.toast("已执行: " + act.Title)
		})
	})
}
