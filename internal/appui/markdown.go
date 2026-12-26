package appui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"orbit/internal/textenc"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// markdownHeading is one heading collected from a Markdown document for the
// outline/TOC sidebar.
type markdownHeading struct {
	level int
	text  string
	line  int
}

// markdownHeadings extracts ATX headings (# ... ######) with their 1-based
// source line numbers, skipping fenced code blocks.
func markdownHeadings(src string) []markdownHeading {
	var out []markdownHeading
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	inFence := false
	for i, ln := range lines {
		t := strings.TrimSpace(ln)
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence || !strings.HasPrefix(t, "#") {
			continue
		}
		level := 0
		for level < len(t) && t[level] == '#' {
			level++
		}
		if level < 1 || level > 6 {
			continue
		}
		rest := strings.TrimSpace(t[level:])
		if rest == "" && level < len(t) {
			continue
		}
		out = append(out, markdownHeading{level: level, text: rest, line: i + 1})
	}
	return out
}

// markdownBody renders the centered Markdown document inside a scroll view:
// the formatting toolbar, the optional table-of-contents sidebar and the
// rendered body constrained by the Markdown width setting.
func (a *App) markdownBody(t *tab) {
	ui.Dynamic(func() {
		themeVersion.Get()
		appLang.Get()
		setMarkdownFont.Get()
		setMarkdownFontSize.Get()
		setMarkdownWidth.Get()
		setMarkdownLineNumbers.Get()
		setMarkdownFrontMatter.Get()
		setMarkdownHeadingNums.Get()
		setMarkdownStrictNL.Get()
		setMarkdownTableWrap.Get()
		setMarkdownTOC.Get()
		setMarkdownToolbar.Get()
		if t.st == nil {
			return
		}
		opt := currentMarkdownOption()
		ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Background(editorBg())).Children(func() {
			if setMarkdownToolbar.Get() {
				a.markdownToolbar(t)
				divider()
			}
			ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
				if setMarkdownTOC.Get() {
					ui.Dynamic(func() {
						a.markdownTOC(t)
					})
				}
				ui.ScrollView().Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0)).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Padding(24), s.Align(s.Center)).Children(func() {
						width := markdownContentWidth()
						ui.Column().Style(s.Width(s.Fill), s.MaxWidth(width), s.Gap(0)).Children(func() {
							ui.Dynamic(func() {
								t.buf.Snapshot()
								renderMarkdownWith(t.buf.String(), opt)
							})
						})
					})
				})
			})
		})
	})
}

// markdownTOC is the collapsible heading navigation shown at the left of a
// Markdown preview.
func (a *App) markdownTOC(t *tab) {
	if t == nil || t.buf == nil {
		return
	}
	heads := markdownHeadings(t.buf.String())
	ui.Column().
		Style(s.Width(210), s.Shrink(0), s.Height(s.Fill), s.Background(cFrame), s.Padding(10, 8),
			s.BorderWidth(0, 0, 0, 1), s.BorderColor(cBorderSubtle), s.Gap(2)).
		Children(func() {
			ui.Row().Style(s.Gap(5), s.Align(s.Center), s.PaddingLeft(4), s.PaddingBottom(4)).Children(func() {
				iconEl("list-tree", 12, cTextMuted)
				ui.Text("标题目录").Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(cTextMuted), s.LetterSpacing(0.3))
				ui.Spacer().Style(s.Grow(1))
				ui.Text(fmt.Sprint(len(heads))).Style(s.FontSize(10.5), s.TextColor(cTextFaint))
			})
			if len(heads) == 0 {
				ui.Text("文档中没有标题").Style(s.FontSize(11.5), s.TextColor(cTextFaint), s.PaddingLeft(4), s.PaddingTop(4))
				return
			}
			ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(1)).Children(func() {
					for _, h := range heads {
						h := h
						ui.Row().
							Style(s.Width(s.Fill), s.Height(26), s.Radius(5), s.PaddingLeft(float32(4+(h.level-1)*10)), s.PaddingRight(4),
								s.Gap(4), s.Align(s.Center), s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), uiMotionFast).
							Tooltip(fmt.Sprintf("第 %d 行 · %s", h.line, h.text)).
							OnClick(func() {
								if t.st != nil {
									t.st.GoTo(editor.Pos{Line: h.line - 1, Col: 0})
									t.st.Refresh()
								}
							}).
							Children(func() {
								ui.Box().Style(s.Width(3), s.Height(3), s.Radius(2), s.Background(cAccent.Alpha(0.7)), s.Shrink(0))
								ui.Text(h.text).
									Style(s.FontSize(11.5), s.FontWeight(func() int {
										if h.level <= 2 {
											return int(s.Medium)
										}
										return int(s.Regular)
									}()), s.TextColor(func() s.Color {
										if h.level == 1 {
											return cTextStrong
										}
										return cTextSecond
									}()), s.NoWrap(true), s.Ellipsis("…"))
							})
					}
				})
			})
		})
}

// markdownToolbar is the formatting strip above a Markdown editor/preview:
// heading level, bold, italic, strike, inline code, link, lists, task list,
// quote, fenced code and table buttons that edit the buffer at the selection.
func (a *App) markdownToolbar(t *tab) {
	btn := func(icon, tip string, action func()) ui.Element {
		return iconButtonBase(tip, 26, 26, radiusSM, action, func() { iconEl(icon, 14, cTextSecond) })
	}
	txt := func(label, tip string, action func()) ui.Element {
		return ui.ButtonBase().Label(tip).Tooltip(tip).
			Style(s.Height(24), s.MinWidth(24), s.PaddingX(6), s.Radius(radiusSM), s.Cursor(s.CursorPointer),
				s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(cHover)), uiMotionFast).
			OnClick(action).
			Children(func() { ui.Text(label).Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(cTextSecond)) })
	}
	wrapSel := func(prefix, suffix, placeholder string) func() {
		return func() { mdWrapSelection(t, prefix, suffix, placeholder) }
	}
	linePrefix := func(prefix string) func() {
		return func() { mdPrefixLines(t, prefix) }
	}
	ui.Row().
		Style(s.Height(34), s.Width(s.Fill), s.PaddingLeft(8), s.PaddingRight(8), s.Gap(1), s.Align(s.Center), s.Background(cIsland)).
		Children(func() {
			txt("H1", "一级标题", linePrefix("# ")).Tooltip("一级标题")
			txt("H2", "二级标题", linePrefix("## ")).Tooltip("二级标题")
			txt("H3", "三级标题", linePrefix("### ")).Tooltip("三级标题")
			ui.Box().Style(s.Width(1), s.Height(16), s.Background(cBorder), s.MarginX(4))
			txt("B", "粗体 (Ctrl+B)", wrapSel("**", "**", "粗体文本"))
			txt("I", "斜体 (Ctrl+I)", wrapSel("*", "*", "斜体文本"))
			txt("S", "删除线", wrapSel("~~", "~~", "删除线文本"))
			txt("</>", "行内代码", wrapSel("`", "`", "code"))
			txt("链接", "插入链接", func() { mdInsertLink(t) })
			ui.Box().Style(s.Width(1), s.Height(16), s.Background(cBorder), s.MarginX(4))
			btn("list-tree", "无序列表", linePrefix("- "))
			txt("1.", "有序列表", linePrefix("1. "))
			txt("☑", "任务列表", linePrefix("- [ ] "))
			txt("❝", "引用", linePrefix("> "))
			txt("{ }", "代码块", func() { mdInsertBlock(t, "```\n", "\n```", "code") })
			txt("表格", "插入表格", func() { mdInsertBlock(t, "\n| 列 1 | 列 2 |\n| --- | --- |\n| 内容 | 内容 |\n", "", "") })
			ui.Spacer().Style(s.Grow(1))
			ui.Text("Markdown").Style(s.FontSize(10.5), s.TextColor(cTextFaint), s.Font(fontMono))
		})
}

// mdWrapSelection wraps the editor's selected text (or a placeholder) with
// prefix/suffix, selecting the inserted placeholder afterwards.
func mdWrapSelection(t *tab, prefix, suffix, placeholder string) {
	if t == nil || t.st == nil || t.buf == nil {
		return
	}
	sel := t.st.Selection()
	start, end := sel.Anchor, sel.Head
	if start > end {
		start, end = end, start
	}
	text := t.buf.Snapshot().String()
	start = max(0, min(start, len(text)))
	end = max(start, min(end, len(text)))
	inner := text[start:end]
	selStart := start + len(prefix)
	insert := prefix + inner + suffix
	if inner == "" {
		inner = placeholder
		insert = prefix + inner + suffix
	}
	t.buf.Transact(func() {
		t.buf.Edit(editor.Edit{Start: start, End: end, Text: insert})
	})
	t.st.Select(selStart, selStart+len(inner))
	t.st.Refresh()
}

// mdPrefixLines adds prefix to the start of every line touched by the
// selection.
func mdPrefixLines(t *tab, prefix string) {
	if t == nil || t.st == nil || t.buf == nil {
		return
	}
	sel := t.st.Selection()
	start, end := sel.Anchor, sel.Head
	if start > end {
		start, end = end, start
	}
	text := t.buf.Snapshot().String()
	start = max(0, min(start, len(text)))
	end = max(start, min(end, len(text)))
	lineStart := strings.LastIndexByte(text[:start], '\n') + 1
	lineEnd := len(text)
	if i := strings.IndexByte(text[end:], '\n'); i >= 0 {
		lineEnd = end + i
	}
	var out strings.Builder
	for i, ln := range strings.Split(text[lineStart:lineEnd], "\n") {
		if i > 0 {
			out.WriteByte('\n')
		}
		out.WriteString(prefix + ln)
	}
	newText := out.String()
	t.buf.Transact(func() {
		t.buf.Edit(editor.Edit{Start: lineStart, End: lineEnd, Text: newText})
	})
	t.st.Refresh()
}

// mdInsertLink wraps the selection in a Markdown link [text](url).
func mdInsertLink(t *tab) {
	if t == nil || t.st == nil || t.buf == nil {
		return
	}
	sel := t.st.Selection()
	start, end := sel.Anchor, sel.Head
	if start > end {
		start, end = end, start
	}
	text := t.buf.Snapshot().String()
	start = max(0, min(start, len(text)))
	end = max(start, min(end, len(text)))
	label := text[start:end]
	if label == "" {
		label = "链接文本"
	}
	insert := "[" + label + "](https://)"
	t.buf.Transact(func() {
		t.buf.Edit(editor.Edit{Start: start, End: end, Text: insert})
	})
	urlStart := start + len(label) + 3
	t.st.Select(urlStart, urlStart+len("https://"))
	t.st.Refresh()
}

// mdInsertBlock inserts a fenced block (code or table) at the caret.
func mdInsertBlock(t *tab, before, after, placeholder string) {
	if t == nil || t.st == nil || t.buf == nil {
		return
	}
	sel := t.st.Selection()
	at := max(0, min(sel.Head, t.buf.Snapshot().Len()))
	text := before + placeholder + after
	t.buf.Transact(func() {
		t.buf.Edit(editor.Edit{Start: at, End: at, Text: text})
	})
	if placeholder != "" {
		ps := at + len(before)
		t.st.Select(ps, ps+len(placeholder))
	}
	t.st.Refresh()
}

// markdownFullView renders the active Markdown tab as a full rendered view
// with a floating toggle back to source.
func (a *App) markdownFullView(t *tab) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Row().
			Style(s.Height(28), s.Width(s.Fill), s.PaddingLeft(12), s.PaddingRight(10), s.Gap(6), s.Align(s.Center),
				s.Background(editorBg())).
			Children(func() {
				iconEl("file-text", 13, cTextMuted)
				ui.Text(t.name).Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(cTextStrong), s.NoWrap(true))
				ui.Text("Markdown 预览").Style(s.FontSize(11), s.TextColor(cTextFaint))
				ui.Spacer().Style(s.Grow(1))
				ui.Row().
					Style(s.Height(22), s.PaddingX(8), s.Radius(5), s.Gap(4), s.Align(s.Center), s.Background(cElev),
						s.Cursor(s.CursorPointer), s.Hover(s.Background(cHover)), uiMotionFast).
					Tooltip("切回源码编辑").
					OnClick(func() { mdPreviewOpen.Set(false); mdPreviewSplit.Set(false) }).
					Children(func() {
						iconEl("pencil", 12, cTextSecond)
						ui.Text("编辑源码").Style(s.FontSize(11), s.TextColor(cTextSecond))
					})
			})
		divider()
		a.markdownBody(t)
	})
}

// markdownSplitView shows the Markdown source editor on one side and the
// rendered preview on the other, in the configured left/right position.
func (a *App) markdownSplitView(t *tab) {
	previewLeft := setMarkdownSplitPos.Peek() == "left"
	srcPane := func() ui.Element {
		return ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
			a.editorBreadcrumb(t)
			editor.View(t.st).Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill))
		})
	}
	previewPane := func() ui.Element {
		return ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
			a.markdownBody(t)
		})
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
			if previewLeft {
				previewPane()
				ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(cBorder))
				srcPane()
			} else {
				srcPane()
				ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(cBorder))
				previewPane()
			}
		})
	})
}

// markdownPasteImage saves a pasted image next to the Markdown file and
// returns the relative path to insert, honouring the Markdown paste folder
// and name templates.
func markdownPasteImage(t *tab, data []byte, ext string) (string, error) {
	if t == nil || t.path == "" {
		return "", fmt.Errorf("没有可用的 Markdown 文件路径")
	}
	if ext == "" {
		ext = "png"
	}
	dir := filepath.Dir(t.path)
	folder := strings.TrimSpace(setMarkdownPasteFolder.Peek())
	if folder == "" {
		folder = "assets"
	}
	base := strings.TrimSuffix(filepath.Base(t.path), filepath.Ext(t.path))
	now := nowStamp()
	replace := func(s string) string {
		s = strings.ReplaceAll(s, "${filename}", base)
		s = strings.ReplaceAll(s, "${date}", now)
		s = strings.ReplaceAll(s, "{filename}", base)
		s = strings.ReplaceAll(s, "{timestamp}", strings.ReplaceAll(now, ":", "-"))
		return s
	}
	folder = replace(folder)
	name := replace(strings.TrimSpace(setMarkdownPasteName.Peek()))
	if name == "" {
		name = "image-" + strings.ReplaceAll(now, ":", "-")
	}
	rel := filepath.ToSlash(filepath.Join(folder, name+"."+ext))
	target := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(target, data, 0o644); err != nil {
		return "", err
	}
	return rel, nil
}

// defaultSaveEncoding resolves the encoding new files are saved with from
// the file-encoding settings.
func defaultSaveEncoding() string {
	enc := setProjectEncoding.Peek()
	if enc == "" {
		enc = textenc.UTF8
	}
	return enc
}
