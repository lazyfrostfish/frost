package core

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// GitStatus is a snapshot of a workspace's git state.
// Branch is empty when root is not a git repository.
type GitStatus struct {
	Branch  string
	Changed []string
}

// Git reads the current branch and the changed paths of the repository at
// root using `git -C root rev-parse --abbrev-ref HEAD` and
// `git -C root status --porcelain=v1 -uall`.
//
// Changed paths are relative to the repository root with forward slashes.
// A zero GitStatus (empty Branch, nil Changed) is returned when root is
// not a git repository or git is unavailable.
func Git(root string) GitStatus {
	var st GitStatus

	branch, ok := gitOutput(root, "rev-parse", "--abbrev-ref", "HEAD")
	if !ok {
		return st
	}
	st.Branch = strings.TrimSpace(branch)

	out, ok := gitOutput(root, "status", "--porcelain=v1", "-uall")
	if !ok {
		return st
	}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if len(line) < 4 {
			continue
		}
		p := line[3:]
		// Renames are printed as "old -> new"; report the new path.
		if i := strings.Index(p, " -> "); i >= 0 {
			p = p[i+4:]
		}
		p = unquoteGitPath(p)
		if p == "" {
			continue
		}
		st.Changed = append(st.Changed, filepath.ToSlash(p))
	}
	return st
}

func gitOutput(root string, args ...string) (string, bool) {
	all := make([]string, 0, len(args)+2)
	all = append(all, "-C", root)
	all = append(all, args...)
	cmd := exec.Command("git", all...)
	hideWindow(cmd)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	if err := cmd.Run(); err != nil {
		return "", false
	}
	return buf.String(), true
}

// unquoteGitPath undoes git's C-style quoting for unusual path names.
func unquoteGitPath(p string) string {
	p = strings.TrimSpace(p)
	if len(p) >= 2 && p[0] == '"' && p[len(p)-1] == '"' {
		if u, err := strconv.Unquote(p); err == nil {
			return u
		}
	}
	return p
}
