package core

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// Hit is one full-text search match.
//
// Path is the absolute file path, Rel is the path relative to the search
// root (slash separated). Line and Col are 1-based; MatchStart and
// MatchEnd are byte offsets of the match inside Text (the line, without
// its trailing newline), End exclusive.
type Hit struct {
	Path       string
	Rel        string
	Line       int
	Col        int
	Text       string
	MatchStart int
	MatchEnd   int
}

const maxSearchFileSize = 2 << 20 // 2 MiB

// searchSkipDirs are directory names Search never descends into.
var searchSkipDirs = map[string]bool{
	".git":         true,
	"node_modules": true,
	".idea":        true,
	"dist":         true,
}

// Search walks root and returns matches of query in text files.
//
// It skips directories named .git, node_modules, .idea and dist, files
// larger than 2 MiB and binary files (a NUL byte in the first 8 KiB).
// With caseSensitive false the match is case-insensitive. max limits the
// number of hits; max <= 0 means unlimited. Results are sorted by path,
// line and column.
func Search(root, query string, caseSensitive bool, max int) []Hit {
	return SearchWith(root, query, SearchOptions{CaseSensitive: caseSensitive}, max)
}

// SearchOptions tunes SearchWith.
type SearchOptions struct {
	CaseSensitive bool
	WholeWord     bool
	Regex         bool
}

// SearchWith is Search with regular-expression and whole-word options.
func SearchWith(root, query string, opts SearchOptions, max int) []Hit {
	if query == "" {
		return nil
	}
	pattern := regexp.QuoteMeta(query)
	if opts.Regex {
		pattern = query
	}
	if opts.WholeWord {
		pattern = `(?:` + pattern + `)`
	}
	if !opts.CaseSensitive {
		pattern = "(?i)" + pattern
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil
	}

	var hits []Hit
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			if path != root && searchSkipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if max > 0 && len(hits) >= max {
			return fs.SkipAll
		}
		info, err := d.Info()
		if err != nil || info.Size() > maxSearchFileSize {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil || looksBinary(data) {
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

	sort.SliceStable(hits, func(i, j int) bool {
		a, b := hits[i], hits[j]
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.MatchStart < b.MatchStart
	})
	return hits
}

// looksBinary reports whether data has a NUL byte within its first 8 KiB.
func looksBinary(data []byte) bool {
	n := len(data)
	if n > 8192 {
		n = 8192
	}
	for _, b := range data[:n] {
		if b == 0 {
			return true
		}
	}
	return false
}
