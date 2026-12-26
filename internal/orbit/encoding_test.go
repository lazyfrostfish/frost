package orbit

import (
	"os"
	"path/filepath"
	"testing"

	"orbit/internal/textenc"
)

func TestEncodedFileRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "gbk.txt")
	text := "简体中文测试\n第二行\n"
	raw, err := textenc.Encode(text, textenc.GBK)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	svc := New()
	info, err := svc.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Text != text || info.Encoding != textenc.GBK {
		t.Fatalf("got text=%q encoding=%q", info.Text, info.Encoding)
	}
	if err := svc.SaveFileEncoded(path, text+"新增\n", textenc.UTF16LE); err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved) < 2 || saved[0] != 0xFF || saved[1] != 0xFE {
		t.Fatalf("expected UTF-16 LE BOM, got % x", saved[:min(len(saved), 8)])
	}
	info, err = svc.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Text != text+"新增\n" || info.Encoding != textenc.UTF16LE {
		t.Fatalf("reopened text=%q encoding=%q", info.Text, info.Encoding)
	}
}
