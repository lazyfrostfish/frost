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
	"sort"
	"strings"
)

// Node is one entry of the workspace file tree.
type Node struct {
	Name     string
	Path     string
	IsDir    bool
	Children []*Node
}

// alwaysSkipDirs are directory names that are never walked into.
var alwaysSkipDirs = map[string]bool{
	".git":         true,
	".idea":        true,
	"node_modules": true,
}

// skipTreeEntry reports whether a directory entry should be hidden from the
// workspace tree: node_modules and every dot-entry (.git, .idea, .env, ...).
func skipTreeEntry(name string) bool {
	if strings.HasPrefix(name, ".") {
		return true
	}
	return alwaysSkipDirs[name]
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
	entries, err := os.ReadDir(dir)
	if err != nil {
		// An unreadable subdirectory is kept as an empty directory instead
		// of failing the whole scan.
		return n
	}
	for _, e := range entries {
		if skipTreeEntry(e.Name()) {
			continue
		}
		child := &Node{Name: e.Name(), Path: filepath.Join(dir, e.Name()), IsDir: e.IsDir()}
		if child.IsDir {
			child = scanDir(child.Path, e.Name())
		}
		n.Children = append(n.Children, child)
	}
	sortNodes(n.Children)
	return n
}

func sortNodes(nodes []*Node) {
	sort.SliceStable(nodes, func(i, j int) bool {
		a, b := nodes[i], nodes[j]
		if a.IsDir != b.IsDir {
			return a.IsDir
		}
		la, lb := strings.ToLower(a.Name), strings.ToLower(b.Name)
		if la != lb {
			return la < lb
		}
		return a.Name < b.Name
	})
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
