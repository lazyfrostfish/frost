package orbit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func benchProject(b *testing.B) string {
	b.Helper()
	dir := b.TempDir()
	body := strings.Repeat("func run() {\n\tprintln(\"orbit benchmark\")\n}\n", 400)
	for i := 0; i < 40; i++ {
		sub := filepath.Join(dir, "pkg", "dir"+string(rune('a'+i%26)))
		if err := os.MkdirAll(sub, 0o755); err != nil {
			b.Fatal(err)
		}
		for j := 0; j < 5; j++ {
			name := filepath.Join(sub, "file"+string(rune('a'+j))+".go")
			if err := os.WriteFile(name, []byte(body), 0o644); err != nil {
				b.Fatal(err)
			}
		}
	}
	return dir
}

func BenchmarkTreeWalk(b *testing.B) {
	dir := benchProject(b)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		entries := walkTreeForBench(dir)
		if len(entries) == 0 {
			b.Fatal("empty tree")
		}
	}
}

func walkTreeForBench(dir string) []string {
	var out []string
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && strings.HasPrefix(d.Name(), ".") && path != dir {
			return filepath.SkipDir
		}
		if !d.IsDir() {
			out = append(out, path)
		}
		return nil
	})
	return out
}

func BenchmarkReadFile(b *testing.B) {
	dir := benchProject(b)
	path := filepath.Join(dir, "pkg", "dira", "filea.go")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		data, err := os.ReadFile(path)
		if err != nil || len(data) == 0 {
			b.Fatal(err)
		}
	}
}

func BenchmarkSearch(b *testing.B) {
	dir := benchProject(b)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		n := 0
		_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return nil
			}
			n += strings.Count(string(data), "orbit benchmark")
			return nil
		})
		if n == 0 {
			b.Fatal("no match")
		}
	}
}

func BenchmarkGitHeadFile(b *testing.B) {
	svc := New()
	svc.recPath = filepath.Join(b.TempDir(), "recent-projects.json")
	_, _ = svc.OpenProject(b.TempDir())
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = svc.GitHeadFile("main.go")
	}
}

func newBenchService(b *testing.B, dir string) *Service {
	b.Helper()
	svc := New()
	svc.recPath = filepath.Join(b.TempDir(), "recent-projects.json")
	if _, err := svc.OpenProject(dir); err != nil {
		b.Fatal(err)
	}
	return svc
}

func benchSearchProject(b *testing.B, files int) string {
	b.Helper()
	dir := b.TempDir()
	data := []byte(strings.Repeat("var filler = \"abcdefghijklmnopqrstuvwxyz\"\n", 200) + "// needle\n")
	for i := 0; i < files; i++ {
		sub := filepath.Join(dir, "pkg", "dir"+string(rune('a'+i%26)))
		if err := os.MkdirAll(sub, 0o755); err != nil {
			b.Fatal(err)
		}
		name := filepath.Join(sub, "file"+string(rune('a'+i/26))+".go")
		if err := os.WriteFile(name, data, 0o644); err != nil {
			b.Fatal(err)
		}
	}
	return dir
}

func BenchmarkServiceBootstrapCached(b *testing.B) {
	dir := benchProject(b)
	svc := newBenchService(b, dir)
	_ = svc.Bootstrap() // prime caches
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		st := svc.Bootstrap()
		if len(st.Tree) == 0 {
			b.Fatal("empty tree")
		}
	}
}

func BenchmarkServiceRefresh(b *testing.B) {
	dir := benchProject(b)
	svc := newBenchService(b, dir)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		st := svc.Refresh()
		if len(st.Tree) == 0 {
			b.Fatal("empty tree")
		}
	}
}

func BenchmarkServiceSearch(b *testing.B) {
	dir := benchSearchProject(b, 100)
	svc := newBenchService(b, dir)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hits := svc.SearchWith("needle", SearchOptions{})
		if len(hits) != 100 {
			b.Fatalf("got %d hits, want 100", len(hits))
		}
	}
}

func BenchmarkServiceReadFile(b *testing.B) {
	dir := benchProject(b)
	svc := newBenchService(b, dir)
	path := filepath.Join(dir, "pkg", "dira", "filea.go")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := svc.ReadFile(path); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkServiceSaveFile(b *testing.B) {
	dir := benchProject(b)
	svc := newBenchService(b, dir)
	path := filepath.Join(dir, "pkg", "dira", "filea.go")
	body := strings.Repeat("func run() {\n\tprintln(\"orbit benchmark\")\n}\n", 400)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := svc.SaveFile(path, body); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkServiceGitStatusDetailedCached(b *testing.B) {
	svc := newBenchService(b, b.TempDir())
	_ = svc.GitStatusDetailed() // prime cache
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = svc.GitStatusDetailed()
	}
}
