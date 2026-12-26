package appui

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

// palGroupOrder is the order the commands palette shows its groups in.
var palGroupOrder = []string{
	"文件", "编辑", "导航", "视图", "运行", "Git",
	"终端", "设置", "插件", "工具", "调试", "帮助", "其他",
}

// palGroupIcons names the small icon drawn beside each command group.
var palGroupIcons = map[string]string{
	"文件":   "file",
	"编辑":   "pencil",
	"导航":   "arrow-right",
	"视图":   "panel-left",
	"运行":   "play",
	"Git":  "git-branch",
	"终端":   "terminal",
	"设置":   "settings",
	"插件":   "package",
	"工具":   "braces",
	"调试":   "bug",
	"帮助":   "info",
	"其他":   "command",
	"符号":   "hash",
	"代码操作": "lightbulb",
}

// palCommandIcons overrides a group's icon for the commands where a more
// exact icon reads better.
var palCommandIcons = map[string]string{
	"file.save":          "save",
	"file.saveAll":       "save",
	"file.quickOpen":     "search",
	"file.open":          "folder-open",
	"file.newProject":    "rocket",
	"file.newFile":       "file-plus",
	"file.newFolder":     "folder-plus",
	"view.search":        "search",
	"view.terminal":      "terminal",
	"tool.terminalSSH":   "terminal",
	"view.todos":         "list-tree",
	"view.ai":            "sparkles",
	"run.run":            "play",
	"git.commit":         "git-commit-horizontal",
	"git.push":           "git-pull-request",
	"edit.codeActions":   "lightbulb",
	"debug.start":        "play",
	"debug.open":         "bug",
	"debug.breakpoint":   "circle-alert",
	"debug.stop":         "square",
	"help.about":         "info",
	"help.update":        "refresh-cw",
	"tool.http":          "external-link",
	"tool.settings":      "settings",
	"tool.plugins":       "package",
	"tool.television":    "search",
	"view.notifications": "bell",
}

// commandGroup names the group a command ID belongs to.
func commandGroup(id string) string {
	switch {
	case strings.HasPrefix(id, "file."):
		return "文件"
	case strings.HasPrefix(id, "edit."):
		return "编辑"
	case strings.HasPrefix(id, "nav."), strings.HasPrefix(id, "goto."):
		return "导航"
	case id == "view.terminal":
		return "终端"
	case strings.HasPrefix(id, "view."):
		return "视图"
	case strings.HasPrefix(id, "run."):
		return "运行"
	case strings.HasPrefix(id, "git."):
		return "Git"
	case id == "tool.settings":
		return "设置"
	case id == "tool.plugins":
		return "插件"
	case id == "tool.terminalSSH":
		return "终端"
	case strings.HasPrefix(id, "tool."):
		return "工具"
	case strings.HasPrefix(id, "debug."):
		return "调试"
	case strings.HasPrefix(id, "plugin."):
		return "插件"
	case strings.HasPrefix(id, "help."):
		return "帮助"
	}
	return "其他"
}

// palCommandIcon returns the icon of a command, by its own override or by
// its group's icon.
func palCommandIcon(id, group string) string {
	if name, ok := palCommandIcons[id]; ok {
		return name
	}
	if name, ok := palGroupIcons[group]; ok {
		return name
	}
	return "command"
}

// palRow is one line the palette list draws: a group heading or a command.
// key is unique in the list; actionID is the command ID choose runs, which
// a recent duplicate shares with its group entry.
type palRow struct {
	key      string
	header   bool
	recent   bool
	group    string
	icon     string
	actionID string
	item     command.Item
}

// palScored is a matched command's index in the item list and its score.
type palScored struct {
	idx   int
	score int
}

// palTerms splits a query into the terms a command must match.
func palTerms(q string) [][]rune {
	fields := strings.Fields(q)
	out := make([][]rune, len(fields))
	for i, f := range fields {
		out[i] = []rune(f)
	}
	return out
}

// paletteRows turns the palette's items into the lines to show: grouped
// commands with a "最近" section first for the commands palette, or the
// flat list of quick open, symbols or code actions. Queries filter by
// fuzzy subsequence matches.
func (h *paletteHost) paletteRows(items []command.Item, q, mode string, quick bool, recentIDs []string) []palRow {
	if len(items) == 0 {
		return nil
	}
	terms := palTerms(q)
	// The flat modes keep command.Palette's single ranked list.
	if mode != "commands" || quick {
		icon := "command"
		switch mode {
		case "symbols":
			icon = "hash"
		case "actions":
			icon = "lightbulb"
		case "files":
			icon = "file"
		}
		rows := make([]palRow, 0, len(items))
		if mode == "files" {
			type scoredRow struct {
				row   palRow
				score int
			}
			matched := make([]scoredRow, 0, len(items))
			for _, it := range items {
				score, ok := fileFinderScore(it, terms)
				if !ok {
					continue
				}
				matched = append(matched, scoredRow{
					row:   palRow{key: "item:" + it.ID, actionID: it.ID, icon: icon, item: it},
					score: score,
				})
			}
			if len(terms) > 0 {
				slices.SortStableFunc(matched, func(a, b scoredRow) int {
					return cmp.Compare(b.score, a.score)
				})
			}
			for _, m := range matched {
				rows = append(rows, m.row)
			}
			return rows
		}
		for _, it := range items {
			if _, ok := palItemScore(it, terms); !ok {
				continue
			}
			rows = append(rows, palRow{
				key: "item:" + it.ID, actionID: it.ID, icon: icon, item: it,
			})
		}
		return rows
	}

	// The recent section shows only while browsing: a search ranks every
	// command into its group instead.
	var rows []palRow
	recentSet := map[string]bool{}
	if len(terms) == 0 && len(recentIDs) > 0 {
		byID := make(map[string]command.Item, len(items))
		for _, it := range items {
			byID[it.ID] = it
		}
		var rec []palRow
		for _, id := range recentIDs {
			it, ok := byID[id]
			if !ok {
				continue
			}
			recentSet[id] = true
			group := commandGroup(id)
			rec = append(rec, palRow{
				key: "recent:" + it.ID, recent: true, group: "最近",
				icon: palCommandIcon(id, group), actionID: id, item: it,
			})
		}
		if len(rec) > 0 {
			rows = append(rows, palRow{key: "hdr:最近", header: true, group: "最近"})
			rows = append(rows, rec...)
		}
	}

	// Group the matching commands, keeping their original order within a
	// group when browsing and ranking them by score when searching.
	groups := map[string][]palScored{}
	var seenOrder []string
	for i, it := range items {
		if recentSet[it.ID] {
			continue
		}
		score, ok := palItemScore(it, terms)
		if !ok {
			continue
		}
		group := commandGroup(it.ID)
		if _, seen := groups[group]; !seen {
			seenOrder = append(seenOrder, group)
		}
		groups[group] = append(groups[group], palScored{idx: i, score: score})
	}
	ordered := make([]string, 0, len(groups))
	for _, g := range palGroupOrder {
		if _, ok := groups[g]; ok {
			ordered = append(ordered, g)
		}
	}
	for _, g := range seenOrder {
		if !slices.Contains(palGroupOrder, g) {
			ordered = append(ordered, g)
		}
	}
	for _, g := range ordered {
		matched := groups[g]
		if len(terms) > 0 {
			slices.SortStableFunc(matched, func(a, b palScored) int {
				return cmp.Compare(b.score, a.score)
			})
		}
		rows = append(rows, palRow{
			key: "hdr:" + g, header: true, group: g, icon: palGroupIcons[g],
		})
		for _, m := range matched {
			it := items[m.idx]
			rows = append(rows, palRow{
				key: "item:" + it.ID, group: g, icon: palCommandIcon(it.ID, g),
				actionID: it.ID, item: it,
			})
		}
	}
	return rows
}

// palResults holds the palette's current rows and chosen row.
type palResults struct {
	rows     []palRow
	selected int
	query    string
	focus    bool
}

// firstSelectable returns the index of the first command the keys can
// choose, or -1.
func (r *palResults) firstSelectable() int {
	for i, row := range r.rows {
		if !row.header && !row.item.Disabled {
			return i
		}
	}
	return -1
}

// chosenKey returns the key of the row the keys choose, "" for none.
func (r *palResults) chosenKey() string {
	if r.selected < 0 || r.selected >= len(r.rows) {
		return ""
	}
	row := r.rows[r.selected]
	if row.header || row.item.Disabled {
		return ""
	}
	return row.key
}

// refresh replaces the rows for query, keeping the chosen command when it
// is still shown and the query did not change.
func (r *palResults) refresh(rows []palRow, query string, force bool) {
	prevKey, prevQuery := "", r.query
	if !force && query == prevQuery {
		prevKey = r.chosenKey()
	}
	r.query = query
	r.rows = rows
	r.selected = -1
	if prevKey != "" {
		for i, row := range rows {
			if row.key == prevKey && !row.header && !row.item.Disabled {
				r.selected = i
				break
			}
		}
	}
	if r.selected < 0 {
		r.selected = r.firstSelectable()
	}
	if force || query != prevQuery || r.chosenKey() != prevKey {
		r.focus = true
	}
}

// step moves the choice delta selectable commands, stopping at the ends
// and skipping headings and disabled commands.
func (r *palResults) step(delta int) {
	if len(r.rows) == 0 || delta == 0 {
		return
	}
	for i := r.selected + delta; i >= 0 && i < len(r.rows); i += delta {
		if !r.rows[i].header && !r.rows[i].item.Disabled {
			r.selected = i
			return
		}
	}
}

// paletteContent draws the palette inside panel, keeping command.Palette's
// keyboard choices, search and modes while drawing icons, group headings,
// recent commands and shortcut previews that command.Item cannot express.
func (h *paletteHost) paletteContent(panel ui.Element) {
	state := h.pal
	label, placeholder, empty := state.Label, state.Placeholder, state.EmptyText
	if label == "" {
		label = "搜索"
	}
	if placeholder == "" {
		placeholder = "搜索"
	}
	if empty == "" {
		empty = "没有匹配的命令"
	}
	width, height := state.Width, state.Height
	if width <= 0 {
		width = 560
	}
	if height <= 0 {
		height = 320
	}
	panel.Label(label).Style(s.Width(width), s.MaxWidth(s.Percent(100)), s.MaxHeight(s.Percent(100)),
		s.Padding(8), s.Gap(8), s.Radius(12),
		dialogMotion, s.Enter(s.Opacity(0), s.Y(-10), s.Scale(0.98)), s.Exit(s.Opacity(0), s.Y(-4), s.Scale(0.97)))

	r := &palResults{}
	// The palette writes these as the matches change.
	shown := ui.NewSignalFunc[[]palRow](nil, nil).OwnedWrite()
	chosen := ui.NewSignal("").OwnedWrite()
	var list *ui.ListElement[palRow, string]
	first := true
	sync := func() {
		shown.Set(r.rows)
		chosen.Set(r.chosenKey())
		if r.focus && r.selected >= 0 && list != nil {
			list.ScrollTo(r.selected, 0)
		}
		r.focus = false
	}
	pick := func(key string) {
		i := slices.IndexFunc(r.rows, func(row palRow) bool { return row.key == key })
		if i < 0 {
			return
		}
		row := r.rows[i]
		if row.header || row.item.Disabled {
			return
		}
		state.Open.Set(false)
		h.choose(row.actionID)
	}
	step := func(n int) {
		for range max(n, -n) {
			r.step(palSign(n))
		}
		r.focus = true
		sync()
	}

	var in *ui.TextInputElement
	field := ui.Box()
	field.Children(func() {
		in = ui.TextInput(state.Query).Placeholder(placeholder).OnSubmit(func() {
			if key := r.chosenKey(); key != "" {
				pick(key)
			}
		})
		in.Label(label).Role(ui.RoleComboBox).Focus()
		// Its options always show, the matches of what is typed, in a
		// list box.
		in.AutoComplete(ui.AutoCompleteList).HasPopup(ui.PopupListBox)
		in.Expanded(true)
	})
	// The keys the field leaves move the choice.
	field.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		switch k.Key {
		case ui.KeyDown:
			step(1)
		case ui.KeyUp:
			step(-1)
		case ui.KeyPageDown:
			step(8)
		case ui.KeyPageUp:
			step(-8)
		default:
			return false
		}
		return true
	})

	rowStyle := s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12), s.Padding(5, 10), s.Radius(6))
	list = ui.List(shown, func(row palRow) string { return row.key }, func(row palRow, lr ui.ListRow) {
		if row.header {
			// A heading sticks to the top of the list while its group
			// scrolls under it, so it needs the panel's own background.
			lr.Element().Style(s.Background(s.Palette.Background), s.Padding(9, 10, 3, 10))
			ui.Text(row.group).Style(s.FontSize(11), s.FontWeight(s.Medium),
				s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			return
		}
		lr.Element().
			Style(
				s.Dynamic(func() s.Attr {
					if lr.Selected() {
						return s.Of(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
					}
					return s.Background(s.Transparent)
				}),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
			).
			OnClick(func() { pick(row.key) }).
			Disabled(row.item.Disabled)
		if row.item.Detail != "" {
			// Read after the title, which names the option.
			lr.Element().Description(row.item.Detail)
		}
		// Assistive technology reads the item chosen, as the field keeps
		// the focus: the field's active descendant.
		safeEffect(func() {
			if lr.Selected() {
				in.ActiveDescendant(lr.Element())
			}
		})
		iconElDyn(row.icon, 15, func() s.Color {
			if lr.Selected() {
				return s.Palette.AccentText
			}
			return cIcon
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(row.item.Title).Style(s.FontWeight(s.Medium), s.SingleLine(true))
			if row.item.Detail != "" {
				ui.Text(row.item.Detail).Style(s.Dynamic(func() s.Attr {
					a := s.Of(s.FontSize(12), s.SingleLine(true))
					if !lr.Selected() {
						a = s.Of(a, s.TextColor(s.Palette.TextMuted))
					}
					return a
				}))
			}
		})
		if row.recent {
			ui.Text("最近").Style(s.Dynamic(func() s.Attr {
				a := s.Of(s.FontSize(11), s.Padding(2, 6), s.Radius(4), s.SingleLine(true))
				if lr.Selected() {
					return s.Of(a, s.TextColor(s.Palette.AccentText))
				}
				return s.Of(a, s.Background(s.Palette.Surface), s.TextColor(s.Palette.TextMuted))
			}))
		}
		if row.item.Shortcut.Key != ui.KeyUnknown {
			ui.Text(ui.ShortcutText(row.item.Shortcut.Mods, row.item.Shortcut.Key)).Style(
				s.FontSize(12), s.Dynamic(func() s.Attr {
					if lr.Selected() {
						return s.TextColor(s.Palette.AccentText)
					}
					return s.TextColor(s.Palette.TextMuted)
				}))
		}
	}).Header(func(row palRow) bool { return row.header }).
		Select(chosen).
		RowLabel(func(row palRow) string {
			if row.header {
				return row.group
			}
			return row.item.Title
		}).
		RowStyle(rowStyle)
	in.Controls(list.Element)
	// The field keeps the focus, as a combo box's: the list chooses its
	// rows without taking it, from a press or by the field's keys.
	list.KeepFocus()
	safeEffect(func() {
		if chosen.Get() == "" {
			in.ActiveDescendant(ui.Element{})
		}
	})
	list.Label(label).Style(s.Height(height), s.MinHeight(0), s.Padding(0))
	ui.Show(func() bool { return len(shown.Get()) == 0 }, func() {
		ui.Text(empty).Role(ui.RoleStatus).Style(s.Padding(12), s.TextColor(s.Palette.TextMuted))
	})
	safeEffect(func() {
		items := h.items()
		q := state.Query.Get()
		mode := palMode.Get()
		quick := quickOpen.Get()
		recent := palRecent.Get()
		ui.Untrack(func() struct{} {
			rows := h.paletteRows(items, q, mode, quick, recent)
			r.refresh(rows, q, first)
			first = false
			sync()
			return struct{}{}
		})
	})
}

func palSign(n int) int {
	if n < 0 {
		return -1
	}
	return 1
}

// palItemScore scores a command against the query's terms, as
// command.Palette does: every term must match the title or the keywords.
func palItemScore(it command.Item, terms [][]rune) (int, bool) {
	score := 0
	for _, q := range terms {
		a, okA := palFuzzy(it.Title, q)
		b, okB := palFuzzy(it.Keywords, q)
		if !okA && !okB {
			return 0, false
		}
		if okA {
			a += 500
		}
		if !okA {
			a = b
		} else if okB {
			a = max(a, b)
		}
		score += a
	}
	return score, true
}

// palFuzzy matches query as a case-insensitive subsequence of text,
// favoring word starts, contiguous runs and exact matches.
func palFuzzy(text string, query []rune) (int, bool) {
	if len(query) == 0 {
		return 0, true
	}
	best, found := 0, false
	var prev rune
	pos := 0
	for _, r := range text {
		if palFoldEqual(r, query[0]) && palWordStart(prev, r, pos) {
			if score, ok := palFuzzyFrom(text, query, pos); ok && (!found || score > best) {
				best, found = score, true
			}
		}
		prev, pos = r, pos+1
	}
	if found {
		return best, true
	}
	return palFuzzyFrom(text, query, 0)
}

// palWordStart reports whether a match at pos starts a word: the start of
// the text, the run after something that is not a letter or digit, or a
// camel case hump.
func palWordStart(prev, r rune, pos int) bool {
	return pos == 0 || !unicode.IsLetter(prev) && !unicode.IsDigit(prev) || unicode.IsLower(prev) && unicode.IsUpper(r)
}

// palFuzzyFrom scores the best subsequence match starting at start.
func palFuzzyFrom(text string, query []rune, start int) (int, bool) {
	n := utf8.RuneCountInString(text)
	score, at, last, first := -n/4, 0, -2, -1
	var prev rune
	pos := 0
	for _, r := range text {
		if pos < start {
			prev, pos = r, pos+1
			continue
		}
		if palFoldEqual(r, query[at]) {
			if first < 0 {
				first = pos
			}
			score += 10 - pos
			if palWordStart(prev, r, pos) {
				score += 24
			}
			if pos == last+1 {
				score += 14
			}
			last = pos
			at++
			if at == len(query) {
				if first == 0 && last == len(query)-1 {
					score += 2000
					if n == len(query) {
						score += 2000
					}
				}
				return score, true
			}
		}
		prev = r
		pos++
	}
	return 0, false
}

// palFoldEqual reports whether a and b are equal ignoring case, as
// command.Palette matches its queries.
func palFoldEqual(a, b rune) bool {
	if a == b {
		return true
	}
	if a < utf8.RuneSelf && b < utf8.RuneSelf {
		if a >= 'A' && a <= 'Z' {
			a += 'a' - 'A'
		}
		if b >= 'A' && b <= 'Z' {
			b += 'a' - 'A'
		}
		return a == b
	}
	for r := unicode.SimpleFold(a); r != a; r = unicode.SimpleFold(r) {
		if r == b {
			return true
		}
	}
	return false
}
