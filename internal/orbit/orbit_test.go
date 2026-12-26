package orbit

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"orbit/internal/core"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	return &Service{
		recPath: filepath.Join(t.TempDir(), "recent-projects.json"),
		home:    t.TempDir(),
	}
}

func writeTestFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func searchTestProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "a.txt"), "Alpha alpha ALPHA\nwhole alpha!\nalpha beta alpha\n")
	writeTestFile(t, filepath.Join(dir, "b.txt"), "alpha\r\nalphabet\r\n")
	writeTestFile(t, filepath.Join(dir, ".hidden.txt"), "alpha\n")
	writeTestFile(t, filepath.Join(dir, "node_modules", "skip.txt"), "alpha\n")
	writeTestFile(t, filepath.Join(dir, "dist", "skip.txt"), "alpha\n")
	writeTestFile(t, filepath.Join(dir, ".idea", "skip.txt"), "alpha\n")
	writeTestFile(t, filepath.Join(dir, ".git", "skip.txt"), "alpha\n")
	if err := os.WriteFile(filepath.Join(dir, "bin.dat"), []byte("alpha\x00binary"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(dir, "large.txt"), strings.Repeat("x", searchMaxFileSize+1)+"alpha\n")
	for i := 0; i < 12; i++ {
		name := filepath.Join(dir, "pkg", "dir"+string(rune('a'+i%4)), "file"+string(rune('a'+i))+".go")
		writeTestFile(t, name, "package p\n// alpha\nfunc alpha() {}\n")
	}
	return dir
}

func TestSearchProjectMatchesCore(t *testing.T) {
	dir := searchTestProject(t)
	queries := []struct {
		query string
		opts  core.SearchOptions
	}{
		{"alpha", core.SearchOptions{}},
		{"alpha", core.SearchOptions{CaseSensitive: true}},
		{"alpha", core.SearchOptions{WholeWord: true}},
		{"alpha", core.SearchOptions{WholeWord: true, CaseSensitive: true}},
		{"alpha|beta", core.SearchOptions{Regex: true}},
		{"alp.ha", core.SearchOptions{Regex: true}},
		{"alpha|beta", core.SearchOptions{Regex: true, WholeWord: true}},
		{"ALPHA", core.SearchOptions{}},
		{"alpha", core.SearchOptions{Regex: true}},
		{"(", core.SearchOptions{Regex: true}},
		{"", core.SearchOptions{}},
	}
	for _, tc := range queries {
		for _, max := range []int{0, 1, 3, 5, 500} {
			want := core.SearchWith(dir, tc.query, tc.opts, max)
			got := searchProject(dir, tc.query, tc.opts, max)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("searchProject(%q, %+v, max=%d) = %#v, want %#v", tc.query, tc.opts, max, got, want)
			}
			if tc.query == "" {
				continue
			}
			re := compileSearchRegex(tc.query, tc.opts)
			if re == nil {
				if got != nil {
					t.Fatalf("searchProject(%q, %+v) = %#v for invalid regex, want nil", tc.query, tc.opts, got)
				}
				continue
			}
			parallel := searchProjectParallel(dir, absRoot(dir), re, max, 4)
			if !reflect.DeepEqual(parallel, want) {
				t.Fatalf("searchProjectParallel(%q, %+v, max=%d) = %#v, want %#v", tc.query, tc.opts, max, parallel, want)
			}
		}
	}
}

func flattenTree(entries []TreeEntry) map[string]TreeEntry {
	out := make(map[string]TreeEntry)
	var add func([]TreeEntry)
	add = func(es []TreeEntry) {
		for _, e := range es {
			out[e.Rel] = e
			add(e.Children)
		}
	}
	add(entries)
	return out
}

func requireTree(t *testing.T, st State, wantRel string) {
	t.Helper()
	if st.Project == nil {
		t.Fatal("state has no project")
	}
	if _, ok := flattenTree(st.Tree)[wantRel]; !ok {
		t.Fatalf("tree missing %q; have %v", wantRel, flattenTree(st.Tree))
	}
}

func TestServiceStateCachesAndInvalidates(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "a.txt"), "alpha\n")
	svc := newTestService(t)

	st, err := svc.OpenProject(dir)
	if err != nil {
		t.Fatal(err)
	}
	requireTree(t, st, "a.txt")

	writeTestFile(t, filepath.Join(dir, "external.txt"), "external\n")
	cached := svc.Bootstrap()
	if _, ok := flattenTree(cached.Tree)["external.txt"]; ok {
		t.Fatal("Bootstrap bypassed the cached tree without Refresh")
	}

	st = svc.Refresh()
	requireTree(t, st, "external.txt")

	savedPath := filepath.Join(dir, "saved.txt")
	if err := svc.SaveFile(savedPath, "saved\n"); err != nil {
		t.Fatal(err)
	}
	st = svc.Bootstrap()
	requireTree(t, st, "saved.txt")

	st, err = svc.CreateFile(dir, "created.txt")
	if err != nil {
		t.Fatal(err)
	}
	requireTree(t, st, "created.txt")

	st, err = svc.CreateDir(dir, "folder")
	if err != nil {
		t.Fatal(err)
	}
	requireTree(t, st, "folder")

	st, err = svc.Rename(filepath.Join(dir, "created.txt"), filepath.Join(dir, "folder", "moved.txt"))
	if err != nil {
		t.Fatal(err)
	}
	entries := flattenTree(st.Tree)
	if _, ok := entries["folder/moved.txt"]; !ok {
		t.Fatalf("tree missing moved file; have %v", entries)
	}
	if _, ok := entries["created.txt"]; ok {
		t.Fatalf("tree still contains old name; have %v", entries)
	}

	st, err = svc.Delete(filepath.Join(dir, "folder", "moved.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := flattenTree(st.Tree)["folder/moved.txt"]; ok {
		t.Fatal("tree still contains deleted file")
	}

	st = svc.CloseProject()
	if st.Project != nil {
		t.Fatalf("CloseProject left project %+v", st.Project)
	}
	if len(st.Tree) != 0 {
		t.Fatalf("CloseProject left tree %v", st.Tree)
	}
}

func TestServiceSearchSeesSavedContent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "doc.txt")
	writeTestFile(t, path, "nothing here\n")
	svc := newTestService(t)
	if _, err := svc.OpenProject(dir); err != nil {
		t.Fatal(err)
	}
	if hits := svc.Search("needle", false); len(hits) != 0 {
		t.Fatalf("got %d hits before save, want 0", len(hits))
	}
	if err := svc.SaveFile(path, "a needle appears\n"); err != nil {
		t.Fatal(err)
	}
	hits := svc.Search("needle", false)
	if len(hits) != 1 || hits[0].Rel != "doc.txt" || hits[0].Line != 1 {
		t.Fatalf("search after save = %+v", hits)
	}
}

func runGitTest(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	hideWindow(cmd)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func requireGitFile(t *testing.T, files []GitFile, rel, status string) {
	t.Helper()
	for _, f := range files {
		if f.Rel == rel && f.Status == status {
			return
		}
	}
	t.Fatalf("missing git file %q with status %q in %+v", rel, status, files)
}

func TestServiceGitCachesAndSnapshotParity(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	dir := t.TempDir()
	runGitTest(t, dir, "init")
	runGitTest(t, dir, "config", "user.email", "orbit@example.com")
	runGitTest(t, dir, "config", "user.name", "Orbit Test")
	path := filepath.Join(dir, "file.txt")
	writeTestFile(t, path, "v1\n")
	runGitTest(t, dir, "add", "file.txt")
	runGitTest(t, dir, "commit", "-m", "first")

	svc := newTestService(t)
	st, err := svc.OpenProject(dir)
	if err != nil {
		t.Fatal(err)
	}
	if st.Project == nil || !st.Project.IsGit || st.Project.Branch == "" {
		t.Fatalf("open project = %+v", st.Project)
	}
	detailed := svc.GitStatusDetailed()
	if !detailed.IsGit || detailed.Branch == "" {
		t.Fatalf("initial GitStatusDetailed = %+v", detailed)
	}
	if len(detailed.Staged)+len(detailed.Unstaged)+len(detailed.Untracked) != 0 {
		t.Fatalf("initial GitStatusDetailed has changes: %+v", detailed)
	}
	if info := svc.Git(); !info.IsGit || len(info.Changed) != 0 {
		t.Fatalf("initial Git() = %+v", info)
	}
	if head, ok := svc.GitHeadFile("file.txt"); !ok || head != "v1\n" {
		t.Fatalf("initial GitHeadFile = %q, %v", head, ok)
	}
	if want := core.Git(dir); !reflect.DeepEqual(gitStatusSnapshot(dir), want) {
		t.Fatalf("gitStatusSnapshot = %+v, want %+v", gitStatusSnapshot(dir), want)
	}

	if err := svc.SaveFile(path, "v2\n"); err != nil {
		t.Fatal(err)
	}
	detailed = svc.GitStatusDetailed()
	if !detailed.IsGit || len(detailed.Staged) != 0 {
		t.Fatalf("after save GitStatusDetailed = %+v", detailed)
	}
	requireGitFile(t, detailed.Unstaged, "file.txt", " M")
	if info := svc.Git(); len(info.Changed) != 1 || info.Changed[0].Rel != "file.txt" {
		t.Fatalf("Git() after save = %+v", info)
	}
	if want := core.Git(dir); !reflect.DeepEqual(gitStatusSnapshot(dir), want) {
		t.Fatalf("gitStatusSnapshot after save = %+v, want %+v", gitStatusSnapshot(dir), want)
	}
	if head, ok := svc.GitHeadFile("file.txt"); !ok || head != "v1\n" {
		t.Fatalf("GitHeadFile after save = %q, %v", head, ok)
	}

	if err := svc.GitStage("file.txt"); err != nil {
		t.Fatal(err)
	}
	detailed = svc.GitStatusDetailed()
	if len(detailed.Unstaged) != 0 {
		t.Fatalf("GitStatusDetailed after stage = %+v", detailed)
	}
	requireGitFile(t, detailed.Staged, "file.txt", "M ")
	if info := svc.Git(); len(info.Changed) != 1 || info.Changed[0].Rel != "file.txt" {
		t.Fatalf("Git() after stage = %+v", info)
	}

	if err := svc.GitCommit("second"); err != nil {
		t.Fatal(err)
	}
	if head, ok := svc.GitHeadFile("file.txt"); !ok || head != "v2\n" {
		t.Fatalf("GitHeadFile after commit = %q, %v", head, ok)
	}
	detailed = svc.GitStatusDetailed()
	if len(detailed.Staged)+len(detailed.Unstaged)+len(detailed.Untracked) != 0 {
		t.Fatalf("GitStatusDetailed after commit = %+v", detailed)
	}
	if info := svc.Git(); len(info.Changed) != 0 || info.Branch == "" {
		t.Fatalf("Git() after commit = %+v", info)
	}
	if want := core.Git(dir); !reflect.DeepEqual(gitStatusSnapshot(dir), want) {
		t.Fatalf("gitStatusSnapshot after commit = %+v, want %+v", gitStatusSnapshot(dir), want)
	}
}

func TestServiceNonGitProject(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "a.txt"), "alpha\n")
	if inGitRepo(dir) {
		t.Skip("temp dir is inside a git repository")
	}
	svc := newTestService(t)
	if _, err := svc.OpenProject(dir); err != nil {
		t.Fatal(err)
	}
	if info := svc.Git(); info.IsGit || info.Branch != "" || len(info.Changed) != 0 {
		t.Fatalf("Git() in non-git project = %+v", info)
	}
	if detailed := svc.GitStatusDetailed(); detailed.IsGit || detailed.Branch != "" {
		t.Fatalf("GitStatusDetailed in non-git project = %+v", detailed)
	}
	if _, ok := svc.GitHeadFile("a.txt"); ok {
		t.Fatal("GitHeadFile succeeded outside a git repository")
	}
}
