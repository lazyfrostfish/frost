package appui

import (
	"context"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"orbit/internal/core/lsp"
	"orbit/internal/lang"
	"orbit/internal/orbit"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// wireEditor hooks a freshly opened tab to the language service: hover,
// go-to-definition, completions and pushed diagnostics.
func (a *App) wireEditor(t *tab) {
	if t.st == nil || t.buf == nil {
		return
	}
	// Capture snapshots for local completions on every editor, even for
	// languages without a configured server yet.
	if lspLangKey(t.lang) == "" {
		a.wireLocalCompletions(t)
		return
	}
	t.lspOpened = false
	t.lspClosed = false

	t.st.OnHover = func(r editor.HoverRequest) {
		snap := t.buf.Snapshot()
		line, col := lspLineCol(snap, r.Offset)
		start, end := wordRangeAt(snap, r.Offset)
		snapVer := r.Version
		safeGo("appui goroutine", func() {
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
			defer cancel()
			h, err := a.svc.LSPHover(ctx, t.path, line, col)
			if err != nil || h == nil {
				return
			}
			doc := plainHover(h.Markdown)
			if doc == "" {
				return
			}
			postUI(func() {
				_ = snapVer
				t.st.ShowHover(start, end, doc, nil)
			})
		})
	}

	t.st.OnDefinition = func(off int) {
		snap := t.buf.Snapshot()
		line, col := lspLineCol(snap, off)
		safeGo("appui goroutine", func() {
			ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
			defer cancel()
			locs, err := a.svc.LSPDefinition(ctx, t.path, line, col)
			if err != nil || len(locs) == 0 {
				return
			}
			loc := locs[0]
			postUI(func() {
				a.openFile(loc.Path)
				if nt := a.activeTab(); nt != nil && nt.path == loc.Path {
					nt.st.GoTo(editor.Pos{Line: max(loc.Line-1, 0), Col: max(loc.Col-1, 0)})
				}
			})
		})
	}

	t.st.OnCompletion = func(r editor.CompletionRequest) {
		line, col := lspLineCol(t.buf.Snapshot(), r.Offset)
		reqOffset, reqVersion, prefix := r.Offset, r.Version, r.Prefix
		// Ask the language server; when no server is available/ready or it
		// returns nothing, fall back to local word completions. Slow servers
		// (gopls on first index) fall back after 350ms without blocking.
		safeGo("appui goroutine", func() {
			type result struct {
				items []editor.Completion
				err   error
			}
			ch := make(chan result, 1)
			safeGo("appui goroutine", func() {
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				defer cancel()
				raw, e := a.svc.LSPComplete(ctx, t.path, line, col)
				// Convert even on error: some servers return usable items
				// alongside a non-nil protocol error.
				ch <- result{items: convertLSPCompletions(raw), err: e}
			})
			var out []editor.Completion
			select {
			case res := <-ch:
				if res.err == nil {
					out = res.items
				}
			case <-time.After(350 * time.Millisecond):
			}
			// Merge offline builtins/templates/words with the server's list
			// so the popup is rich even while a server is warming up or only
			// returns a handful of items for the current position.
			local := localFallbackCompletions(t, t.buf.Snapshot(), prefix)
			if len(out) == 0 {
				out = local
			} else if len(local) > 0 && len(out) < 200 {
				seen := make(map[string]bool, len(out))
				for _, c := range out {
					seen[c.Label] = true
				}
				for _, c := range local {
					if c.Label == "" || seen[c.Label] {
						continue
					}
					seen[c.Label] = true
					out = append(out, c)
					if len(out) >= 240 {
						break
					}
				}
			}
			start := reqOffset - len(prefix)
			postUI(func() {
				if t.st == nil || !a.tabOpen(t) {
					return
				}
				// Drop stale responses for a buffer that moved on.
				if t.buf.Version() != reqVersion && r.Version != 0 {
					return
				}
				if len(out) > 0 {
					t.st.ShowCompletions(start, out)
				}
			})
		})
	}
}

// convertLSPCompletions maps server completion items to the editor's,
// preserving documentation and snippet templates.
func convertLSPCompletions(raw []lsp.CompletionItem) []editor.Completion {
	out := make([]editor.Completion, 0, len(raw))
	for _, it := range raw {
		if len(out) >= 500 {
			break
		}
		label := it.Label
		if label == "" {
			label = it.InsertText
		}
		if label == "" {
			continue
		}
		ins := it.InsertText
		if ins == "" {
			ins = it.Label
		}
		kind := completionKind(it.Kind)
		c := editor.Completion{
			Label:         label,
			Detail:        it.Detail,
			Kind:          kind,
			Insert:        ins,
			Documentation: plainHover(it.Documentation),
			FilterText:    it.FilterText,
		}
		if kind == editor.CompletionSnippet || it.InsertFormat == 2 {
			if sn, serr := editor.ParseSnippet(ins); serr == nil {
				c.Kind = editor.CompletionSnippet
				c.Snippet = sn
				c.Insert = ""
			}
		}
		out = append(out, c)
	}
	return out
}

// wireLocalCompletions attaches the keyword + word completion fallback to
// an editor whose language has no server configured.
func (a *App) wireLocalCompletions(t *tab) {
	t.st.OnCompletion = func(r editor.CompletionRequest) {
		snap := t.buf.Snapshot()
		reqOffset, reqVersion, prefix := r.Offset, r.Version, r.Prefix
		out := localFallbackCompletions(t, snap, prefix)
		postUI(func() {
			if t.st == nil || !a.tabOpen(t) || t.buf.Version() != reqVersion {
				return
			}
			if len(out) > 0 {
				t.st.ShowCompletions(reqOffset-len(prefix), out)
			}
		})
	}
}

// localFallbackCompletions builds rich offline completions: live templates,
// language builtins and library functions, identifiers from the current
// buffer and the language's keyword list, ranked so prefix matches come first.
func localFallbackCompletions(t *tab, snap editor.Snapshot, prefix string) []editor.Completion {
	if snap.Len() > 2<<20 {
		return nil
	}
	text := snap.String()
	seen := map[string]bool{}
	const maxLocal = 240
	out := make([]editor.Completion, 0, 96)
	addC := func(c editor.Completion) {
		if c.Label == "" || seen[c.Label] || len(out) >= maxLocal {
			return
		}
		seen[c.Label] = true
		if c.Insert == "" && c.Snippet == nil {
			c.Insert = c.Label
		}
		out = append(out, c)
	}
	for _, c := range templateCompletions(t) {
		addC(c)
	}
	for _, c := range builtinCompletionsFor(t) {
		addC(c)
	}
	addWord := func(word string, kind editor.CompletionKind, detail string) {
		if word == "" || seen[word] || word == prefix {
			return
		}
		c := editor.Completion{Label: word, Kind: kind, Insert: word, Detail: detail}
		if kind == editor.CompletionKeyword {
			c.Documentation = "关键字"
		}
		addC(c)
	}
	for i := 0; i < len(text); {
		r, sz := utf8.DecodeRuneInString(text[i:])
		if isWordRune(r) && (r < '0' || r > '9') {
			j := i + sz
			for j < len(text) {
				r2, sz2 := utf8.DecodeRuneInString(text[j:])
				if !isWordRune(r2) {
					break
				}
				j += sz2
			}
			if j-i >= 2 {
				addWord(text[i:j], editor.CompletionText, "")
			}
			i = j
			continue
		}
		i += sz
	}
	if t != nil {
		for _, kw := range languageKeywordsFor(t) {
			addWord(kw, editor.CompletionKeyword, "关键字")
		}
	}
	if prefix != "" {
		pref := strings.ToLower(prefix)
		matched := make([]editor.Completion, 0, len(out))
		rest := make([]editor.Completion, 0, len(out))
		for _, c := range out {
			if strings.HasPrefix(strings.ToLower(c.Label), pref) {
				matched = append(matched, c)
			} else {
				rest = append(rest, c)
			}
		}
		out = append(matched, rest...)
	}
	return out
}

// languageKeywordsFor picks the starter keyword list of a tab: first by its
// file name, then through the embedded language's uiMode so all languages
// share the closest keyword set.
func languageKeywordsFor(t *tab) []string {
	if t == nil {
		return nil
	}
	if kws := languageKeywords(t.name); len(kws) > 0 {
		return kws
	}
	meta := langMeta(t.lang)
	if meta == nil && t.path != "" {
		meta = lang.Match(t.path)
	}
	if meta == nil {
		return nil
	}
	mode := strings.ToLower(strings.TrimSpace(meta.UIMode))
	ext := ""
	switch mode {
	case "go", "gomod", "go template", "go workspace":
		ext = ".go"
	case "python":
		ext = ".py"
	case "rust":
		ext = ".rs"
	case "typescript", "tsx", "javascript", "jsx", "arkts", "svelte", "astro", "vue":
		ext = ".ts"
	case "java", "kotlin", "c#", "groovy", "scala":
		ext = ".java"
	case "c", "c++", "objective-c", "objective-c++", "hlsl", "shaderlab", "zig":
		ext = ".c"
	case "css", "scss", "sass", "less":
		ext = ".css"
	case "html", "xml", "jinja", "jinja html", "django template", "twig", "erb", "blade":
		ext = ".html"
	case "shell", "batch":
		ext = ".sh"
	case "sql":
		ext = ".sql"
	default:
		ext = "." + strings.ToLower(meta.ID)
	}
	return languageKeywords("file" + ext)
}

// languageKeywords returns a short starter keyword list for the editor's
// state language, used by the local completion fallback.
func languageKeywords(filename string) []string {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".go":
		return []string{"package", "import", "func", "return", "if", "else", "for", "range", "switch", "case", "default", "struct", "interface", "type", "var", "const", "map", "chan", "go", "defer", "select", "nil", "true", "false", "string", "int", "error"}
	case ".py":
		return []string{"def", "class", "return", "if", "elif", "else", "for", "while", "import", "from", "as", "with", "try", "except", "finally", "raise", "pass", "lambda", "yield", "None", "True", "False", "async", "await"}
	case ".rs":
		return []string{"fn", "let", "mut", "pub", "struct", "enum", "impl", "trait", "match", "if", "else", "for", "while", "loop", "return", "use", "mod", "crate", "self", "Self", "Some", "None", "Ok", "Err", "async", "await", "where", "type", "const"}
	case ".js", ".jsx", ".mjs", ".cjs", ".ts", ".tsx":
		return []string{"function", "const", "let", "var", "return", "if", "else", "for", "while", "class", "interface", "type", "import", "export", "default", "async", "await", "new", "this", "try", "catch", "throw", "null", "undefined", "true", "false"}
	case ".java", ".kt", ".cs":
		return []string{"class", "interface", "public", "private", "protected", "static", "final", "void", "return", "new", "if", "else", "for", "while", "switch", "case", "try", "catch", "import", "package", "extends", "implements", "null", "true", "false"}
	case ".c", ".h", ".cpp", ".cc", ".hpp":
		return []string{"int", "void", "char", "double", "float", "long", "unsigned", "return", "if", "else", "for", "while", "switch", "case", "struct", "class", "namespace", "include", "define", "const", "static", "nullptr", "true", "false"}
	case ".css", ".scss", ".less":
		return []string{"display", "position", "color", "background", "margin", "padding", "border", "font-size", "font-weight", "flex", "grid", "width", "height", "align-items", "justify-content"}
	case ".html", ".htm", ".xml", ".svg":
		return []string{"div", "span", "class", "id", "href", "src", "title", "script", "style", "link", "meta", "head", "body"}
	case ".sh", ".bash", ".zsh":
		return []string{"if", "then", "else", "fi", "for", "in", "do", "done", "while", "function", "echo", "export", "local", "return", "exit"}
	case ".sql":
		return []string{"SELECT", "FROM", "WHERE", "INSERT", "INTO", "VALUES", "UPDATE", "SET", "DELETE", "CREATE", "TABLE", "JOIN", "LEFT", "RIGHT", "GROUP", "BY", "ORDER", "LIMIT", "AS", "AND", "OR", "NOT", "NULL"}
	case ".swift":
		return []string{"import", "class", "struct", "enum", "protocol", "extension", "func", "init", "var", "let", "if", "else", "guard", "for", "in", "while", "switch", "case", "return", "throw", "throws", "try", "catch", "nil", "true", "false", "self", "Self", "public", "private", "static"}
	case ".dart":
		return []string{"import", "class", "mixin", "extension", "enum", "void", "var", "final", "const", "late", "if", "else", "for", "while", "switch", "case", "return", "throw", "try", "catch", "async", "await", "Future", "Stream", "null", "true", "false", "this", "super"}
	case ".rb":
		return []string{"def", "end", "class", "module", "if", "elsif", "else", "unless", "while", "until", "for", "in", "do", "case", "when", "begin", "rescue", "ensure", "raise", "return", "yield", "require", "attr_accessor", "nil", "true", "false", "self"}
	case ".php":
		return []string{"<?php", "function", "class", "interface", "trait", "extends", "implements", "public", "private", "protected", "static", "const", "return", "if", "else", "elseif", "foreach", "as", "for", "while", "switch", "case", "try", "catch", "throw", "new", "echo", "namespace", "use", "null", "true", "false"}
	case ".lua":
		return []string{"local", "function", "end", "if", "then", "elseif", "else", "for", "in", "do", "while", "repeat", "until", "return", "break", "and", "or", "not", "nil", "true", "false", "require", "self"}
	case ".zig":
		return []string{"const", "var", "fn", "pub", "return", "if", "else", "for", "while", "switch", "struct", "enum", "union", "error", "defer", "errdefer", "try", "catch", "comptime", "inline", "test", "null", "true", "false", "usingnamespace"}
	case ".ex", ".exs":
		return []string{"defmodule", "def", "defp", "do", "end", "if", "else", "case", "cond", "for", "with", "fn", "import", "alias", "use", "require", "pipe", "nil", "true", "false"}
	case ".hs":
		return []string{"module", "where", "import", "qualified", "as", "data", "newtype", "type", "class", "instance", "deriving", "let", "in", "case", "of", "if", "then", "else", "do", "main", "Nothing", "Just"}
	case ".jl":
		return []string{"function", "end", "struct", "mutable", "module", "using", "import", "export", "const", "local", "global", "if", "elseif", "else", "for", "in", "while", "return", "try", "catch", "finally", "throw", "begin", "let", "do", "nothing", "true", "false"}
	case ".r":
		return []string{"function", "if", "else", "for", "while", "repeat", "break", "next", "return", "library", "require", "TRUE", "FALSE", "NULL", "NA", "Inf", "NaN", "in", "next"}
	case ".pl", ".pm":
		return []string{"use", "package", "sub", "my", "our", "local", "if", "elsif", "else", "unless", "for", "foreach", "while", "until", "return", "last", "next", "die", "warn", "print", "say", "require", "undef"}
	case ".proto":
		return []string{"syntax", "package", "import", "option", "message", "enum", "service", "rpc", "returns", "repeated", "optional", "required", "oneof", "map", "reserved", "string", "int32", "int64", "bool", "bytes"}
	}
	return nil
}
func (a *App) lspEnsure(t *tab) {
	safeGo("appui goroutine", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		_, _ = a.svc.LSPStart(ctx, lspDisplayLang(lspLangKey(t.lang)))
	})
}

// lspDidOpen announces the file to gopls once the server is up and pulls
// its first diagnostics. Edits made while the server started are replayed
// as one DidChange against the latest snapshot.
func (a *App) lspDidOpen(t *tab) {
	if lspLangKey(t.lang) == "" {
		return
	}
	text := t.buf.String()
	ver := t.buf.Version()
	safeGo("appui goroutine", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		key := lspLangKey(t.lang)
		// Reflect the "starting" state right away in the chip, panel and
		// bottom indexing bar rather than waiting for initialize to finish.
		postUI(func() { a.lspReload() })
		postUI(func() { a.lspRefreshSoon(250 * time.Millisecond) })
		if _, err := a.svc.LSPStart(ctx, lspDisplayLang(key)); err != nil {
			postUI(func() { a.lspReload() })
			return
		}
		// Refresh the status bar chip / language-service panel so the
		// auto-started server shows up without a manual refresh.
		postUI(func() { a.lspReload() })
		postUI(func() { a.lspRefreshSoon(1500 * time.Millisecond) })
		if err := a.svc.LSPDidOpen(context.Background(), t.path, text, lspLangKey(t.lang)); err != nil {
			return
		}
		t.lspMu.Lock()
		if t.lspClosed {
			t.lspMu.Unlock()
			return
		}
		t.lspOpened = true
		t.lspMu.Unlock()
		cur := t.buf.Snapshot()
		if cur.Version() != ver {
			curText := cur.String()
			_ = a.svc.LSPDidChange(context.Background(), t.path, curText)
			a.fetchLSPDiagnostics(t, curText, cur.Version())
			postUI(func() { a.refreshInlays(t) })
			return
		}
		a.fetchLSPDiagnostics(t, text, ver)
		postUI(func() { a.refreshInlays(t) })
	})
}

// editorChanged debounces edits and pushes the text to gopls, then
// refreshes the diagnostics.
func (a *App) editorChanged(t *tab, snap editor.Snapshot) {
	if t.large || lspLangKey(t.lang) == "" {
		return
	}
	t.lspMu.Lock()
	if !t.lspOpened || t.lspClosed {
		t.lspMu.Unlock()
		return
	}
	if t.lspTimer != nil {
		t.lspTimer.Stop()
	}
	text := snap.String()
	ver := snap.Version()
	t.lspTimer = time.AfterFunc(350*time.Millisecond, func() {
		t.lspMu.Lock()
		closed := t.lspClosed
		t.lspMu.Unlock()
		if closed {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := a.svc.LSPDidChange(ctx, t.path, text); err != nil {
			return
		}
		a.fetchLSPDiagnostics(t, text, ver)
		postUI(func() {
			if !a.tabOpen(t) {
				return
			}
			a.refreshInlays(t)
			if setSignatureHelp.Peek() && t.sigActive {
				a.scheduleSignature(t)
			}
		})
	})
	t.lspMu.Unlock()
}

// lspDidSave reports a save so gopls can refresh its invalid caches.
func (a *App) lspDidSave(t *tab) {
	if lspLangKey(t.lang) == "" {
		return
	}
	safeGo("appui goroutine", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = a.svc.LSPDidSave(ctx, t.path)
		postUI(func() { a.refreshInlays(t) })
	})
}

// closeEditorLSP cancels pending sync work and tells gopls the file closed.
func (a *App) closeEditorLSP(t *tab) {
	if lspLangKey(t.lang) == "" {
		return
	}
	t.lspMu.Lock()
	t.lspClosed = true
	if t.lspTimer != nil {
		t.lspTimer.Stop()
		t.lspTimer = nil
	}
	t.lspMu.Unlock()
	t.sigActive = false
	t.sigSeq++
	t.inlaySeq++
	if t.sigTimer != nil {
		t.sigTimer.Stop()
		t.sigTimer = nil
	}
	safeGo("appui goroutine", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = a.svc.LSPDidClose(ctx, t.path)
	})
}

// fetchLSPDiagnostics maps the server's diagnostics for the tab into the
// editor's byte ranges and installs them.
func (a *App) fetchLSPDiagnostics(t *tab, text string, version uint64) {
	issues := a.svc.LSPDiagnostics(t.path)
	ds := make([]editor.Diagnostic, 0, len(issues))
	for _, is := range issues {
		start, end := lspRangeInText(text, is.Line, is.Col)
		sev := editor.SeverityHint
		switch strings.ToLower(is.Severity) {
		case "error":
			sev = editor.SeverityError
		case "warning":
			sev = editor.SeverityWarning
		case "info":
			sev = editor.SeverityInfo
		}
		ds = append(ds, editor.Diagnostic{
			Start: start, End: end, Severity: sev, Message: is.Message, Source: lspServerName(t.lang),
		})
	}
	postUI(func() {
		if t.st != nil {
			if setInlineDiagnostics.Peek() {
				t.st.SetDiagnostics(version, ds)
			} else {
				t.st.SetDiagnostics(version, nil)
			}
		}
	})
}

// lspLineCol converts a buffer offset to 1-based LSP line and UTF-16
// character.
func lspLineCol(snap editor.Snapshot, offset int) (line, col int) {
	p := snap.Pos(offset)
	line = p.Line + 1
	ln := snap.Line(p.Line)
	if p.Col > len(ln) {
		p.Col = len(ln)
	}
	col = ui.UTF16Len(ln[:p.Col]) + 1
	return
}

// lspRangeInText returns the byte range of the word starting at a 1-based
// LSP line and UTF-16 column in text.
func lspRangeInText(text string, line, col int) (start, end int) {
	if line < 1 {
		line = 1
	}
	off := 0
	for l := 1; l < line; l++ {
		i := strings.IndexByte(text[off:], '\n')
		if i < 0 {
			return len(text), len(text)
		}
		off += i + 1
	}
	lineEnd := len(text)
	if i := strings.IndexByte(text[off:], '\n'); i >= 0 {
		lineEnd = off + i
	}
	start = off
	units := col - 1
	if units < 0 {
		units = 0
	}
	for start < lineEnd && units > 0 {
		r, sz := utf8.DecodeRuneInString(text[start:lineEnd])
		units -= utf16.RuneLen(r)
		start += sz
	}
	if start > lineEnd {
		start = lineEnd
	}
	end = start
	for end < lineEnd {
		r, sz := utf8.DecodeRuneInString(text[end:lineEnd])
		if !isWordRune(r) {
			break
		}
		end += sz
	}
	if end == start {
		// Point at punctuation/whitespace: underline the single rune.
		if start < lineEnd {
			_, sz := utf8.DecodeRuneInString(text[start:lineEnd])
			end = start + sz
		} else {
			end = start
		}
	}
	return start, end
}

// wordRangeAt returns the byte range of the word at offset in snap.
func wordRangeAt(snap editor.Snapshot, offset int) (start, end int) {
	text := snap.String()
	if offset > len(text) {
		offset = len(text)
	}
	if offset < 0 {
		offset = 0
	}
	start, end = offset, offset
	for start > 0 {
		r, sz := utf8.DecodeLastRuneInString(text[:start])
		if !isWordRune(r) {
			break
		}
		start -= sz
	}
	for end < len(text) {
		r, sz := utf8.DecodeRuneInString(text[end:])
		if !isWordRune(r) {
			break
		}
		end += sz
	}
	if end == start && end < len(text) {
		_, sz := utf8.DecodeRuneInString(text[end:])
		end += sz
	}
	return start, end
}

func isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

// plainHover makes gopls' markdown hover presentable in the editor's
// plain hover card: code fences and inline backticks are dropped.
func plainHover(md string) string {
	s := strings.TrimSpace(md)
	if s == "" {
		return ""
	}
	s = strings.ReplaceAll(s, "```go\n", "")
	s = strings.ReplaceAll(s, "```\n", "")
	s = strings.ReplaceAll(s, "```", "")
	s = strings.ReplaceAll(s, "`", "")
	s = strings.ReplaceAll(s, "---\n", "\n")
	for strings.Contains(s, "\n\n\n") {
		s = strings.ReplaceAll(s, "\n\n\n", "\n\n")
	}
	return strings.TrimSpace(s)
}

// completionKind maps LSP CompletionItemKind numbers to the editor's icons.
func completionKind(k int) editor.CompletionKind {
	switch k {
	case 2:
		return editor.CompletionFunction
	case 3:
		return editor.CompletionMethod
	case 5, 10: // Field, Property
		return editor.CompletionField
	case 6: // Variable
		return editor.CompletionVariable
	case 7, 8, 22, 23, 25: // Class, Interface, Struct, Event, TypeParameter
		return editor.CompletionType
	case 9: // Module
		return editor.CompletionModule
	case 14: // Keyword
		return editor.CompletionKeyword
	case 15: // Snippet
		return editor.CompletionSnippet
	case 17, 21: // EnumMember, Constant
		return editor.CompletionConstant
	case 1:
		return editor.CompletionText
	default:
		return editor.CompletionText
	}
}

// _ keeps orbit imported if diagnostics helpers change shape.
var _ = orbit.IssueInfo{}
