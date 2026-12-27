package core

import (
	"bytes"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

func searchTestProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "a.txt"), "Alpha alpha ALPHA\nwhole alpha!\nalpha beta alpha\n")
	mustWrite(t, filepath.Join(dir, "b.txt"), "alpha\r\nalphabet\r\n")
	mustWrite(t, filepath.Join(dir, ".hidden.txt"), "alpha\n")
	mustWrite(t, filepath.Join(dir, "node_modules", "skip.txt"), "alpha\n")
	mustWrite(t, filepath.Join(dir, "dist", "skip.txt"), "alpha\n")
	mustWrite(t, filepath.Join(dir, ".idea", "skip.txt"), "alpha\n")
	mustWrite(t, filepath.Join(dir, ".git", "skip.txt"), "alpha\n")
	if err := os.WriteFile(filepath.Join(dir, "bin.dat"), []byte("alpha\x00binary"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(dir, "large.txt"), strings.Repeat("x", searchMaxFileSize+1)+"alpha\n")
	for i := 0; i < 12; i++ {
		name := filepath.Join(dir, "pkg", "dir"+string(rune('a'+i%4)), "file"+string(rune('a'+i))+".go")
		mustWrite(t, name, "package p\n// alpha\nfunc alpha() {}\n")
	}
	return dir
}

func TestParallelSearchMatchesSequential(t *testing.T) {
	dir := searchTestProject(t)
	queries := []struct {
		query string
		opts  SearchOptions
	}{
		{"alpha", SearchOptions{}},
		{"alpha", SearchOptions{CaseSensitive: true}},
		{"alpha", SearchOptions{WholeWord: true}},
		{"alpha", SearchOptions{WholeWord: true, CaseSensitive: true}},
		{"alpha|beta", SearchOptions{Regex: true}},
		{"alp.ha", SearchOptions{Regex: true}},
		{"alpha|beta", SearchOptions{Regex: true, WholeWord: true}},
		{"ALPHA", SearchOptions{}},
		{"alpha", SearchOptions{Regex: true}},
		{"(", SearchOptions{Regex: true}},
		{"", SearchOptions{}},
	}
	for _, tc := range queries {
		for _, max := range []int{0, 1, 3, 5, 500} {
			want := referenceSearch(dir, tc.query, tc.opts, max)
			got := SearchWith(dir, tc.query, tc.opts, max)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("searchProject(%q, %+v, max=%d) = %#v, want %#v", tc.query, tc.opts, max, got, want)
			}
			if tc.query == "" {
				continue
			}
			re := compileSearchRegex(tc.query, tc.opts)
			if re == nil {
				if got != nil {
					t.Fatalf("searchProject(%q, %+v) = %#v for invalid regex, want nil", tc.query, tc.opts, got)
				}
				continue
			}
			parallel := searchParallel(context.Background(), dir, &searchMatcher{re: re}, max, 4)
			if !reflect.DeepEqual(parallel, want) {
				t.Fatalf("searchProjectParallel(%q, %+v, max=%d) = %#v, want %#v", tc.query, tc.opts, max, parallel, want)
			}
		}
	}
}

// Keep a straightforward line-by-line regexp implementation as an oracle.
func referenceSearch(root, query string, opts SearchOptions, max int) []Hit {
	if query == "" {
		return nil
	}
	re := compileSearchRegex(query, opts)
	if re == nil {
		return nil
	}
	var hits []Hit
	walkSearchFiles(context.Background(), root, func(path string) error {
		data, err := os.ReadFile(path)
		if err != nil || len(data) > searchMaxFileSize || bytes.IndexByte(data[:min(len(data), 8192)], 0) >= 0 {
			return nil
		}

		rel := Rel(root, path)
		lines := strings.Split(string(data), "\n")
		for i, line := range lines {
			line = strings.TrimSuffix(line, "\r")
			for _, loc := range re.FindAllStringIndex(line, -1) {
				hits = append(hits, Hit{
					Path:       path,
					Rel:        rel,
					Line:       i + 1,
					Col:        utf8.RuneCountInString(line[:loc[0]]) + 1,
					Text:       line,
					MatchStart: loc[0],
					MatchEnd:   loc[1],
				})
				if max > 0 && len(hits) >= max {
					return fs.SkipAll
				}
			}
		}
		return nil
	})

	sortSearchHits(hits)
	return hits
}

func TestSearchWholeWordAndColumns(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, ".direnv", "cache"), "alpha")
	mustWrite(t, filepath.Join(root, "sample.txt"), "alphabet _alpha alpha2\r\n你 Alpha! alpha\r\n")
	for _, opts := range []SearchOptions{{WholeWord: true}, {WholeWord: true, Regex: true}} {
		hits := SearchWith(root, "alpha", opts, 0)
		if len(hits) != 2 || hits[0].Line != 2 || hits[0].Col != 3 || hits[0].MatchStart != 4 || hits[1].Col != 10 || hits[1].MatchEnd != 16 || hits[0].Text != "你 Alpha! alpha" {
			t.Fatalf("whole word matches: %+v", hits)
		}
	}
}

func TestSearchCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if hits := SearchContext(ctx, searchTestProject(t), "alpha", SearchOptions{}, 500); hits != nil {
		t.Fatalf("canceled search returned %d hits", len(hits))
	}
}

func TestSearchLineEdges(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "sample.txt"), "\n中中 aaa aa\r\n\r\nA\nA\n")
	for _, tc := range []struct {
		query string
		opts  SearchOptions
	}{
		{"aa", SearchOptions{}}, {"中", SearchOptions{}}, {"中", SearchOptions{CaseSensitive: true}},
		{"A\nA", SearchOptions{}}, {"\r", SearchOptions{}}, {"^$", SearchOptions{Regex: true}}, {"a*", SearchOptions{Regex: true}},
	} {
		for _, limit := range []int{0, 1, 4} {
			got := SearchWith(root, tc.query, tc.opts, limit)
			want := referenceSearch(root, tc.query, tc.opts, limit)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("query %q limit %d: got %+v want %+v", tc.query, limit, got, want)
			}
		}
	}
}
