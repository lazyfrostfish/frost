package appui

import (
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

// completionSourceForTest reads completion.go beside this test file.
func completionSourceForTest() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return ""
	}
	b, err := os.ReadFile(strings.TrimSuffix(file, "_test.go") + ".go")
	if err != nil {
		return ""
	}
	return string(b)
}

func TestLSPRunningBadgeText(t *testing.T) {
	if got, want := lspRunningBadgeText(0), "0 运行中"; got != want {
		t.Fatalf("badge(0) = %q, want %q", got, want)
	}
	if got, want := lspRunningBadgeText(3), "3 运行中"; got != want {
		t.Fatalf("badge(3) = %q, want %q", got, want)
	}
}

func TestCompletionNoLegacyStrings(t *testing.T) {
	// The completion popup must not carry the old placeholder title or an
	// empty-docs placeholder: the docs pane is simply omitted without docs.
	src := completionSourceForTest()
	for _, bad := range []string{"代码补全", "暂无文档"} {
		if strings.Contains(src, bad) {
			t.Fatalf("completion.go still contains %q", bad)
		}
	}
}

func TestCompletionMatchRunesHighlightsSubsequence(t *testing.T) {
	// P (0), r (1) and f (5) form the subsequence "prf".
	got := completionMatchRunes("Printf", "prf")
	want := []bool{true, true, false, false, false, true}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("match[%d] = %v, want %v (all=%v)", i, got[i], want[i], got)
		}
	}
	if m := completionMatchRunes("abc", ""); len(m) != 3 || m[0] || m[1] || m[2] {
		t.Fatalf("empty prefix should mark nothing, got %v", m)
	}
	if m := completionMatchRunes("abc", "x"); m[0] || m[1] || m[2] {
		t.Fatalf("unmatched prefix should mark nothing, got %v", m)
	}
}

func TestCompletionKindLabelCoversKinds(t *testing.T) {
	cases := map[editor.CompletionKind]string{
		editor.CompletionKeyword:  "关键字",
		editor.CompletionFunction: "函数",
		editor.CompletionSnippet:  "代码片段",
	}
	for k, want := range cases {
		if got := completionKindLabel(k); got != want {
			t.Fatalf("kind %v label = %q, want %q", k, got, want)
		}
	}
}
