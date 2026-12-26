package orbit

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"orbit/internal/core"
)

// BenchmarkSearchProject1000 measures a plain (non-regex) project search over
// a 1000-file synthetic project, exercising the byte-index fast path.
func BenchmarkSearchProject1000(b *testing.B) {
	dir := b.TempDir()
	line := "var filler = \"abcdefghijklmnopqrstuvwxyz\"\n"
	for i := 0; i < 1000; i++ {
		d := filepath.Join(dir, "pkg", fmt.Sprintf("dir%02d", i/25))
		_ = os.MkdirAll(d, 0o755)
		body := strings.Repeat(line, 80) + "// needle\n"
		_ = os.WriteFile(filepath.Join(d, fmt.Sprintf("file%03d.go", i)), []byte(body), 0o644)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hits := searchProject(dir, "needle", core.SearchOptions{}, 500)
		if len(hits) != 500 {
			b.Fatalf("hits=%d", len(hits))
		}
	}
}
