package core

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// BenchmarkSearchProject1000 measures a plain (non-regex) project search over
// a 1000-file synthetic project, exercising the byte-index fast path.
func BenchmarkSearchProject1000(b *testing.B) {
	dir := b.TempDir()
	line := "var filler = \"abcdefghijklmnopqrstuvwxyz\"\n"
	body := []byte(strings.Repeat(line, 80) + "// needle\n")
	for i := 0; i < 1000; i++ {
		d := filepath.Join(dir, "pkg", fmt.Sprintf("dir%02d", i/25))
		if err := os.MkdirAll(d, 0o755); err != nil {
			b.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, fmt.Sprintf("file%03d.go", i)), body, 0o644); err != nil {
			b.Fatal(err)
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hits := SearchWith(dir, "needle", SearchOptions{}, 500)
		if len(hits) != 500 {
			b.Fatalf("hits=%d", len(hits))
		}
	}
}
