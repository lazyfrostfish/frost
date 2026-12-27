package orbit

import (
	"path/filepath"
	"strings"
	"time"

	"orbit/internal/core"
)

// GitDetailed is the source-control panel state: staged and unstaged changes
// plus untracked files, each with its porcelain status code.
type GitDetailed struct {
	IsGit     bool      `json:"isGit"`
	Branch    string    `json:"branch"`
	Staged    []GitFile `json:"staged"`
	Unstaged  []GitFile `json:"unstaged"`
	Untracked []GitFile `json:"untracked"`
}

type gitSnapshot struct {
	summary  core.GitStatus
	detailed GitDetailed
}

// GitStatusDetailed returns the full working-tree status of the open project.
func (s *Service) GitStatusDetailed() GitDetailed {
	return cloneGitDetailed(s.cachedGit(s.projectRoot()).detailed)
}

func readGitStatus(root string) gitSnapshot {
	out, ok := gitRun(root, 5*time.Second, "status", "--porcelain=v2", "--branch", "-z", "-uall")
	if !ok {
		return gitSnapshot{}
	}
	return parseGitStatus(root, out)
}

// Porcelain v2 reports branch metadata and both index and worktree changes
// in one command. NUL delimiters preserve whitespace, arrows and newlines.
func parseGitStatus(root, out string) gitSnapshot {
	var snap gitSnapshot
	d := &snap.detailed
	d.IsGit = true
	for out != "" {
		var record string
		record, out, _ = strings.Cut(out, "\x00")
		if branch, ok := strings.CutPrefix(record, "# branch.head "); ok {
			if branch == "(detached)" {
				branch = "HEAD"
			}
			d.Branch, snap.summary.Branch = branch, branch
			continue
		}
		if len(record) < 3 {
			continue
		}
		var status, path string
		switch record[0] {
		case '?':
			status, path = "??", record[2:]
		case '1', '2', 'u':
			// Ordinary, renamed/copied and unmerged entries have different
			// numbers of metadata fields before the unescaped path.
			fields := 9
			if record[0] == '2' {
				fields = 10
				_, out, _ = strings.Cut(out, "\x00") // original path
			} else if record[0] == 'u' {
				fields = 11
			}
			parts := strings.SplitN(record, " ", fields)
			if len(parts) != fields || len(parts[1]) != 2 {
				continue
			}
			status, path = strings.ReplaceAll(parts[1], ".", " "), parts[fields-1]
		default:
			continue
		}
		if path == "" {
			continue
		}
		f := GitFile{Path: filepath.Join(root, filepath.FromSlash(path)), Rel: path, Status: status}
		snap.summary.Changed = append(snap.summary.Changed, path)
		if status == "??" {
			d.Untracked = append(d.Untracked, f)
			continue
		}
		if status[0] != ' ' {
			d.Staged = append(d.Staged, f)
		}
		if status[1] != ' ' {
			d.Unstaged = append(d.Unstaged, f)
		}
	}
	return snap
}
