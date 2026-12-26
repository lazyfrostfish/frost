package orbit

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func splitHunks(t *testing.T, diff string) []string {
	t.Helper()
	if !strings.HasPrefix(diff, "@@") {
		i := strings.Index(diff, "\n@@")
		if i < 0 {
			t.Fatalf("diff has no hunks: %q", diff)
		}
		diff = diff[i+1:]
	}
	var hunks []string
	for len(diff) > 0 {
		next := strings.Index(diff[1:], "\n@@")
		if next < 0 {
			hunks = append(hunks, diff)
			break
		}
		cut := next + 1
		hunks = append(hunks, diff[:cut+1])
		diff = diff[cut+1:]
	}
	return hunks
}

func TestGitDiffBlameGraphAndHunkStaging(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	dir := t.TempDir()
	runGitTest(t, dir, "init")
	runGitTest(t, dir, "config", "user.email", "orbit@example.com")
	runGitTest(t, dir, "config", "user.name", "Orbit Test")
	path := filepath.Join(dir, "file.txt")
	lines := make([]string, 0, 14)
	for i := 1; i <= 14; i++ {
		lines = append(lines, "line "+string(rune('a'+i-1)))
	}
	writeTestFile(t, path, strings.Join(lines, "\n")+"\n")
	runGitTest(t, dir, "add", "file.txt")
	runGitTest(t, dir, "commit", "-m", "first")

	svc := newTestService(t)
	if _, err := svc.OpenProject(dir); err != nil {
		t.Fatal(err)
	}

	// modify the first and last line so the diff has two separate hunks
	lines[0] = "line ALPHA"
	lines[13] = "line OMEGA"
	if err := svc.SaveFile(path, strings.Join(lines, "\n")+"\n"); err != nil {
		t.Fatal(err)
	}
	diff, ok := svc.GitDiffFor("file.txt", false)
	if !ok {
		t.Fatal("GitDiffFor(unstaged) failed")
	}
	hunks := splitHunks(t, diff)
	if len(hunks) != 2 {
		t.Fatalf("expected 2 hunks, got %d:\n%s", len(hunks), diff)
	}
	if !strings.Contains(hunks[0], "ALPHA") {
		t.Fatalf("first hunk = %q", hunks[0])
	}

	// stage only the first hunk
	if err := svc.GitApplyHunk("file.txt", hunks[0], false); err != nil {
		t.Fatalf("GitApplyHunk(stage): %v", err)
	}
	d := svc.GitStatusDetailed()
	requireGitFile(t, d.Staged, "file.txt", "MM")
	requireGitFile(t, d.Unstaged, "file.txt", "MM")
	stagedDiff, ok := svc.GitDiffFor("file.txt", true)
	if !ok || !strings.Contains(stagedDiff, "ALPHA") || strings.Contains(stagedDiff, "OMEGA") {
		t.Fatalf("staged diff = %q, ok=%v", stagedDiff, ok)
	}
	unstagedDiff, ok := svc.GitDiffFor("file.txt", false)
	if !ok || !strings.Contains(unstagedDiff, "OMEGA") || strings.Contains(unstagedDiff, "ALPHA") {
		t.Fatalf("unstaged diff = %q, ok=%v", unstagedDiff, ok)
	}

	// unstage that hunk again
	sh := splitHunks(t, stagedDiff)
	if err := svc.GitApplyHunk("file.txt", sh[0], true); err != nil {
		t.Fatalf("GitApplyHunk(unstage): %v", err)
	}
	d = svc.GitStatusDetailed()
	if len(d.Staged) != 0 {
		t.Fatalf("expected no staged changes, got %+v", d.Staged)
	}
	requireGitFile(t, d.Unstaged, "file.txt", " M")

	// blame returns annotated lines
	blames := svc.GitBlame("file.txt")
	if len(blames) != 14 {
		t.Fatalf("blame lines = %d, want 14", len(blames))
	}
	if blames[4].Author != "Orbit Test" || blames[4].Line != 5 || blames[4].Text != "line e" {
		t.Fatalf("blame[4] = %+v", blames[4])
	}
	if blames[0].Line != 1 || blames[0].Text != "line ALPHA" {
		t.Fatalf("blame[0] (modified line) = %+v", blames[0])
	}

	// commit and check graphed history metadata
	if err := svc.GitStage("file.txt"); err != nil {
		t.Fatal(err)
	}
	if err := svc.GitCommit("second"); err != nil {
		t.Fatal(err)
	}
	log := svc.GitLog(5)
	if len(log) != 2 {
		t.Fatalf("git log = %+v", log)
	}
	if len(log[0].Parents) != 1 || log[0].Subject != "second" || log[0].Refs == "" {
		t.Fatalf("log[0] = %+v", log[0])
	}
	if len(log[1].Parents) != 0 || log[1].Subject != "first" {
		t.Fatalf("log[1] = %+v", log[1])
	}
}

func TestRunTasksFromWorkspaceConfig(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, ".orbit", "run.json"), `{
		"tasks": [
			{"name": "构建", "command": "go build ./...", "cwd": "sub"},
			{"command": "go test ./...", "name": ""},
			{"name": "空", "command": "   "}
		]
	}`)
	svc := newTestService(t)
	if _, err := svc.OpenProject(dir); err != nil {
		t.Fatal(err)
	}
	tasks := svc.RunTasks()
	if len(tasks) != 2 {
		t.Fatalf("RunTasks = %+v", tasks)
	}
	if tasks[0].Name != "构建" || tasks[0].Command != "go build ./..." || tasks[0].Cwd != filepath.Join(dir, "sub") {
		t.Fatalf("tasks[0] = %+v", tasks[0])
	}
	if tasks[1].Name != "go test ./..." {
		t.Fatalf("tasks[1] name fallback = %+v", tasks[1])
	}
	if task, ok := svc.RunTaskByName("构建"); !ok || task.Command != "go build ./..." {
		t.Fatalf("RunTaskByName = %+v, %v", task, ok)
	}
	if _, ok := svc.RunTaskByName("missing"); ok {
		t.Fatal("RunTaskByName matched missing task")
	}

	// bare array form and invalid config
	writeTestFile(t, filepath.Join(dir, ".orbit", "run.json"), `[{"name":"one","command":"echo 1"}]`)
	if tasks := svc.RunTasks(); len(tasks) != 1 || tasks[0].Name != "one" {
		t.Fatalf("bare array tasks = %+v", tasks)
	}
	writeTestFile(t, filepath.Join(dir, ".orbit", "run.json"), `{not json`)
	if tasks := svc.RunTasks(); len(tasks) != 0 {
		t.Fatalf("invalid config tasks = %+v", tasks)
	}
	if _, err := os.Stat(filepath.Join(dir, ".orbit", "run.json")); err != nil {
		t.Fatal(err)
	}
}
