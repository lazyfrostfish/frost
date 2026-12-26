package appui

import (
	"testing"

	"github.com/egoist/mygo/ui/command"
)

func paletteTestItems() []command.Item {
	return []command.Item{
		{ID: "file.save", Title: "保存", Keywords: "save"},
		{ID: "edit.format", Title: "格式化文档", Keywords: "format"},
		{ID: "git.commit", Title: "提交", Keywords: "git commit"},
		{ID: "run.run", Title: "运行", Keywords: "run"},
	}
}

func TestPaletteRowsGroupsAndRecent(t *testing.T) {
	h := &paletteHost{}
	rows := h.paletteRows(paletteTestItems(), "", "commands", false, []string{"edit.format"})
	if len(rows) == 0 || !rows[0].header || rows[0].group != "最近" {
		t.Fatalf("first row should head the recent section: %+v", rows)
	}
	if rows[1].header || !rows[1].recent || rows[1].actionID != "edit.format" {
		t.Fatalf("second row should be the recent command: %+v", rows[1])
	}
	// The recent command is not repeated in its own group.
	for _, row := range rows[2:] {
		if row.header {
			continue
		}
		if row.actionID == "edit.format" {
			t.Fatalf("recent command repeated in group: %+v", row)
		}
	}
	var headers []string
	for _, row := range rows {
		if row.header {
			headers = append(headers, row.group)
		}
	}
	want := []string{"最近", "文件", "运行", "Git"}
	if len(headers) != len(want) {
		t.Fatalf("headers = %v, want %v", headers, want)
	}
	for i := range want {
		if headers[i] != want[i] {
			t.Fatalf("headers = %v, want %v", headers, want)
		}
	}
	if rows[3].actionID != "file.save" || rows[3].icon != "save" {
		t.Fatalf("command row = %+v, want file.save with its specific icon", rows[3])
	}
}

func TestPaletteRowsSearchFiltersAndRanks(t *testing.T) {
	h := &paletteHost{}
	rows := h.paletteRows(paletteTestItems(), "fmt", "commands", false, []string{"edit.format"})
	var headers []string
	var items []string
	for _, row := range rows {
		if row.header {
			headers = append(headers, row.group)
			continue
		}
		items = append(items, row.actionID)
	}
	if len(headers) != 1 || headers[0] != "编辑" {
		t.Fatalf("headers = %v, want only 编辑", headers)
	}
	if len(items) != 1 || items[0] != "edit.format" {
		t.Fatalf("items = %v, want edit.format", items)
	}
	// A search shows no recent section.
	for _, row := range rows {
		if row.recent {
			t.Fatalf("recent row shown while searching: %+v", row)
		}
	}
}

func TestPaletteRowsSymbolsStayFlat(t *testing.T) {
	h := &paletteHost{}
	items := []command.Item{{ID: "sym:1", Title: "Alpha"}, {ID: "sym:2", Title: "Beta"}}
	rows := h.paletteRows(items, "alp", "symbols", false, nil)
	if len(rows) != 1 || rows[0].actionID != "sym:1" || rows[0].header {
		t.Fatalf("rows = %+v", rows)
	}
	if rows[0].icon != "hash" {
		t.Fatalf("symbol icon = %q", rows[0].icon)
	}
}

func TestPaletteFuzzyMatchesCommandOrder(t *testing.T) {
	items := []command.Item{
		{ID: "all", Title: "Open All Files"},
		{ID: "file", Title: "Open File"},
		{ID: "folder", Title: "Open Folder"},
		{ID: "settings", Title: "Preferences", Keywords: "settings configuration"},
	}
	for _, tc := range []struct {
		q    string
		want []string
	}{
		{"", []string{"all", "file", "folder", "settings"}},
		{"Open File", []string{"file", "all"}},
		{"configuration", []string{"settings"}},
	} {
		var got []string
		terms := palTerms(tc.q)
		type scored struct {
			id    string
			score int
		}
		var matches []scored
		for _, it := range items {
			if score, ok := palItemScore(it, terms); ok {
				matches = append(matches, scored{it.ID, score})
			}
		}
		for i := 0; i < len(matches); i++ {
			for j := i + 1; j < len(matches); j++ {
				if matches[j].score > matches[i].score {
					matches[i], matches[j] = matches[j], matches[i]
				}
			}
		}
		for _, m := range matches {
			got = append(got, m.id)
		}
		if len(got) != len(tc.want) {
			t.Fatalf("%q: %v, want %v", tc.q, got, tc.want)
		}
		for i := range tc.want {
			if got[i] != tc.want[i] {
				t.Fatalf("%q: %v, want %v", tc.q, got, tc.want)
			}
		}
	}
}
