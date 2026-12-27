// Package core provides the non-UI data services of the Orbit IDE:
// workspace tree scanning, Go diagnostics and TODO scanning, full-text
// search, git status and small filesystem helpers.
//
// The package depends on the Go standard library only.
package core

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Node is one entry of the workspace file tree.
type Node struct {
	Name     string
	Path     string
	IsDir    bool
	Children []*Node
}

func skipTreeEntry(name string) bool {
	return name == "node_modules" || strings.HasPrefix(name, ".")
}

// Scan recursively walks root and returns its directory tree.
//
// Entries are sorted with directories first, then files, both compared
// case-insensitively (ties broken by the exact name). Dot-entries and
// node_modules are skipped. Symbolic links are not followed.
func Scan(root string) (*Node, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("core.Scan: %s is not a directory", root)
	}
	return scanDir(abs, filepath.Base(abs)), nil
}

func scanDir(dir, name string) *Node {
	n := &Node{Name: name, Path: dir, IsDir: true}
	// File.ReadDir leaves entries unsorted. Sort once using the UI's
	// directory-first order, folding each name only once.
	f, err := os.Open(dir)
	if err != nil {
		return n
	}
	entries, err := f.ReadDir(-1)
	f.Close()
	if err != nil {
		return n
	}
	type entry struct {
		name, folded string
		dir          bool
	}
	visible := make([]entry, 0, len(entries))
	for _, e := range entries {
		name := e.Name()
		if !skipTreeEntry(name) {
			visible = append(visible, entry{name, strings.ToLower(name), e.IsDir()})
		}
	}
	slices.SortFunc(visible, func(a, b entry) int {
		if a.dir != b.dir {
			if a.dir {
				return -1
			}
			return 1
		}
		if a.folded != b.folded {
			return strings.Compare(a.folded, b.folded)
		}
		return strings.Compare(a.name, b.name)
	})
	if len(visible) == 0 {
		return n
	}
	n.Children = make([]*Node, len(visible))
	for i, e := range visible {
		path := filepath.Join(dir, e.name)
		if e.dir {
			n.Children[i] = scanDir(path, e.name)
		} else {
			n.Children[i] = &Node{Name: e.name, Path: path}
		}
	}
	return n
}

// Flatten returns the subtree in depth-first pre-order, starting with n
// itself. A nil receiver returns nil.
func (n *Node) Flatten() []*Node {
	if n == nil {
		return nil
	}
	out := make([]*Node, 0, 16)
	var walk func(*Node)
	walk = func(x *Node) {
		out = append(out, x)
		for _, c := range x.Children {
			walk(c)
		}
	}
	walk(n)
	return out
}
