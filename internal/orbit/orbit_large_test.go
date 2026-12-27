package orbit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadFileLargeMode(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "big.log")
	chunk := strings.Repeat("0123456789abcdef\n", 1<<16)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	for written := 0; written < LargeFileThreshold+1<<20; written += len(chunk) {
		if _, err := f.WriteString(chunk); err != nil {
			t.Fatal(err)
		}
	}
	f.Close()
	svc := New()
	svc.SetUserDataDir(t.TempDir())
	if _, err := svc.OpenProject(dir); err != nil {
		t.Fatal(err)
	}
	info, err := svc.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !info.Large {
		t.Fatal("expected Large=true for file over threshold")
	}
	if len(info.Text) <= LargeFileThreshold {
		t.Fatalf("text too short: %d", len(info.Text))
	}
	if info.Lines != 0 {
		t.Fatalf("large file should skip line counting, got %d", info.Lines)
	}
}

func TestReadFileTooLarge(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "huge.bin")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(MaxFileBytes + 1); err != nil {
		f.Close()
		t.Fatal(err)
	}
	f.Close()
	svc := New()
	svc.SetUserDataDir(t.TempDir())
	if _, err := svc.ReadFile(path); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("expected too large error, got %v", err)
	}
}

func TestEditorPreviewKeepsFullReadAvailable(t *testing.T) {
	svc := newTestService(t)
	path := filepath.Join(t.TempDir(), "large.log")
	writeTestFile(t, path, strings.Repeat("x", PreviewBytes)+"tail")
	preview, err := svc.ReadEditorFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !preview.Large || preview.Size != PreviewBytes+4 || len(preview.Text) != PreviewBytes {
		t.Fatalf("large=%v size=%d preview=%d", preview.Large, preview.Size, len(preview.Text))
	}
	full, err := svc.ReadFile(path)
	if err != nil || full.Text != preview.Text+"tail" {
		t.Fatalf("full length=%d err=%v", len(full.Text), err)
	}
}

func TestReadEditorFileSmall(t *testing.T) {
	svc := newTestService(t)
	path := filepath.Join(t.TempDir(), "sample.go")
	writeTestFile(t, path, "package sample\n")
	info, err := svc.ReadEditorFile(path)
	if err != nil || info.Large || info.Text != "package sample\n" || info.Lines != 1 {
		t.Fatalf("info=%+v err=%v", info, err)
	}
}
