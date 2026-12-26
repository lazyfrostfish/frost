package orbit

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"orbit/internal/textenc"
)

// runEchoCommand returns a shell command that runs an echo-like action and is
// portable across platforms: Windows uses cmd.exe, POSIX uses sh.
func runEchoCommand(args ...string) string {
	if runtime.GOOS == "windows" {
		return "cmd /C echo " + strings.Join(args, " ")
	}
	return "echo " + strings.Join(args, " ")
}

func TestRunFuncInputCollectsStdoutAndStderr(t *testing.T) {
	dir := t.TempDir()
	svc := newTestService(t)
	svc.root = dir

	var lines []RunLine
	err := svc.RunFuncInput(context.Background(), dir, runEchoCommand("hello", "orbit"), nil, func(l RunLine) {
		lines = append(lines, l)
	})
	if err != nil {
		t.Fatalf("RunFuncInput echo: %v", err)
	}
	var joined strings.Builder
	for _, l := range lines {
		if l.Stream == "stdout" {
			joined.WriteString(l.Text)
		}
	}
	if !strings.Contains(joined.String(), "hello orbit") {
		t.Fatalf("stdout lines = %+v, want hello orbit", lines)
	}

	// A failing command returns a non-nil error and reports stderr lines.
	lines = nil
	err = svc.RunFuncInput(context.Background(), dir, runEchoCommand("fail")+" & exit 3", nil, func(l RunLine) {
		lines = append(lines, l)
	})
	if runtime.GOOS != "windows" {
		if err == nil {
			t.Fatal("failing command should return an error")
		}
		if len(lines) == 0 {
			t.Fatal("failing command should capture output before exit")
		}
	}
}

func TestRunFuncInputReadsStdin(t *testing.T) {
	dir := t.TempDir()
	svc := newTestService(t)
	svc.root = dir

	cmd := "cat"
	if runtime.GOOS == "windows" {
		cmd = "more"
	}
	var lines []RunLine
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := svc.RunFuncInput(ctx, dir, cmd, bytes.NewBufferString("piped-input\n"), func(l RunLine) {
		lines = append(lines, l)
	})
	if err != nil {
		t.Fatalf("RunFuncInput with stdin: %v", err)
	}
	found := false
	for _, l := range lines {
		if strings.Contains(l.Text, "piped-input") {
			found = true
		}
	}
	if !found {
		t.Fatalf("stdin text not echoed back: %+v", lines)
	}
}

func TestRunFuncInputRejectsEmptyCommandAndDir(t *testing.T) {
	svc := newTestService(t)
	if err := svc.RunFuncInput(context.Background(), t.TempDir(), "   ", nil, func(RunLine) {}); err == nil {
		t.Fatal("blank command should fail")
	}
	// No root and no dir.
	if err := svc.RunFuncInput(context.Background(), "", runEchoCommand("hi"), nil, func(RunLine) {}); err == nil {
		t.Fatal("missing directory should fail")
	}
}

func TestRunFuncInputUsesProjectRootWhenDirEmpty(t *testing.T) {
	dir := t.TempDir()
	svc := newTestService(t)
	svc.root = dir
	var lines []RunLine
	if err := svc.RunFuncInput(context.Background(), "", runEchoCommand("rooted"), nil, func(l RunLine) {
		lines = append(lines, l)
	}); err != nil {
		t.Fatalf("RunFuncInput default dir: %v", err)
	}
	found := false
	for _, l := range lines {
		if strings.Contains(l.Text, "rooted") {
			found = true
		}
	}
	if !found {
		t.Fatalf("output = %+v", lines)
	}
}

func TestRunFuncInputCancelKillsProcessTree(t *testing.T) {
	dir := t.TempDir()
	svc := newTestService(t)
	svc.root = dir

	// The child writes a marker file right away and then blocks for a long
	// time; the test waits for the marker and cancels. If cancellation only
	// killed the sh/cmd wrapper, RunFuncInput would return promptly anyway
	// because the output pipes close, so we also assert the overall time.
	marker := filepath.Join(dir, "started.txt")
	var cmd string
	if runtime.GOOS == "windows" {
		// No echo here: cmd.exe can block on output handles while the
		// parent waits for the pipe, so the child only writes the marker.
		cmd = "echo started> " + marker + " & ping -n 3 127.0.0.1 >nul & ping -n 30 127.0.0.1 >nul"
	} else {
		cmd = "echo started > " + marker + " && sleep 30"
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- svc.RunFuncInput(ctx, dir, cmd, nil, func(RunLine) {})
	}()
	waitFor(t, 4*time.Second, "child marker file", func() bool {
		_, err := os.Stat(marker)
		return err == nil
	})
	cancelStart := time.Now()
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancelled RunFuncInput err = %v, want context.Canceled", err)
		}
		if elapsed := time.Since(cancelStart); elapsed > 6*time.Second {
			t.Fatalf("cancellation took %v; process tree may not have been killed", elapsed)
		}
	case <-time.After(8 * time.Second):
		cancel()
		t.Fatal("RunFuncInput did not return after context cancellation")
	}
}

func TestRunFuncInputNilCallbackDoesNotPanic(t *testing.T) {
	dir := t.TempDir()
	svc := newTestService(t)
	svc.root = dir
	// onLine nil is tolerated (the scanner has a nil guard).
	if err := svc.RunFuncInput(context.Background(), dir, runEchoCommand("x"), nil, nil); err != nil {
		t.Fatalf("RunFuncInput with nil callback: %v", err)
	}
}

func TestRunFuncRecoversPanickingCallback(t *testing.T) {
	dir := t.TempDir()
	svc := newTestService(t)
	svc.root = dir
	err := svc.RunFuncInput(context.Background(), dir, runEchoCommand("boom"), nil, func(RunLine) {
		panic("callback panic")
	})
	if err != nil {
		t.Fatalf("a panicking line callback must not fail the process: %v", err)
	}
}

func TestKillProcessTreeNilCmdIsSafe(t *testing.T) {
	// Must not panic with a nil command or nil process.
	killProcessTree(nil)
}

func TestRunTasksLoadsTasksAndResolvesCwd(t *testing.T) {
	dir := t.TempDir()
	svc := newTestService(t)
	svc.OpenProject(dir)

	// Missing file → empty list.
	if tasks := svc.RunTasks(); len(tasks) != 0 {
		t.Fatalf("missing run.json = %+v, want empty", tasks)
	}
	writeTestFile(t, filepath.Join(dir, ".orbit", "run.json"), `{
		"tasks": [
			{"name": "  build  ", "command": "  go build ./...  ", "cwd": "cmd/app"},
			{"name": "", "command": "echo bare"},
			{"name": "blank", "command": "   "}
		]
	}`)
	tasks := svc.RunTasks()
	if len(tasks) != 2 {
		t.Fatalf("tasks = %+v, want 2", tasks)
	}
	if tasks[0].Name != "build" || tasks[0].Command != "go build ./..." {
		t.Errorf("task 0 = %+v", tasks[0])
	}
	if tasks[0].Cwd != filepath.Join(dir, "cmd", "app") {
		t.Errorf("task 0 cwd = %q, want %q", tasks[0].Cwd, filepath.Join(dir, "cmd", "app"))
	}
	if tasks[1].Name != "echo bare" || tasks[1].Cwd != "" {
		t.Errorf("task 1 = %+v", tasks[1])
	}
	if task, ok := svc.RunTaskByName("BUILD"); !ok || task.Name != "build" {
		t.Errorf("RunTaskByName(case-insensitive) = %+v %v", task, ok)
	}
	if _, ok := svc.RunTaskByName("  "); ok {
		t.Error("blank task name should not match")
	}
	if _, ok := svc.RunTaskByName("missing"); ok {
		t.Error("missing task should not match")
	}
}

func TestRunTasksAcceptsBareArrayAndAbsoluteCwd(t *testing.T) {
	dir := t.TempDir()
	abs := filepath.Join(dir, "sub")
	svc := newTestService(t)
	svc.OpenProject(dir)
	writeTestFile(t, filepath.Join(dir, ".orbit", "run.json"), `[
		{"name": "abs", "command": "echo hi", "cwd": "`+filepath.ToSlash(abs)+`"}
	]`)
	tasks := svc.RunTasks()
	if len(tasks) != 1 || tasks[0].Name != "abs" {
		t.Fatalf("tasks = %+v, want 1", tasks)
	}
	if !filepath.IsAbs(tasks[0].Cwd) {
		t.Errorf("absolute cwd became %q", tasks[0].Cwd)
	}
	// A type error anywhere in the file makes the whole task list invalid.
	writeTestFile(t, filepath.Join(dir, ".orbit", "run.json"), `[
		{"name": "abs", "command": "echo hi"},
		{"name": "bad", "command": 42}
	]`)
	if tasks := svc.RunTasks(); len(tasks) != 0 {
		t.Fatalf("malformed task list = %+v, want empty", tasks)
	}
}

func TestRunTasksToleratesBOMAndMalformedJSON(t *testing.T) {
	dir := t.TempDir()
	svc := newTestService(t)
	svc.OpenProject(dir)
	writeTestFile(t, filepath.Join(dir, ".orbit", "run.json"), "\xef\xbb\xbf{\"tasks\":[{\"name\":\"bom\",\"command\":\"echo ok\"}]}")
	if tasks := svc.RunTasks(); len(tasks) != 1 || tasks[0].Name != "bom" {
		t.Fatalf("BOM tasks = %+v, want 1", tasks)
	}
	writeTestFile(t, filepath.Join(dir, ".orbit", "run.json"), "{not json")
	if tasks := svc.RunTasks(); len(tasks) != 0 {
		t.Fatalf("malformed tasks = %+v, want empty", tasks)
	}
	writeTestFile(t, filepath.Join(dir, ".orbit", "run.json"), "   ")
	if tasks := svc.RunTasks(); len(tasks) != 0 {
		t.Fatalf("blank tasks = %+v, want empty", tasks)
	}
}

func TestRunTasksWithoutProject(t *testing.T) {
	svc := newTestService(t)
	if tasks := svc.RunTasks(); len(tasks) != 0 {
		t.Fatalf("no project tasks = %+v, want empty", tasks)
	}
}

func TestEncodingFilesRoundTrip(t *testing.T) {
	// A UTF-8 file with BOM decodes with the BOM encoding reported.
	dir := t.TempDir()
	path := filepath.Join(dir, "bom.txt")
	data, err := textenc.Encode("hello", textenc.UTF8BOM)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	svc := newTestService(t)
	svc.OpenProject(dir)
	info, err := svc.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if info.Encoding != textenc.UTF8BOM || info.Text != "hello" {
		t.Fatalf("read = %q enc=%q", info.Text, info.Encoding)
	}
	// Saving with the reported encoding must reproduce the same bytes.
	if err := svc.SaveFileEncoded(path, info.Text, info.Encoding); err != nil {
		t.Fatalf("SaveFileEncoded: %v", err)
	}
	raw, _ := os.ReadFile(path)
	if string(raw) != string(data) {
		t.Fatalf("round trip bytes = %x, want %x", raw, data)
	}
}
