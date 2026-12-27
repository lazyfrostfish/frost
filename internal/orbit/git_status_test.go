package orbit

import (
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func TestParseGitStatus(t *testing.T) {
	data := "# branch.head (detached)\x00" +
		"1 MM N... 100644 100644 100644 abc def both.txt\x00" +
		"2 R. N... 100644 100644 100644 abc def R100 new -> name\x00old name\x00" +
		"u UU N... 100644 100644 100644 100644 abc def fed conflict\x00" +
		"?  untracked\nfile \x00"
	snap := parseGitStatus(t.TempDir(), data)
	want := []string{"both.txt", "new -> name", "conflict", " untracked\nfile "}
	if snap.summary.Branch != "HEAD" || !reflect.DeepEqual(snap.summary.Changed, want) {
		t.Fatalf("summary: %+v", snap.summary)
	}
	d := snap.detailed
	if !d.IsGit || d.Branch != "HEAD" || len(d.Staged) != 3 || len(d.Unstaged) != 2 || len(d.Untracked) != 1 {
		t.Fatalf("status: %+v", d)
	}
	requireGitFile(t, d.Staged, "new -> name", "R ")
	requireGitFile(t, d.Unstaged, "both.txt", "MM")
	requireGitFile(t, d.Untracked, want[3], "??")
}

func TestGitViewsShareSnapshotUntilRefresh(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git unavailable")
	}
	root := t.TempDir()
	runGitTest(t, root, "init")
	svc := newTestService(t)
	if _, err := svc.OpenProject(root); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, "file.txt"), "new")
	if d := svc.GitStatusDetailed(); !d.IsGit || len(d.Untracked) != 0 {
		t.Fatalf("views disagree: %+v", d)
	}
	st := svc.Refresh()
	d := svc.GitStatusDetailed()
	requireGitFile(t, d.Untracked, "file.txt", "??")
	st.Project.Changed[0] = "mutated"
	d.Untracked[0].Rel = "mutated"
	requireGitFile(t, svc.GitStatusDetailed().Untracked, "file.txt", "??")
	if got := svc.Bootstrap().Project.Changed[0]; got != "file.txt" {
		t.Fatalf("cache mutated: %s", got)
	}
}
