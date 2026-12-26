package appui

import "testing"

func TestTermCopyTextTrimsTrailingBlankRows(t *testing.T) {
	raw := "PS D:\\Orbit> go test ./...\r\nok  \torbit/internal/term\t0.02s\n\n   \n"
	got := termCopyText(raw)
	want := "PS D:\\Orbit> go test ./...\nok  \torbit/internal/term\t0.02s"
	if got != want {
		t.Fatalf("termCopyText = %q, want %q", got, want)
	}
}

func TestTermCopyTextKeepsInteriorBlankLine(t *testing.T) {
	raw := "first\n\nsecond  \n\n"
	got := termCopyText(raw)
	want := "first\n\nsecond"
	if got != want {
		t.Fatalf("termCopyText = %q, want %q", got, want)
	}
}
