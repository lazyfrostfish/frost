package appui

import (
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"orbit/internal/orbit"
)

// ---- unified diff model -------------------------------------------------

type wordSpan struct {
	Start int
	End   int
}

type diffLine struct {
	No    int
	Text  string
	Spans []wordSpan // changed byte ranges for word-level highlighting
}

// diffPair is one side-by-side row: old on the left, new on the right.
type diffPair struct {
	Kind  string // context, change, del, add
	Left  *diffLine
	Right *diffLine
}

type parsedHunk struct {
	Header   string
	Raw      string
	OldStart int
	NewStart int
	Pairs    []diffPair
}

type diffSnapshot struct {
	Rel     string
	Staged  bool
	Loading bool
	Err     string
	Hunks   []parsedHunk
}

// parseUnifiedDiff parses a unified diff into side-by-side hunk pairs and
// computes word-level change spans for paired modified lines.
func parseUnifiedDiff(text string) []parsedHunk {
	var hunks []parsedHunk
	var cur *parsedHunk
	oldNo, newNo := 0, 0
	var dels, adds []*diffLine

	flush := func() {
		if cur == nil {
			dels, adds = nil, nil
			return
		}
		n := len(dels)
		if len(adds) > n {
			n = len(adds)
		}
		for i := 0; i < n; i++ {
			var l, r *diffLine
			if i < len(dels) {
				l = dels[i]
			}
			if i < len(adds) {
				r = adds[i]
			}
			p := diffPair{Left: l, Right: r}
			switch {
			case l != nil && r != nil:
				p.Kind = "change"
				l.Spans = wordDiffSpans(l.Text, r.Text, true)
				r.Spans = wordDiffSpans(l.Text, r.Text, false)
			case l != nil:
				p.Kind = "del"
			default:
				p.Kind = "add"
			}
			cur.Pairs = append(cur.Pairs, p)
		}
		dels, adds = nil, nil
	}

	for _, raw := range splitKeepNewlines(text) {
		line := strings.TrimSuffix(strings.TrimSuffix(raw, "\n"), "\r")
		if strings.HasPrefix(line, "@@") {
			flush()
			os, ns := parseHunkHeader(line)
			hunks = append(hunks, parsedHunk{Header: line, Raw: raw, OldStart: os, NewStart: ns})
			cur = &hunks[len(hunks)-1]
			oldNo, newNo = os, ns
			continue
		}
		if cur == nil {
			continue
		}
		cur.Raw += raw
		if line == "" {
			continue
		}
		switch line[0] {
		case ' ':
			flush()
			l := &diffLine{No: oldNo, Text: line[1:]}
			r := &diffLine{No: newNo, Text: line[1:]}
			cur.Pairs = append(cur.Pairs, diffPair{Kind: "context", Left: l, Right: r})
			oldNo++
			newNo++
		case '-':
			dels = append(dels, &diffLine{No: oldNo, Text: line[1:]})
			oldNo++
		case '+':
			adds = append(adds, &diffLine{No: newNo, Text: line[1:]})
			newNo++
		case '\\':
			// "\ No newline at end of file" — kept in Raw, not rendered.
		default:
			// unexpected line; keep in raw but ignore visually
		}
	}
	flush()
	return hunks
}

func splitKeepNewlines(text string) []string {
	var out []string
	for len(text) > 0 {
		i := strings.IndexByte(text, '\n')
		if i < 0 {
			out = append(out, text)
			break
		}
		out = append(out, text[:i+1])
		text = text[i+1:]
	}
	return out
}

func parseHunkHeader(line string) (int, int) {
	fields := strings.Fields(line)
	if len(fields) < 3 {
		return 1, 1
	}
	parseStart := func(v string) int {
		v = strings.TrimPrefix(strings.TrimPrefix(v, "-"), "+")
		if i := strings.IndexByte(v, ','); i >= 0 {
			v = v[:i]
		}
		n, _ := strconv.Atoi(v)
		if n < 0 {
			n = 0
		}
		return n
	}
	return parseStart(fields[1]), parseStart(fields[2])
}

// ---- word-level diff -----------------------------------------------------

type wordToken struct {
	Start, End int
	Text       string
}

// wordTokens splits a line into words, whitespace runs and single
// punctuation characters so code changes align nicely.
func wordTokens(text string) []wordToken {
	var out []wordToken
	i := 0
	for i < len(text) {
		start := i
		r, size := utf8.DecodeRuneInString(text[i:])
		switch {
		case unicode.IsSpace(r):
			for i < len(text) {
				r2, s2 := utf8.DecodeRuneInString(text[i:])
				if !unicode.IsSpace(r2) {
					break
				}
				i += s2
			}
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '$':
			for i < len(text) {
				r2, s2 := utf8.DecodeRuneInString(text[i:])
				if !(unicode.IsLetter(r2) || unicode.IsDigit(r2) || r2 == '_' || r2 == '$') {
					break
				}
				i += s2
			}
		default:
			i += size
		}
		out = append(out, wordToken{Start: start, End: i, Text: text[start:i]})
	}
	return out
}

// wordDiffSpans returns changed byte ranges in oldText (or newText when
// wantNew is true) using an LCS over tokens.
func wordDiffSpans(oldText, newText string, wantOld bool) []wordSpan {
	if oldText == newText {
		return nil
	}
	a, b := wordTokens(oldText), wordTokens(newText)
	n, m := len(a), len(b)
	if n*m > 60000 {
		// very long lines: mark the whole side as changed
		if wantOld {
			return []wordSpan{{0, len(oldText)}}
		}
		return []wordSpan{{0, len(newText)}}
	}
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i].Text == b[j].Text {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}
	var spans []wordSpan
	addSpan := func(t wordToken) {
		if len(spans) > 0 && spans[len(spans)-1].End == t.Start {
			spans[len(spans)-1].End = t.End
			return
		}
		spans = append(spans, wordSpan{t.Start, t.End})
	}
	i, j := 0, 0
	for i < n && j < m {
		if a[i].Text == b[j].Text {
			i++
			j++
		} else if dp[i+1][j] >= dp[i][j+1] {
			if wantOld {
				addSpan(a[i])
			}
			i++
		} else {
			if !wantOld {
				addSpan(b[j])
			}
			j++
		}
	}
	for ; i < n; i++ {
		if wantOld {
			addSpan(a[i])
		}
	}
	for ; j < m; j++ {
		if !wantOld {
			addSpan(b[j])
		}
	}
	return spans
}

// ---- diff dialog ---------------------------------------------------------

// openFirstGitDiff opens the diff viewer for the first changed file,
// preferring working-tree changes over staged ones and untracked ones.
func (a *App) openFirstGitDiff() {
	d := a.gitDet.Peek()
	if len(d.Unstaged) > 0 {
		a.openGitDiff(d.Unstaged[0].Rel, false)
		return
	}
	if len(d.Untracked) > 0 {
		a.openGitDiff(d.Untracked[0].Rel, false)
		return
	}
	if len(d.Staged) > 0 {
		a.openGitDiff(d.Staged[0].Rel, true)
		return
	}
	a.toast("没有可查看的更改")
}

func (a *App) openGitDiff(rel string, staged bool) {
	if strings.TrimSpace(rel) == "" {
		return
	}
	a.diffOpen.Set(true)
	a.diffSnap.Set(&diffSnapshot{Rel: rel, Staged: staged, Loading: true})
	safeGo("appui goroutine", func() {
		out, ok := a.svc.GitDiffFor(rel, staged)
		snap := &diffSnapshot{Rel: rel, Staged: staged}
		if !ok || strings.TrimSpace(out) == "" {
			snap.Err = "没有可显示的差异"
		} else {
			snap.Hunks = parseUnifiedDiff(out)
			if len(snap.Hunks) == 0 {
				snap.Err = "没有可显示的差异"
			}
		}
		postUI(func() {
			if cur := a.diffSnap.Peek(); cur != nil && cur.Rel == rel && cur.Staged == staged {
				a.diffSnap.Set(snap)
			}
		})
	})
}

func (a *App) applyGitHunk(snap *diffSnapshot, h parsedHunk) {
	if snap == nil || a.gitBusy.Peek() {
		return
	}
	rel, staged, raw := snap.Rel, snap.Staged, h.Raw
	a.gitBusy.Set(true)
	safeGo("appui goroutine", func() {
		err := a.svc.GitApplyHunk(rel, raw, staged)
		postUI(func() {
			a.gitBusy.Set(false)
			if err != nil {
				a.toast("暂存失败：" + err.Error())
				return
			}
			if staged {
				a.toast("已取消此块的暂存")
			} else {
				a.toast("已暂存此块")
			}
			a.refreshGit()
			a.openGitDiff(rel, staged)
		})
	})
}

func (a *App) gitDiffDialog() {
	ui.Dialog(a.diffOpen, func(panel ui.Element) {
		panel.Style(s.Width(880), s.Height(650), s.Padding(0), s.Gap(0), s.Radius(radiusLG),
			s.Background(cIsland), s.BorderWidth(1), s.BorderColor(cBorder), s.Overflow(s.Clip))
		ui.Dynamic(func() {
			snap := a.diffSnap.Get()
			a.diffOpen.Get()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.Gap(0)).Children(func() {
				ui.Row().
					Style(s.Height(44), s.Width(s.Fill), s.PaddingLeft(14), s.PaddingRight(10), s.Gap(8), s.Align(s.Center)).
					Children(func() {
						iconEl("git-pull-request", 15, cTextSecond)
						ui.Text("文件差异").Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(cTextStrong))
						if snap != nil && snap.Rel != "" {
							ui.Text(baseName(snap.Rel)).Style(s.FontSize(12.5), s.TextColor(cText))
							if snap.Staged {
								badge("已暂存", cSuccess)
							} else {
								badge("工作区", cTextMuted)
							}
						}
						ui.Spacer().Style(s.Grow(1))
						if snap != nil && snap.Rel != "" && !snap.Loading {
							ui.ButtonBase().Label("刷新差异").Tooltip("刷新差异").
								Style(s.Width(26), s.Height(26), s.Radius(radiusSM), s.Cursor(s.CursorPointer),
									s.Hover(s.Background(cHover)), uiMotionFast).
								OnClick(func() { a.openGitDiff(snap.Rel, snap.Staged) }).
								Children(func() { iconEl("refresh-cw", 13, cTextMuted) })
						}
						ui.ButtonBase().Label("关闭").Tooltip("关闭").
							Style(s.Width(26), s.Height(26), s.Radius(radiusSM), s.Cursor(s.CursorPointer),
								s.Hover(s.Background(cHover)), uiMotionFast).
							OnClick(func() { a.diffOpen.Set(false) }).
							Children(func() { iconEl("x", 14, cTextMuted) })
					})
				ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(cBorder))
				ui.Show(func() bool { return snap == nil || snap.Loading }, func() {
					ui.Column().
						Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).
						Children(func() {
							iconEl("loader-circle", 22, cAccent)
							ui.Text("正在加载差异…").Style(s.FontSize(12), s.TextColor(cTextMuted))
						})
				})
				ui.Show(func() bool { return snap != nil && !snap.Loading && snap.Err != "" }, func() {
					ui.Column().
						Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).
						Children(func() {
							iconEl("circle-check", 24, cTextFaint)
							ui.Text(func() string {
								if snap == nil {
									return ""
								}
								return snap.Err
							}).Style(s.FontSize(12.5), s.TextColor(cTextMuted))
						})
				})
				ui.Show(func() bool { return snap != nil && !snap.Loading && snap.Err == "" }, func() {
					// column labels
					ui.Row().Style(s.Height(26), s.Width(s.Fill), s.Background(cFrame)).Children(func() {
						ui.Box().Style(s.Basis(0), s.Grow(1), s.PaddingLeft(10), s.Align(s.Center)).
							Children(func() { ui.Text("旧版本").Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(cTextMuted)) })
						ui.Box().Style(s.Width(1), s.Height(26), s.Background(cBorder))
						ui.Box().Style(s.Basis(0), s.Grow(1), s.PaddingLeft(10), s.Align(s.Center)).
							Children(func() { ui.Text("新版本").Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(cTextMuted)) })
					})
					ui.ScrollView().
						Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).
						Children(func() {
							ui.Column().Style(s.Width(s.Fill)).Children(func() {
								if snap == nil {
									return
								}
								for _, h := range snap.Hunks {
									h := h
									ui.Row().
										Style(s.Height(28), s.Width(s.Fill), s.Background(s.RGBA(90, 160, 255, 0.10)),
											s.PaddingLeft(8), s.PaddingRight(8), s.Gap(8), s.Align(s.Center)).
										Children(func() {
											ui.Text(h.Header).
												Style(s.Grow(1), s.MinWidth(0), s.Font(fontMono), s.FontSize(11.5), s.TextColor(cTextMuted),
													s.NoWrap(true), s.Ellipsis("…"))
											label := "暂存此块"
											if snap.Staged {
												label = "取消暂存此块"
											}
											ui.ButtonBase().Label(label).Tooltip(label).
												Style(s.Height(20), s.PaddingX(8), s.Radius(radiusXS), s.Cursor(s.CursorPointer),
													s.Background(cElev), s.Hover(s.Background(cHover)), uiMotionFast).
												OnClick(func() { a.applyGitHunk(snap, h) }).
												Children(func() {
													ui.Text(label).Style(s.FontSize(11), s.TextColor(cTextSecond))
												})
										})
									for _, p := range h.Pairs {
										diffPairRow(p)
									}
								}
							})
						})
				})
			})
		})
	})
}

func diffPairRow(p diffPair) {
	const (
		lineH = 22
	)
	delBg := s.RGBA(255, 90, 90, 0.13)
	addBg := s.RGBA(80, 200, 120, 0.13)
	emptyBg := s.RGBA(255, 255, 255, 0.015)
	leftBg, rightBg := s.Transparent, s.Transparent
	switch p.Kind {
	case "del":
		leftBg, rightBg = delBg, emptyBg
	case "add":
		leftBg, rightBg = emptyBg, addBg
	case "change":
		leftBg, rightBg = delBg, addBg
	}
	ui.Row().Style(s.Width(s.Fill), s.Height(lineH)).Children(func() {
		diffSide(p.Left, leftBg, true)
		ui.Box().Style(s.Width(1), s.Height(lineH), s.Background(cBorderSubtle))
		diffSide(p.Right, rightBg, false)
	})
}

func diffSide(ln *diffLine, bg s.Color, left bool) {
	ui.Row().Style(s.Basis(0), s.Grow(1), s.MinWidth(0), s.Height(22), s.Background(bg), s.Align(s.Center)).Children(func() {
		ui.Box().
			Style(s.Width(42), s.Height(22), s.PaddingRight(8), s.Align(s.Center), s.Justify(s.End), s.Background(bg)).
			Children(func() {
				if ln != nil && ln.No > 0 {
					ui.Text(strconv.Itoa(ln.No)).Style(s.Font(fontMono), s.FontSize(10.5), s.TextColor(cTextFaint))
				}
			})
		if ln == nil {
			ui.Box().Style(s.Grow(1))
			return
		}
		hiBg := s.RGBA(255, 90, 90, 0.42)
		if !left {
			hiBg = s.RGBA(80, 200, 120, 0.40)
		}
		spans := diffLineSpans(ln, hiBg)
		ui.Spans(spans).
			Style(s.Grow(1), s.MinWidth(0), s.Height(22), s.Font(fontMono), s.FontSize(12),
				s.TextColor(cText), s.NoWrap(true))
	})
}

func diffLineSpans(ln *diffLine, hiBg s.Color) []ui.Span {
	base := s.Of(s.TextColor(cText))
	hi := s.Of(s.TextColor(cTextStrong), s.Background(hiBg))
	if len(ln.Spans) == 0 {
		if ln.Text == "" {
			return []ui.Span{{Text: " ", Style: base}}
		}
		return []ui.Span{{Text: ln.Text, Style: base}}
	}
	spans := make([]ui.Span, 0, len(ln.Spans)*2+1)
	pos := 0
	for _, w := range ln.Spans {
		if w.Start > len(ln.Text) {
			break
		}
		if w.End > len(ln.Text) {
			w.End = len(ln.Text)
		}
		if w.Start > pos {
			spans = append(spans, ui.Span{Text: ln.Text[pos:w.Start], Style: base})
		}
		if w.End > w.Start {
			spans = append(spans, ui.Span{Text: ln.Text[w.Start:w.End], Style: hi})
		}
		if w.End > pos {
			pos = w.End
		}
	}
	if pos < len(ln.Text) {
		spans = append(spans, ui.Span{Text: ln.Text[pos:], Style: base})
	}
	if len(spans) == 0 {
		spans = append(spans, ui.Span{Text: " ", Style: base})
	}
	return spans
}

func badge(text string, color s.Color) ui.Element {
	return ui.Row().
		Style(s.Height(20), s.PaddingX(7), s.Radius(999), s.Align(s.Center),
			s.Background(s.RGBA(255, 255, 255, 0.06))).
		Children(func() {
			ui.Text(text).Style(s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(color))
		})
}

// ---- blame dialog --------------------------------------------------------

type blameSnapshot struct {
	Rel     string
	Loading bool
	Err     string
	Lines   []orbit.BlameLine
}

func (a *App) openBlameActive() {
	t := a.activeTab()
	if t == nil {
		a.toast("没有打开的文件")
		return
	}
	a.openBlame(t.rel, t.name)
}

func (a *App) openBlame(rel, name string) {
	if strings.TrimSpace(rel) == "" {
		a.toast("该文件不在项目内")
		return
	}
	a.blameOpen.Set(true)
	a.blameSnap.Set(&blameSnapshot{Rel: rel, Loading: true})
	safeGo("appui goroutine", func() {
		lines := a.svc.GitBlame(rel)
		snap := &blameSnapshot{Rel: rel, Lines: lines}
		if len(lines) == 0 {
			snap.Err = "无法获取该文件的 Blame（文件可能尚未提交）"
		}
		postUI(func() {
			if cur := a.blameSnap.Peek(); cur != nil && cur.Rel == rel {
				a.blameSnap.Set(snap)
			}
		})
	})
}

func (a *App) blameDialog() {
	ui.Dialog(a.blameOpen, func(panel ui.Element) {
		panel.Style(s.Width(900), s.Height(640), s.Padding(0), s.Gap(0), s.Radius(radiusLG),
			s.Background(cIsland), s.BorderWidth(1), s.BorderColor(cBorder), s.Overflow(s.Clip))
		ui.Dynamic(func() {
			snap := a.blameSnap.Get()
			a.blameOpen.Get()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.Gap(0)).Children(func() {
				ui.Row().
					Style(s.Height(44), s.Width(s.Fill), s.PaddingLeft(14), s.PaddingRight(10), s.Gap(8), s.Align(s.Center)).
					Children(func() {
						iconEl("git-commit-horizontal", 15, cTextSecond)
						ui.Text("Blame").Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(cTextStrong))
						if snap != nil && snap.Rel != "" {
							ui.Text(baseName(snap.Rel)).Style(s.FontSize(12.5), s.TextColor(cText))
						}
						ui.Spacer().Style(s.Grow(1))
						ui.ButtonBase().Label("关闭").Tooltip("关闭").
							Style(s.Width(26), s.Height(26), s.Radius(radiusSM), s.Cursor(s.CursorPointer),
								s.Hover(s.Background(cHover)), uiMotionFast).
							OnClick(func() { a.blameOpen.Set(false) }).
							Children(func() { iconEl("x", 14, cTextMuted) })
					})
				ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(cBorder))
				ui.Show(func() bool { return snap == nil || snap.Loading }, func() {
					ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).
						Children(func() {
							iconEl("loader-circle", 22, cAccent)
							ui.Text("正在读取 Blame…").Style(s.FontSize(12), s.TextColor(cTextMuted))
						})
				})
				ui.Show(func() bool { return snap != nil && !snap.Loading && snap.Err != "" }, func() {
					ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).
						Children(func() {
							iconEl("info", 22, cTextFaint)
							ui.Text(func() string {
								if snap == nil {
									return ""
								}
								return snap.Err
							}).Style(s.FontSize(12.5), s.TextColor(cTextMuted))
						})
				})
				ui.Show(func() bool { return snap != nil && !snap.Loading && snap.Err == "" }, func() {
					ui.Row().Style(s.Height(26), s.Width(s.Fill), s.Background(cFrame), s.Align(s.Center)).Children(func() {
						blameHead("行", 46)
						blameHead("提交", 70)
						blameHead("作者", 108)
						blameHead("日期", 86)
						ui.Box().Style(s.Basis(0), s.Grow(1), s.MinWidth(0), s.PaddingLeft(8), s.Align(s.Center)).
							Children(func() { ui.Text("代码").Style(s.FontSize(11), s.TextColor(cTextMuted)) })
					})
					ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
						ui.Column().Style(s.Width(s.Fill)).Children(func() {
							if snap == nil {
								return
							}
							for _, ln := range snap.Lines {
								ln := ln
								date := ""
								if ln.Time > 0 {
									date = time.Unix(ln.Time, 0).Format("2006-01-02")
								}
								ui.Row().
									Style(s.Height(22), s.Width(s.Fill), s.Align(s.Center), s.Hover(s.Background(cHover))).
									Tooltip(ln.Hash + " · " + ln.Author + " · " + ln.Summary).
									Children(func() {
										blameCell(strconv.Itoa(ln.Line), 46, cTextFaint, true)
										blameCell(ln.Hash, 70, cLink, false)
										blameCell(ln.Author, 108, cTextSecond, false)
										blameCell(date, 86, cTextFaint, false)
										ui.Text(ln.Text).
											Style(s.Basis(0), s.Grow(1), s.MinWidth(0), s.PaddingLeft(8), s.Font(fontMono),
												s.FontSize(11.5), s.TextColor(cText), s.NoWrap(true), s.Ellipsis("…"))
									})
							}
						})
					})
				})
			})
		})
	})
}

func blameHead(text string, w float32) {
	ui.Box().Style(s.Width(w), s.PaddingLeft(8), s.Align(s.Center), s.Shrink(0)).Children(func() {
		ui.Text(text).Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(cTextMuted))
	})
}

func blameCell(text string, w float32, color s.Color, right bool) {
	el := ui.Box().Style(s.Width(w), s.PaddingLeft(8), s.Shrink(0), s.Align(s.Center))
	if right {
		el = el.Style(s.Justify(s.End), s.PaddingLeft(0), s.PaddingRight(8))
	}
	el.Children(func() {
		ui.Text(text).Style(s.Font(fontMono), s.FontSize(11), s.TextColor(color), s.NoWrap(true), s.Ellipsis("…"))
	})
}

// ---- commit graph --------------------------------------------------------

// commitGraphRow describes one row of the ASCII commit graph.
type commitGraphRow struct {
	Lanes    []laneCell // one per drawn lane column
	NodeLane int
	Merge    bool
}

type laneCell struct {
	Active bool
	Color  int
}

var graphColors = []s.Color{
	s.Hex("#7AA2F7"), // blue
	s.Hex("#BB9AF7"), // purple
	s.Hex("#7DCFFF"), // cyan
	s.Hex("#9ECE6A"), // green
	s.Hex("#E0AF68"), // orange
	s.Hex("#F7768E"), // red
	s.Hex("#73DACA"), // teal
	s.Hex("#C0CAF5"), // periwinkle
}

// buildCommitGraph assigns lanes to commits in reverse-chronological order.
func buildCommitGraph(commits []orbit.GitCommitInfo) []commitGraphRow {
	rows := make([]commitGraphRow, len(commits))
	lanes := []string{} // commit hash expected on each lane
	laneColor := []int{}
	nextColor := 0
	maxLanes := 0
	for i, c := range commits {
		lane := -1
		for j, h := range lanes {
			if h == c.Hash {
				lane = j
				break
			}
		}
		if lane < 0 {
			lane = len(lanes)
			lanes = append(lanes, c.Hash)
			laneColor = append(laneColor, nextColor%len(graphColors))
			nextColor++
		}
		row := commitGraphRow{NodeLane: lane, Merge: len(c.Parents) > 1}
		if len(lanes) > maxLanes {
			maxLanes = len(lanes)
		}
		for j := range lanes {
			row.Lanes = append(row.Lanes, laneCell{Active: j < len(lanes), Color: laneColor[j]})
		}
		rows[i] = row
		// advance lanes: first parent continues in this lane; extra parents
		// open new lanes; if no parents the lane closes.
		var first, extra []string
		if len(c.Parents) > 0 {
			first = c.Parents[:1]
			extra = c.Parents[1:]
		}
		if len(first) > 0 {
			lanes[lane] = first[0]
		} else {
			lanes = append(lanes[:lane], lanes[lane+1:]...)
			laneColor = append(laneColor[:lane], laneColor[lane+1:]...)
		}
		for _, p := range extra {
			exists := false
			for _, h := range lanes {
				if h == p {
					exists = true
					break
				}
			}
			if !exists {
				lanes = append(lanes, p)
				laneColor = append(laneColor, nextColor%len(graphColors))
				nextColor++
			}
		}
	}
	for i := range rows {
		r := &rows[i]
		// pad to the widest row so the graph column has a stable width
		if len(r.Lanes) < maxLanes {
			for len(r.Lanes) < maxLanes {
				r.Lanes = append(r.Lanes, laneCell{})
			}
		}
	}
	return rows
}

// graphRowEl draws one commit's lane column: a dot for the commit and
// vertical bars for the other active lanes.
func graphRowEl(row commitGraphRow) ui.Element {
	n := len(row.Lanes)
	if n == 0 {
		n = 1
	}
	return ui.Row().Style(s.Width(float32(n*10+4)), s.Height(34), s.Shrink(0), s.Align(s.Center)).Children(func() {
		for j := 0; j < n; j++ {
			var cell laneCell
			if j < len(row.Lanes) {
				cell = row.Lanes[j]
			}
			glyph := " "
			if j == row.NodeLane {
				if row.Merge {
					glyph = "◆"
				} else {
					glyph = "●"
				}
			} else if cell.Active {
				glyph = "│"
			}
			color := cTextFaint
			if cell.Color >= 0 && cell.Color < len(graphColors) {
				color = graphColors[cell.Color]
			}
			ui.Box().Style(s.Width(10), s.Height(34), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				if glyph == " " {
					return
				}
				ui.Text(glyph).Style(s.Font(fontMono), s.FontSize(11.5), s.TextColor(color))
			})
		}
	})
}

func (a *App) blameToolbarButton() ui.Element {
	return ui.ButtonBase().Label("查看当前文件 Blame").Tooltip("查看当前文件 Blame").
		Style(s.Width(24), s.Height(24), s.Radius(radiusXS), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(cHover)), uiMotionFast).
		OnClick(a.openBlameActive).
		Children(func() { iconEl("git-commit-horizontal", 13, cTextMuted) })
}
