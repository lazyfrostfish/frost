package textenc

import (
	"bytes"
	"testing"
)

func TestDecodeAndEncodeRoundTrip(t *testing.T) {
	cases := []struct {
		enc  string
		text string
	}{
		{UTF8, "hello 世界\n"},
		{UTF8BOM, "bom 文本"},
		{UTF16LE, "utf16 le 中文"},
		{UTF16BE, "utf16 be 中文"},
		{GBK, "简体中文测试\n"},
		{GB18030, "简体中文测试\n"},
		{Big5, "繁體中文測試\n"},
		{ISO88591, "café naïve\n"},
		{Windows1252, "café € naïve\n"},
		{ShiftJIS, "日本語のテスト\n"},
	}
	for _, tc := range cases {
		raw, err := Encode(tc.text, tc.enc)
		if err != nil {
			t.Fatalf("Encode(%s): %v", tc.enc, err)
		}
		got, err := DecodeAs(raw, tc.enc)
		if err != nil {
			t.Fatalf("DecodeAs(%s): %v", tc.enc, err)
		}
		if got != tc.text {
			t.Errorf("%s: decoded %q, want %q", tc.enc, got, tc.text)
		}
	}
}

func TestAutoDetect(t *testing.T) {
	cases := []struct {
		enc  string
		text string
	}{
		{UTF8, "hello 世界\n"},
		{UTF8BOM, "bom 文本"},
		{UTF16LE, "utf16 le 中文"},
		{UTF16BE, "utf16 be 中文"},
		{GBK, "简体中文测试\n"},
		{Windows1252, "café € naïve\n"},
	}
	for _, tc := range cases {
		raw, err := Encode(tc.text, tc.enc)
		if err != nil {
			t.Fatalf("Encode(%s): %v", tc.enc, err)
		}
		got, enc, err := Decode(raw)
		if err != nil {
			t.Fatalf("Decode(%s): %v", tc.enc, err)
		}
		if got != tc.text || enc != tc.enc {
			t.Errorf("%s: decoded %q as %s, want %q as %s", tc.enc, got, enc, tc.text, tc.enc)
		}
	}
}

func TestDecodeUTF8BOMStripsMarker(t *testing.T) {
	text, enc, err := Decode(append([]byte{0xEF, 0xBB, 0xBF}, []byte("package main\n")...))
	if err != nil || enc != UTF8BOM || text != "package main\n" {
		t.Fatalf("got text=%q enc=%q err=%v", text, enc, err)
	}
}

func TestDecodeRejectsBinary(t *testing.T) {
	if _, _, err := Decode([]byte{0x7f, 'E', 'L', 'F', 0, 1, 2, 3}); err != ErrBinary {
		t.Fatalf("expected ErrBinary, got %v", err)
	}
	if _, err := DecodeAs([]byte{0xff, 0xfe, 0xfd}, UTF8); err == nil {
		t.Fatal("expected UTF-8 decode error for invalid bytes")
	}
}

func TestEncodeRejectsUnrepresentable(t *testing.T) {
	if _, err := Encode("中文 €", ISO88591); err == nil {
		t.Fatal("expected ISO-8859-1 encoding error for unrepresentable runes")
	}
	if _, err := Encode("x", "unknown"); err == nil {
		t.Fatal("expected unsupported encoding error")
	}
}

func TestDecodeEmpty(t *testing.T) {
	text, enc, err := Decode(nil)
	if err != nil || text != "" || enc != UTF8 {
		t.Fatalf("got %q %q %v", text, enc, err)
	}
}

func TestEncodeUTF16HasBOM(t *testing.T) {
	for _, tc := range []struct {
		enc string
		bom []byte
	}{
		{UTF16LE, []byte{0xFF, 0xFE}},
		{UTF16BE, []byte{0xFE, 0xFF}},
	} {
		got, err := Encode("ab", tc.enc)
		if err != nil {
			t.Fatalf("%s: %v", tc.enc, err)
		}
		if !bytes.HasPrefix(got, tc.bom) {
			t.Errorf("%s: missing BOM, got % x", tc.enc, got)
		}
	}
}
