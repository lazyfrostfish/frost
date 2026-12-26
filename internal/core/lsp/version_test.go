package lsp

import (
	"strings"
	"testing"
)

func TestCleanServerVersion(t *testing.T) {
	// gopls reports its Go build info as JSON in serverInfo.version.
	huge := `{"GoVersion":"go1.27.4","Path":"golang.org/x/tools/gopls","Main":{"Path":"golang.org/x/tools/gopls","Version":"v0.24.0","Sum":"h1:abc"},"Deps":[{"Path":"github.com/foo/bar","Version":"v1.2.3"}]}`
	if got := cleanServerVersion(huge); got != "v0.24.0" {
		t.Fatalf("buildinfo version = %q, want v0.24.0", got)
	}
	if got := cleanServerVersion("v1.1.400"); got != "v1.1.400" {
		t.Fatalf("plain version = %q", got)
	}
	long := strings.Repeat("x", 100)
	if got := cleanServerVersion(long); len([]rune(got)) != 28 {
		t.Fatalf("long version not truncated: %d", len([]rune(got)))
	}
	if got := cleanServerVersion("v1\nv2"); got != "v1" {
		t.Fatalf("multiline version = %q", got)
	}
	if got := cleanServerVersion("{\"GoVersion\":\"go1.27\"}"); got != "" {
		t.Fatalf("json without version = %q", got)
	}
}
