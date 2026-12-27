package appui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"orbit/internal/orbit"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestReadOnlyPreviewCannotOverwriteFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sample.log")
	if err := os.WriteFile(path, []byte("original"), 0644); err != nil {
		t.Fatal(err)
	}
	preview := &tab{path: path, large: true, truncated: true, buf: editor.NewBuffer("prefix")}
	preview.buf.Edit(editor.Edit{Text: "changed"})
	a := &App{svc: orbit.New(), tabs: sliceSignal([]*tab{preview}), active: ui.NewSignal(0)}
	a.saveActive()
	a.saveAll()
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "original" {
		t.Fatalf("file contents=%q err=%v", data, err)
	}
}

func TestEditorTextTruncation(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"line one\npart", "line one\n"}, {"long line\xe4\xb8", "long line"}, {"complete字", "complete字"},
	} {
		got, truncated := editorText(orbit.FileInfo{Text: tc.input, Size: 100 << 20, Large: true})
		if !truncated || !utf8.ValidString(got) || !strings.HasPrefix(got, tc.want+"\n\n") || !strings.Contains(got, "100 MB") {
			t.Fatalf("unexpected preview: %q", got)
		}
	}
	if got, truncated := editorText(orbit.FileInfo{Text: "完整", Size: 6, Large: true}); truncated || got != "完整" {
		t.Fatalf("unexpected truncation: %q", got)
	}
}
