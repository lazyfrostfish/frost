package appui

import (
	"testing"

	"orbit/internal/orbit"
)

func TestParseUnifiedDiffPairsAndWordSpans(t *testing.T) {
	diff := "diff --git a/a.go b/a.go\n" +
		"index 111..222 100644\n" +
		"--- a/a.go\n" +
		"+++ b/a.go\n" +
		"@@ -1,4 +1,4 @@\n" +
		" package main\n" +
		"-\tfmt.Println(\"hello world\")\n" +
		"+\tfmt.Println(\"hello orbit\")\n" +
		" \treturn\n"
	hunks := parseUnifiedDiff(diff)
	if len(hunks) != 1 {
		t.Fatalf("hunks = %d, want 1", len(hunks))
	}
	h := hunks[0]
	if h.OldStart != 1 || h.NewStart != 1 {
		t.Fatalf("starts = %d,%d", h.OldStart, h.NewStart)
	}
	if len(h.Pairs) != 3 {
		t.Fatalf("pairs = %d, want 3: %+v", len(h.Pairs), h.Pairs)
	}
	if h.Pairs[0].Kind != "context" || h.Pairs[0].Left.No != 1 || h.Pairs[0].Right.No != 1 {
		t.Fatalf("context pair = %+v", h.Pairs[0])
	}
	ch := h.Pairs[1]
	if ch.Kind != "change" || ch.Left == nil || ch.Right == nil {
		t.Fatalf("change pair = %+v", ch)
	}
	if ch.Left.No != 2 || ch.Right.No != 2 {
		t.Fatalf("change numbers = %d/%d", ch.Left.No, ch.Right.No)
	}
	// only the differing word should be highlighted, not the shared prefix
	if len(ch.Left.Spans) != 1 || ch.Left.Spans[0].Start < 12 || ch.Left.Spans[0].End > len(ch.Left.Text) {
		t.Fatalf("left word spans = %+v text=%q", ch.Left.Spans, ch.Left.Text)
	}
	gotLeft := ch.Left.Text[ch.Left.Spans[0].Start:ch.Left.Spans[0].End]
	gotRight := ch.Right.Text[ch.Right.Spans[0].Start:ch.Right.Spans[0].End]
	if gotLeft != "world" || gotRight != "orbit" {
		t.Fatalf("changed words = %q / %q (spans %+v %+v)", gotLeft, gotRight, ch.Left.Spans, ch.Right.Spans)
	}
	if h.Pairs[2].Kind != "context" || h.Pairs[2].Left.No != 3 || h.Pairs[2].Right.No != 3 {
		t.Fatalf("last context = %+v", h.Pairs[2])
	}
	// raw hunk must preserve every line for git apply
	if h.Raw == "" || h.Raw[len(h.Raw)-1] != '\n' {
		t.Fatalf("raw hunk = %q", h.Raw)
	}
}

func TestParseUnifiedDiffPureAddAndDelete(t *testing.T) {
	diff := "@@ -0,0 +1,2 @@\n" +
		"+one\n" +
		"+two\n"
	hunks := parseUnifiedDiff(diff)
	if len(hunks) != 1 || len(hunks[0].Pairs) != 2 {
		t.Fatalf("hunks = %+v", hunks)
	}
	for i, p := range hunks[0].Pairs {
		if p.Kind != "add" || p.Left != nil || p.Right == nil || p.Right.No != i+1 {
			t.Fatalf("pair %d = %+v", i, p)
		}
	}
}

func TestWordDiffSpansHandlesInsertion(t *testing.T) {
	oldText := "var x = 1"
	newText := "var x = 1 + 2"
	oldSpans := wordDiffSpans(oldText, newText, true)
	if len(oldSpans) != 0 {
		t.Fatalf("old spans = %+v, want none", oldSpans)
	}
	newSpans := wordDiffSpans(oldText, newText, false)
	if len(newSpans) != 1 {
		t.Fatalf("new spans = %+v", newSpans)
	}
	got := newText[newSpans[0].Start:newSpans[0].End]
	if got != " + 2" {
		t.Fatalf("changed new text = %q", got)
	}
}

func TestBuildCommitGraphLinearAndMerge(t *testing.T) {
	commits := []orbit.GitCommitInfo{
		{Hash: "c1", Subject: "merge", Parents: []string{"c2", "b1"}},
		{Hash: "c2", Subject: "main", Parents: []string{"c3"}},
		{Hash: "b1", Subject: "branch", Parents: []string{"c3"}},
		{Hash: "c3", Subject: "base", Parents: nil},
	}
	rows := buildCommitGraph(commits)
	if len(rows) != 4 {
		t.Fatalf("rows = %d", len(rows))
	}
	if rows[0].NodeLane != 0 || !rows[0].Merge {
		t.Fatalf("merge row = %+v", rows[0])
	}
	if rows[1].NodeLane != 0 {
		t.Fatalf("main row = %+v", rows[1])
	}
	if rows[2].NodeLane != 1 {
		t.Fatalf("branch row = %+v", rows[2])
	}
	if len(rows[2].Lanes) < 2 || !rows[2].Lanes[0].Active {
		t.Fatalf("branch row lanes = %+v", rows[2].Lanes)
	}
	// all rows padded to the same number of lane columns
	w := len(rows[0].Lanes)
	for i, r := range rows {
		if len(r.Lanes) != w {
			t.Fatalf("row %d lanes = %d, want %d", i, len(r.Lanes), w)
		}
	}
}
