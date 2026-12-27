package appui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"orbit/internal/orbit"
	"orbit/internal/textenc"
)

func editorText(info orbit.FileInfo) (string, bool) {
	if !info.Large || int64(len(info.Text)) >= info.Size {
		return info.Text, false
	}
	cut := len(info.Text)
	if i := strings.LastIndexByte(info.Text, '\n'); i > cut/2 {
		cut = i + 1
	} else {
		// Avoid splitting a UTF-8 character on a long single line.
		for start := cut - 1; start >= 0 && start >= cut-utf8.UTFMax; start-- {
			if utf8.RuneStart(info.Text[start]) {
				if !utf8.FullRuneInString(info.Text[start:]) {
					cut = start
				}
				break
			}
		}
	}
	return info.Text[:cut] + fmt.Sprintf("\n\n…… 文件较大（%d MB），已截断为前 %d MB 只读预览 ……\n", (info.Size+(1<<20)-1)>>20, cut>>20), true
}

func (a *App) reloadTab(t *tab) {
	if t == nil {
		return
	}
	info, err := a.svc.ReadEditorFile(t.path)
	if err != nil {
		a.errorToast(err)
		return
	}
	// Editing, syntax and LSP hooks are installed when the tab is created.
	if info.Large != t.large {
		a.toast("文件大小已跨过只读阈值，请关闭后重新打开")
		return
	}
	text, truncated := editorText(info)
	t.truncated = truncated
	t.encoding = info.Encoding
	if t.encoding == "" {
		t.encoding = textenc.UTF8
	}
	t.buf.Reset(text)
	a.bump()
	if !t.large {
		a.refreshDiffBases()
	}
}

func (a *App) saveActive() { a.saveTab(a.activeTab()) }

// writeTab is shared by explicit saves, save-all, autosave and run-before-save.
// A read-only buffer may contain a truncated preview and must never be written.
func (a *App) writeTab(t *tab) bool {
	if t == nil || t.buf == nil || t.large {
		return false
	}
	if setFormatOnSave.Peek() {
		a.formatSync(t)
	}
	a.applySaveCleanups(t)
	if err := a.svc.SaveFileEncoded(t.path, t.buf.String(), tabEncoding(t)); err != nil {
		a.errorToast(err)
		return false
	}
	t.buf.MarkSaved()
	a.lspDidSave(t)
	return true
}

func (a *App) saveTab(t *tab) {
	if !a.writeTab(t) {
		return
	}
	a.bump()
	a.refreshGit()
	a.loadDiagnostics(t.path)
}

func (a *App) saveAll() {
	saved := false
	for _, t := range a.tabs.Peek() {
		if t.large || !t.buf.Modified() {
			continue
		}
		if !a.writeTab(t) {
			break
		}
		saved = true
	}
	if saved {
		a.bump()
		a.refreshGit()
	}
}
