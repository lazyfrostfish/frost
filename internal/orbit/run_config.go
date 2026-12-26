package orbit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// RunTask is one task configured in .orbit/run.json.
// Cwd is resolved to an absolute path relative to the project root.
type RunTask struct {
	Name    string `json:"name"`
	Command string `json:"command"`
	Cwd     string `json:"cwd,omitempty"`
}

type runConfigFile struct {
	Tasks []RunTask `json:"tasks"`
}

// RunTasks loads the workspace task list from .orbit/run.json.
// Both `{"tasks":[...]}` and a bare JSON array are accepted.
func (s *Service) RunTasks() []RunTask {
	root := s.projectRoot()
	if root == "" {
		return []RunTask{}
	}
	path := filepath.Join(root, ".orbit", "run.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return []RunTask{}
	}
	data = []byte(strings.TrimSpace(strings.TrimPrefix(string(data), "\xef\xbb\xbf")))
	if len(data) == 0 {
		return []RunTask{}
	}
	var raw []RunTask
	if data[0] == '[' {
		if err := json.Unmarshal(data, &raw); err != nil {
			return []RunTask{}
		}
	} else {
		var cfg runConfigFile
		if err := json.Unmarshal(data, &cfg); err != nil {
			return []RunTask{}
		}
		raw = cfg.Tasks
	}
	res := make([]RunTask, 0, len(raw))
	for _, t := range raw {
		t.Name = strings.TrimSpace(t.Name)
		t.Command = strings.TrimSpace(t.Command)
		if t.Command == "" {
			continue
		}
		if t.Name == "" {
			t.Name = t.Command
		}
		if strings.TrimSpace(t.Cwd) != "" {
			cwd := strings.TrimSpace(t.Cwd)
			if !filepath.IsAbs(cwd) {
				cwd = filepath.Join(root, cwd)
			}
			t.Cwd = filepath.Clean(cwd)
		}
		res = append(res, t)
	}
	return res
}

// RunTaskByName returns the workspace task matching name (case-insensitive).
func (s *Service) RunTaskByName(name string) (RunTask, bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		return RunTask{}, false
	}
	for _, t := range s.RunTasks() {
		if strings.EqualFold(t.Name, name) {
			return t, true
		}
	}
	return RunTask{}, false
}
