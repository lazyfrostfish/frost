package appui

import (
	"reflect"
	"strings"
	"testing"

	"orbit/internal/textenc"

	"github.com/egoist/mygo/ui/editor"
)

func TestParseArgsString(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"", nil},
		{"   \t\n ", nil},
		{"--stdio", []string{"--stdio"}},
		{"--stdio --log-level=4", []string{"--stdio", "--log-level=4"}},
		{`"C:\Program Files\server.exe" --stdio`, []string{`C:\Program Files\server.exe`, "--stdio"}},
		{`'single quoted arg' plain`, []string{"single quoted arg", "plain"}},
		{`back\ slash\ escape`, []string{"back slash escape"}},
		{`--path="C:\a b\c"`, []string{`--path=C:\a b\c`}},
		{`--config C:\Users\me\cfg.json`, []string{"--config", `C:\Users\me\cfg.json`}},
		{`--flag="say \"hi\""`, []string{`--flag=say "hi"`}},
		{`a "" b`, []string{"a", "", "b"}},
		{`a '' b`, []string{"a", "", "b"}},
		{`unterminated "quote`, []string{"unterminated", "quote"}},
		{`'no escape \ here'`, []string{`no escape \ here`}},
	}
	for _, tc := range cases {
		got := parseArgsString(tc.in)
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("parseArgsString(%q) = %#v, want %#v", tc.in, got, tc.want)
		}
	}
}

func TestLSPOverrideHelpers(t *testing.T) {
	if lspOverrideActive(lspServerOverride{}) {
		t.Error("empty override should not be active")
	}
	if lspOverrideActive(lspServerOverride{Command: "  "}) {
		t.Error("blank command should not be active")
	}
	if !lspOverrideActive(lspServerOverride{Args: "--stdio"}) {
		t.Error("args-only override should be active")
	}
	src := map[string]lspServerOverride{"go": {Command: "gopls"}}
	cp := cloneLspOverrides(src)
	cp["go"] = lspServerOverride{Command: "other"}
	if src["go"].Command != "gopls" {
		t.Error("cloneLspOverrides did not copy the map")
	}
	empty := cloneLspOverrides(nil)
	if empty == nil || len(empty) != 0 {
		t.Errorf("cloneLspOverrides(nil) = %#v, want empty non-nil map", empty)
	}
}

func TestEncodingHelpers(t *testing.T) {
	// tabEncoding: empty encoding falls back to the project encoding.
	oldProj := setProjectEncoding.Peek()
	oldBom := setUtf8Bom.Peek()
	t.Cleanup(func() {
		setProjectEncoding.Set(oldProj)
		setUtf8Bom.Set(oldBom)
	})
	setProjectEncoding.Set("GBK")
	setUtf8Bom.Set(false)
	if got := tabEncoding(nil); got != "GBK" {
		t.Errorf("tabEncoding(nil) = %q, want GBK", got)
	}
	if got := tabEncoding(&tab{}); got != "GBK" {
		t.Errorf("tabEncoding(empty tab) = %q, want GBK", got)
	}
	if got := tabEncoding(&tab{encoding: "Shift_JIS"}); got != "Shift_JIS" {
		t.Errorf("tabEncoding(explicit) = %q, want Shift_JIS", got)
	}
	// UTF-8 tab becomes UTF-8 with BOM when the option is on.
	setProjectEncoding.Set("UTF-8")
	setUtf8Bom.Set(true)
	if got := tabEncoding(&tab{}); got != textenc.UTF8BOM {
		t.Errorf("tabEncoding(UTF-8, bom on) = %q, want %q", got, textenc.UTF8BOM)
	}
	if got := tabEncoding(&tab{encoding: "GBK"}); got != "GBK" {
		t.Errorf("BOM option must not alter non-UTF-8 tab: %q", got)
	}
	setUtf8Bom.Set(false)
	if got := tabEncoding(&tab{}); got != textenc.UTF8 {
		t.Errorf("tabEncoding(UTF-8, bom off) = %q, want UTF-8", got)
	}

	// defaultSaveEncoding follows the project encoding signal.
	setProjectEncoding.Set("Big5")
	if got := defaultSaveEncoding(); got != "Big5" {
		t.Errorf("defaultSaveEncoding = %q, want Big5", got)
	}
	setProjectEncoding.Set("")
	if got := defaultSaveEncoding(); got != textenc.UTF8 {
		t.Errorf("defaultSaveEncoding(empty) = %q, want UTF-8", got)
	}
	setProjectEncoding.Set(oldProj)

	// textencSupported validates against the textenc package.
	for _, enc := range statusEncodings {
		if !textencSupported(enc) {
			t.Errorf("status encoding %q should be supported", enc)
		}
	}
	for _, enc := range []string{"", "UTF-7", "nope", "utf-8"} {
		if textencSupported(enc) {
			t.Errorf("encoding %q should not be supported", enc)
		}
	}
	if len(encodingOptions) != len(statusEncodings) {
		t.Errorf("encodingOptions (%d) and statusEncodings (%d) diverged", len(encodingOptions), len(statusEncodings))
	}
	for _, enc := range encodingOptions {
		if encodingNames[enc] == "" {
			t.Errorf("encodingNames missing label for %q", enc)
		}
	}
}

func TestActiveEOL(t *testing.T) {
	// The editor buffer normalises mixed line endings to LF, so only plain
	// LF text is observable through a buffer.
	if got := activeEOL(&tab{buf: editor.NewBuffer("a\nb\n")}); got != "LF" {
		t.Errorf("activeEOL(LF) = %q, want LF", got)
	}
	if got := activeEOL(&tab{buf: editor.NewBuffer("")}); got != "LF" {
		t.Errorf("activeEOL(empty) = %q, want LF", got)
	}
	// A nil buffer is not expected in practice; guard against panics in
	// callers by checking the nil case explicitly is left to the caller.
}

func TestMatchesSoftWrapPatterns(t *testing.T) {
	patterns := "*.md;*.txt,*.rst; *.adoc"
	cases := map[string]bool{
		"README.md":     true,
		"notes.TXT":     true,
		"doc.rst":       true,
		"guide.adoc":    true,
		"main.go":       false,
		"README.md.bak": false,
		"":              false,
	}
	for name, want := range cases {
		if got := matchesSoftWrapPatterns(name, patterns); got != want {
			t.Errorf("matchesSoftWrapPatterns(%q) = %v, want %v", name, got, want)
		}
	}
	if matchesSoftWrapPatterns("README.md", "") {
		t.Error("empty pattern list should match nothing")
	}
	if matchesSoftWrapPatterns("README.md", ";; ,") {
		t.Error("blank patterns should match nothing")
	}
	if !matchesSoftWrapPatterns("  README.MD  ", "*.md") {
		t.Error("name/pattern should be trimmed and case-insensitive")
	}
	// An invalid glob is skipped but later valid patterns still match.
	if !matchesSoftWrapPatterns("a.txt", "[;*.txt") {
		t.Error("invalid pattern should not prevent later matches")
	}
}

func TestFormatSize(t *testing.T) {
	cases := map[float64]string{13: "13", 12.5: "12.5", 10: "10", 0: "0"}
	for in, want := range cases {
		if got := formatSize(in); got != want {
			t.Errorf("formatSize(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestValidAccentPresetList(t *testing.T) {
	if !validAccentPreset("") {
		t.Error("empty accent (theme default) must be valid")
	}
	for _, p := range accentPresetList {
		if !strings.HasPrefix(p.hex, "#") && p.hex != "" {
			t.Errorf("preset hex %q should start with # or be empty", p.hex)
		}
	}
}

func TestTabEncodingDoesNotMutateSignals(t *testing.T) {
	oldProj := setProjectEncoding.Peek()
	oldBom := setUtf8Bom.Peek()
	t.Cleanup(func() {
		setProjectEncoding.Set(oldProj)
		setUtf8Bom.Set(oldBom)
	})
	setProjectEncoding.Set("UTF-16 LE")
	setUtf8Bom.Set(true)
	if got := tabEncoding(&tab{}); got != "UTF-16 LE" {
		t.Errorf("tabEncoding = %q, want UTF-16 LE (BOM flag applies to UTF-8 only)", got)
	}
	if setProjectEncoding.Peek() != "UTF-16 LE" || !setUtf8Bom.Peek() {
		t.Error("tabEncoding mutated the settings signals")
	}
}
