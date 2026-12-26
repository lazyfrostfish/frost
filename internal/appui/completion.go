package appui

import (
	"fmt"
	"strings"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// maxPopupCompletions is how many rows the completion list shows at once.
const maxPopupCompletions = 80

// completionKindLabel is the Chinese label of a completion kind shown in the
// details pane header.
func completionKindLabel(k editor.CompletionKind) string {
	switch k {
	case editor.CompletionKeyword:
		return "关键字"
	case editor.CompletionFunction:
		return "函数"
	case editor.CompletionMethod:
		return "方法"
	case editor.CompletionVariable:
		return "变量"
	case editor.CompletionField:
		return "字段"
	case editor.CompletionType:
		return "类型"
	case editor.CompletionModule:
		return "模块"
	case editor.CompletionConstant:
		return "常量"
	case editor.CompletionSnippet:
		return "代码片段"
	default:
		return "文本"
	}
}

// completionKindIcon renders the small leading icon of a completion row. The
// symbol kinds use the bundled JetBrains ExpUI node icons (the same icons the
// IDE's completion popup shows), the remaining kinds use Lucide glyphs.
func completionKindIcon(k editor.CompletionKind, size float32) ui.Element {
	switch k {
	case editor.CompletionFunction:
		return iconEl(expuiBase("nodes/function"), size, cTextSecond)
	case editor.CompletionMethod:
		return iconEl(expuiBase("nodes/method"), size, cTextSecond)
	case editor.CompletionField:
		return iconEl(expuiBase("nodes/field"), size, cTextSecond)
	case editor.CompletionVariable:
		return iconEl(expuiBase("nodes/property"), size, cTextSecond)
	case editor.CompletionType:
		return iconEl(expuiBase("nodes/class"), size, cTextSecond)
	case editor.CompletionModule:
		return iconEl(expuiBase("nodes/module"), size, cTextSecond)
	case editor.CompletionConstant:
		return iconEl(expuiBase("nodes/constant"), size, cTextSecond)
	case editor.CompletionKeyword:
		return iconEl("hash", size-1, cLink)
	case editor.CompletionSnippet:
		return iconEl("braces", size-1, cAccent)
	default:
		return iconEl("file-code", size-1, cTextMuted)
	}
}

// completionMatchRunes marks the runes of label matched by prefix as an
// in-order subsequence, as the editor's fuzzy filter does. It highlights the
// typed part like JetBrains / Zed suggestions.
func completionMatchRunes(label, prefix string) []bool {
	r := []rune(label)
	marked := make([]bool, len(r))
	p := []rune(prefix)
	if len(p) == 0 {
		return marked
	}
	pi := 0
	for i, c := range r {
		if pi >= len(p) {
			break
		}
		if unicode.ToLower(c) == unicode.ToLower(p[pi]) {
			marked[i] = true
			pi++
		}
	}
	return marked
}

// completionLabelSpans builds the highlighted label of one suggestion row.
// It is reactive on the selected signal so changing the active row recolors
// the label without rebuilding the whole popup.
func completionLabelSpans(label, prefix, family string, size float32, selected func() bool) ui.Element {
	marked := completionMatchRunes(label, prefix)
	return ui.Spans(func() []ui.Span {
		sel := selected()
		base := s.Of(s.Font(family), s.FontSize(size), s.TextColor(cText))
		if sel {
			base = s.Of(s.Font(family), s.FontSize(size), s.FontWeight(s.Medium), s.TextColor(cTextStrong))
		}
		hi := s.Of(s.Font(family), s.FontSize(size), s.FontWeight(s.Semibold), s.TextColor(cAccent))
		if sel {
			hi = s.Of(s.Font(family), s.FontSize(size), s.FontWeight(s.Semibold), s.TextColor(cAccent))
		}
		if len(marked) == 0 {
			return []ui.Span{{Text: label, Style: base}}
		}
		var out []ui.Span
		var b strings.Builder
		var cur bool
		have := false
		flush := func() {
			if b.Len() == 0 {
				return
			}
			st := base
			if cur {
				st = hi
			}
			out = append(out, ui.Span{Text: b.String(), Style: st})
			b.Reset()
		}
		for i, r := range []rune(label) {
			m := i < len(marked) && marked[i]
			if have && m != cur {
				flush()
			}
			cur, have = m, true
			b.WriteRune(r)
		}
		flush()
		return out
	}).Style(s.Grow(1), s.NoWrap(true), s.Ellipsis("…"), s.MinWidth(0))
}

// completionFooterHint is a compact key-cap + label pair in the completion
// popup footer.
func completionFooterHint(key, label, family string) ui.Element {
	return ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
		ui.Box().
			Style(s.Height(16), s.PaddingX(4), s.Radius(4), s.Background(cElev), s.BorderWidth(1),
				s.BorderColor(cBorderSubtle), s.Align(s.Center), s.Justify(s.Center)).
			Children(func() {
				ui.Text(key).Style(s.FontSize(9), s.Font(fontMono), s.TextColor(cTextMuted))
			})
		ui.Text(label).Style(s.FontSize(10), s.TextColor(cTextFaint), s.NoWrap(true))
	})
}

// orbitCompletions draws Orbit's completion popup: an IDE-grade suggestion
// list (kind icons, prefix-highlighted monospace labels, snippet chips,
// right-aligned details, accent selection bar) with an optional
// documentation panel on the right and a compact key-hint footer.
func orbitCompletions(panel ui.Element, m *editor.CompletionMenu) {
	font := m.Font()
	items := m.Items()
	if len(items) == 0 {
		return
	}
	sel := m.Selected()
	prefix := m.Prefix()
	rowH := float32(26)
	size := float32(12.5)
	if font.Size > 0 {
		size = font.Size - 0.5
		if size < 11.5 {
			size = 11.5
		}
	}
	family := font.Family
	if family == "" {
		family = fontMono
	}
	// cols is how many rows are shown in the popup: it stays short in small
	// windows instead of running off the bottom.
	visible := min(len(items), 13)
	availW, availH := float32(0), float32(0)
	if c := ui.Current(); c != nil {
		if sz := c.Size(); sz != nil {
			availW, availH = sz.Get().Width, sz.Get().Height
		}
	}
	// The documentation pane sits beside the list when the window is wide
	// enough for both (at least 380 + 332 DIPs); in a narrow window it is
	// dropped so the popup never runs past the window's edge.
	showDocs := availW == 0 || availW >= 372+332+24
	if availH > 0 {
		maxRows := int((availH - 84) / rowH)
		if maxRows < 3 {
			maxRows = 3
		}
		if maxRows < visible {
			visible = maxRows
		}
	}
	listW := float32(372)
	const docsW = float32(332)
	contentH := rowH*float32(visible) + 8
	footerH := float32(27)
	totalH := contentH + footerH

	panel.Style(
		s.Padding(0), s.Background(cPopup), s.BorderWidth(1), s.BorderColor(cBorder),
		s.Radius(10), s.Shadow(popupShadow), s.Overflow(s.Clip),
	)

	ui.Row().Style(s.Width(s.Fill), s.Align(s.Start)).Children(func() {
		// Suggestion list + footer.
		ui.Column().Style(s.Width(listW)).Children(func() {
			// The list keeps its width and scrolls long source lines
			// sideways instead of overflowing the popup in narrow windows.
			ui.ScrollView().
				Style(s.Width(s.Fill), s.MaxHeight(contentH)).
				Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(4), s.Gap(1)).Children(func() {
						for i := 0; i < len(items) && i < maxPopupCompletions; i++ {
							i, it := i, items[i]
							selected := func() bool { return sel.Get() == i }
							row := m.Item(i).
								Style(
									s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(rowH), s.Radius(5),
									s.PaddingLeft(6), s.PaddingRight(8), s.Gap(7), s.Align(s.Center),
									s.Cursor(s.CursorPointer), s.Position(s.Relative), s.BorderWidth(0),
									s.Dynamic(func() s.Attr {
										if selected() {
											return s.Of(s.Background(cSelected), s.BorderColor(s.Transparent))
										}
										return s.Of(s.Background(s.Transparent), s.BorderColor(s.Transparent))
									}),
									s.Hover(s.Background(cHover)),
								)
							row.Children(func() {
								ui.Show(selected, func() {
									ui.Box().Style(
										s.Position(s.Absolute), s.Left(0), s.Top(5), s.Bottom(5), s.Width(2),
										s.Radius(1), s.Background(cAccent),
									)
								})
								ui.Box().
									Style(s.Width(18), s.Height(18), s.Align(s.Center), s.Justify(s.Center), s.Shrink(0)).
									Children(func() { completionKindIcon(it.Kind, 15) })
								completionLabelSpans(it.Label, prefix, family, size, selected)
								if it.Kind == editor.CompletionSnippet || it.Snippet != nil {
									ui.Box().
										Style(s.Height(15), s.PaddingX(4), s.Radius(4), s.Background(cSelected),
											s.Align(s.Center), s.Justify(s.Center), s.Shrink(0)).
										Children(func() {
											ui.Text("片段").
												Style(s.FontSize(9), s.FontWeight(s.Medium), s.TextColor(cAccent), s.NoWrap(true))
										})
								}
								if it.Detail != "" {
									ui.Text(it.Detail).
										Style(
											s.FontSize(max(size-1.5, 10)), s.NoWrap(true), s.Ellipsis("…"),
											s.MaxWidth(120), s.TextAlign(s.End), s.Shrink(0),
											s.Dynamic(func() s.Attr {
												if selected() {
													return s.TextColor(cTextSecond)
												}
												return s.TextColor(cTextFaint)
											}),
										).
										Tooltip(it.Detail)
								}
							})
						}
					})
				})
			// Footer with match count and key hints.
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(cBorderSubtle))
			ui.Row().
				Style(s.Width(s.Fill), s.Height(footerH-1), s.PaddingLeft(9), s.PaddingRight(8), s.Gap(5),
					s.Align(s.Center), s.Background(cFrame)).
				Children(func() {
					count := fmt.Sprintf("%d 项", len(items))
					if len(items) > maxPopupCompletions {
						count = fmt.Sprintf("%d / %d 项", maxPopupCompletions, len(items))
					}
					ui.Text(count).Style(s.FontSize(10), s.Font(fontMono), s.TextColor(cTextFaint), s.NoWrap(true))
					ui.Spacer().Style(s.Grow(1))
					completionFooterHint("↑↓", "选择", family)
					completionFooterHint("↵", "确认", family)
					completionFooterHint("Esc", "关闭", family)
				})
		})

		// Documentation panel: only shown when the chosen item has docs.
		ui.Dynamic(func() {
			idx := sel.Get()
			if idx < 0 || idx >= len(items) {
				idx = 0
			}
			it := items[idx]
			doc := strings.TrimSpace(it.Documentation)
			if doc == "" || !showDocs {
				return
			}
			ui.Box().Style(s.Width(1), s.Height(totalH), s.Background(cBorderSubtle))
			ui.Column().
				Style(s.Width(docsW), s.Height(totalH), s.Background(cFrame), s.Overflow(s.Clip)).
				Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(11, 13), s.Gap(9)).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(9), s.Align(s.Center)).Children(func() {
							ui.Box().
								Style(s.Width(28), s.Height(28), s.Radius(8), s.Background(cPopup), s.BorderWidth(1),
									s.BorderColor(cBorderSubtle), s.Align(s.Center), s.Justify(s.Center), s.Shrink(0)).
								Children(func() { completionKindIcon(it.Kind, 17) })
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
								ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
									ui.Text(it.Label).
										Style(s.FontSize(13), s.FontWeight(s.Semibold), s.Font(family), s.TextColor(cTextStrong),
											s.NoWrap(true), s.Ellipsis("…"), s.Shrink(1), s.MinWidth(0))
									ui.Box().
										Style(s.Height(17), s.PaddingX(5), s.Radius(4), s.Background(cSelected),
											s.Align(s.Center), s.Justify(s.Center), s.Shrink(0)).
										Children(func() {
											ui.Text(completionKindLabel(it.Kind)).
												Style(s.FontSize(9.5), s.FontWeight(s.Medium), s.TextColor(cAccent), s.NoWrap(true))
										})
								})
								if d := strings.TrimSpace(it.Detail); d != "" {
									ui.Text(d).Style(s.FontSize(10.5), s.Font(family), s.TextColor(cTextMuted),
										s.NoWrap(true), s.Ellipsis("…"), s.Width(s.Fill), s.MinWidth(0))
								}
							})
						})
						ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(cBorderSubtle))
					})
					ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
						ui.Text(doc).
							Style(s.FontSize(11.5), s.TextColor(cTextSecond), s.LineHeight(1.62),
								s.Padding(0, 13), s.PaddingBottom(12), s.Width(s.Fill))
					})
				})
		})
	})
}

var _ = fmt.Sprintf

// completionHint is one key cap + label pair used by the global search footer.
func completionHint(key, label string) ui.Element {
	return ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
		ui.Box().
			Style(s.Height(16), s.PaddingX(4), s.Radius(3), s.Background(cInput),
				s.BorderWidth(1), s.BorderColor(cBorder), s.Align(s.Center), s.Justify(s.Center)).
			Children(func() {
				ui.Text(key).Style(s.FontSize(9), s.Font(fontMono), s.TextColor(cTextMuted))
			})
		ui.Text(label).Style(s.FontSize(10), s.TextColor(cTextFaint))
	})
}
