package appui

import (
	"path/filepath"

	"orbit/internal/orbit"

	"github.com/egoist/mygo/ui/command"
)

// fileFinderEntry is one openable file of the workspace tree.
type fileFinderEntry struct {
	path string
	rel  string
	name string
}

// fileFinderEntries flattens the project tree into the files FileFinder
// searches, in tree order.
func fileFinderEntries(tree []orbit.TreeEntry) []fileFinderEntry {
	var out []fileFinderEntry
	var walk func([]orbit.TreeEntry)
	walk = func(entries []orbit.TreeEntry) {
		for _, e := range entries {
			if e.Dir {
				walk(e.Children)
				continue
			}
			out = append(out, fileFinderEntry{path: e.Path, rel: e.Rel, name: e.Name})
		}
	}
	walk(tree)
	return out
}

// fileFinderScore ranks a file against the FileFinder query terms. Both the
// relative path and the basename are matched, with basename matches ranked
// first so "main" finds src/main.go before a deep vendor path containing
// "maintain".
func fileFinderScore(it command.Item, terms [][]rune) (int, bool) {
	if len(terms) == 0 {
		return 0, true
	}
	rel := filepath.ToSlash(it.Title)
	base := filepath.Base(filepath.FromSlash(rel))
	if base == "." || base == string(filepath.Separator) || base == "" {
		base = rel
	}
	total := 0
	for _, q := range terms {
		rScore, rOK := palFuzzy(rel, q)
		bScore, bOK := palFuzzy(base, q)
		if !rOK && !bOK {
			return 0, false
		}
		best := rScore
		if bOK {
			bScore += 600
			if !rOK || bScore > best {
				best = bScore
			}
		}
		total += best
	}
	return total, true
}
