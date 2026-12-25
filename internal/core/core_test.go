package core

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func childNames(n *Node) []string {
	out := make([]string, 0, len(n.Children))
	for _, c := range n.Children {
		out = append(out, c.Name)
	}
	return out
}

func TestScan(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "main.go"), "package main\n")
	mustWrite(t, filepath.Join(root, "README.md"), "# readme\n")
	mustWrite(t, filepath.Join(root, "alpha", "a.txt"), "a")
	mustWrite(t, filepath.Join(root, "Beta", "b.txt"), "b")
	mustWrite(t, filepath.Join(root, ".hidden"), "secret")
	mustWrite(t, filepath.Join(root, ".git", "config"), "x")
	mustWrite(t, filepath.Join(root, ".idea", "workspace.xml"), "x")
	mustWrite(t, filepath.Join(root, "node_modules", "pkg", "index.js"), "x")

	tree, err := Scan(root)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if !tree.IsDir || tree.Name != filepath.Base(root) {
		t.Errorf("root node = %q isDir=%v", tree.Name, tree.IsDir)
	}

	// Directories first, then files, both case-insensitive.
	got := childNames(tree)
	want := []string{"alpha", "Beta", "main.go", "README.md"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("children = %v, want %v", got, want)
	}
	if len(tree.Children[0].Children) != 1 || tree.Children[0].Children[0].Name != "a.txt" {
		t.Errorf("nested alpha children = %v", childNames(tree.Children[0]))
	}
	if tree.Children[0].Children[0].Path != filepath.Join(root, "alpha", "a.txt") {
		t.Errorf("nested path = %q", tree.Children[0].Children[0].Path)
	}

	flat := tree.Flatten()
	if len(flat) != 7 {
		t.Errorf("Flatten len = %d, want 7", len(flat))
	}
	if len(flat) > 0 && flat[0] != tree {
		t.Errorf("Flatten should start with the receiver")
	}
	seen := map[string]bool{}
	for _, n := range flat {
		seen[n.Name] = true
	}
	for _, hidden := range []string{".hidden", ".git", ".idea", "node_modules", "config", "index.js"} {
		if seen[hidden] {
			t.Errorf("Flatten includes skipped entry %q", hidden)
		}
	}
	var nilNode *Node
	if nilNode.Flatten() != nil {
		t.Errorf("nil Flatten should be nil")
	}

	if _, err := Scan(filepath.Join(root, "missing")); err == nil {
		t.Errorf("Scan(missing) should fail")
	}
	if _, err := Scan(filepath.Join(root, "main.go")); err == nil {
		t.Errorf("Scan(file) should fail")
	}
}

func TestGoDiagnostics(t *testing.T) {
	good := []byte("package main\n\nfunc main() {}\n")
	if is := GoDiagnostics("good.go", good); len(is) != 0 {
		t.Errorf("valid source produced %d issues: %+v", len(is), is)
	}

	src := []byte("package main\n\nfunc main() {\n\tx := \n}\n")
	issues := GoDiagnostics("main.go", src)
	if len(issues) == 0 {
		t.Fatalf("expected syntax issues for invalid source")
	}
	for _, is := range issues {
		if is.Path != "main.go" {
			t.Errorf("Path = %q", is.Path)
		}
		if is.Severity != "error" {
			t.Errorf("Severity = %q, want error", is.Severity)
		}
		if is.Line < 1 || is.Col < 1 || is.Message == "" {
			t.Errorf("bad issue: %+v", is)
		}
		if is.Start < 0 || is.End > len(src) || is.Start > is.End {
			t.Errorf("bad offsets: %+v (len=%d)", is, len(src))
		}
		if is.Start < len(src) && is.End > is.Start {
			if string(src[is.Start:is.End]) == "" {
				t.Errorf("empty span for %+v", is)
			}
		}
	}
	foundLine := false
	for _, is := range issues {
		if is.Line >= 4 {
			foundLine = true
		}
	}
	if !foundLine {
		t.Errorf("no issue at line 4 or later: %+v", issues)
	}
}

func TestVet(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "go.mod"), "module vetprobe\n\ngo 1.21\n")
	mustWrite(t, filepath.Join(dir, "main.go"),
		"package vetprobe\n\nimport \"fmt\"\n\nfunc Bad() {\n\tfmt.Printf(\"%d\", \"x\")\n}\n")

	issues := Vet(context.Background(), dir)
	if len(issues) == 0 {
		t.Fatalf("Vet returned no issues")
	}
	for _, is := range issues {
		if is.Severity != "warning" {
			t.Errorf("Severity = %q, want warning", is.Severity)
		}
		if !strings.HasSuffix(filepath.ToSlash(is.Path), "main.go") {
			t.Errorf("Path = %q, want .../main.go", is.Path)
		}
		if is.Line < 1 || is.Col < 1 || is.Message == "" {
			t.Errorf("bad issue: %+v", is)
		}
	}
	joined := ""
	for _, is := range issues {
		joined += is.Message + "\n"
	}
	if !strings.Contains(joined, "Printf") && !strings.Contains(joined, "format") {
		t.Errorf("unexpected vet message: %q", joined)
	}

	clean := t.TempDir()
	mustWrite(t, filepath.Join(clean, "go.mod"), "module vetclean\n\ngo 1.21\n")
	mustWrite(t, filepath.Join(clean, "main.go"), "package vetclean\n\nfunc Fine() int { return 1 }\n")
	if is := Vet(context.Background(), clean); len(is) != 0 {
		t.Errorf("Vet on clean module = %+v", is)
	}
}

func TestTodoScanner(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "a.go"), "package a\n// TODO: fix the bug\nvar x = 1 // FIXME later\n")
	mustWrite(t, filepath.Join(root, "notes.md"), "# Notes\n\n- TODO: write docs\n")
	mustWrite(t, filepath.Join(root, "web", "app.ts"), "// HACK: temporary\nexport const s = 'TODO inside string';\n")
	mustWrite(t, filepath.Join(root, "script.py"), "# TODO: ignored\n")
	mustWrite(t, filepath.Join(root, ".hidden", "x.go"), "// TODO: ignored\n")
	mustWrite(t, filepath.Join(root, "node_modules", "x.go"), "// TODO: ignored\n")

	todos := TodoScanner(root)
	if len(todos) != 5 {
		t.Fatalf("TodoScanner returned %d todos: %+v", len(todos), todos)
	}

	first := todos[0]
	if first.Rel != "a.go" || first.Line != 2 || first.Col != 4 || first.Kind != "TODO" || first.Text != "fix the bug" {
		t.Errorf("first todo = %+v", first)
	}
	if first.Path != filepath.Join(root, "a.go") {
		t.Errorf("first Path = %q", first.Path)
	}
	if todos[1].Kind != "FIXME" || todos[1].Text != "later" || todos[1].Line != 3 {
		t.Errorf("second todo = %+v", todos[1])
	}
	if todos[2].Kind != "TODO" || todos[2].Rel != "notes.md" || todos[2].Text != "write docs" {
		t.Errorf("third todo = %+v", todos[2])
	}
	if todos[3].Kind != "HACK" || todos[3].Rel != "web/app.ts" {
		t.Errorf("fourth todo = %+v", todos[3])
	}
	for _, td := range todos {
		if strings.HasPrefix(td.Path, filepath.Join(root, ".hidden")) || strings.Contains(td.Path, "node_modules") || strings.HasSuffix(td.Path, ".py") {
			t.Errorf("scanned excluded file: %+v", td)
		}
	}

	// Cap: never more than 500 markers.
	many := t.TempDir()
	mustWrite(t, filepath.Join(many, "many.go"), strings.Repeat("// TODO item\n", 600))
	if got := TodoScanner(many); len(got) != 500 {
		t.Errorf("cap: got %d todos, want 500", len(got))
	}
}

func TestSearch(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "a.go"), "package a\n\n// Hello World\nvar hello = 1\n")
	mustWrite(t, filepath.Join(root, "b.txt"), "nothing here\n")
	mustWrite(t, filepath.Join(root, "sub", "c.txt"), "say hello\n")
	mustWrite(t, filepath.Join(root, "dist", "skip.txt"), "hello\n")
	mustWrite(t, filepath.Join(root, "node_modules", "n.js"), "hello\n")
	mustWrite(t, filepath.Join(root, ".git", "config"), "hello\n")
	mustWrite(t, filepath.Join(root, ".idea", "x"), "hello\n")
	mustWrite(t, filepath.Join(root, "bin.dat"), "hello\x00world")
	mustWrite(t, filepath.Join(root, "big.txt"), strings.Repeat("a", (2<<20)+100)+"hello")

	hits := Search(root, "hello", false, 0)
	if len(hits) != 3 {
		t.Fatalf("Search returned %d hits: %+v", len(hits), hits)
	}
	h := hits[0]
	if h.Rel != "a.go" || h.Line != 3 || h.Col != 4 || h.Text != "// Hello World" || h.MatchStart != 3 || h.MatchEnd != 8 {
		t.Errorf("first hit = %+v", h)
	}
	if h.Path != filepath.Join(root, "a.go") {
		t.Errorf("first hit Path = %q", h.Path)
	}
	if hits[1].Line != 4 || hits[1].Col != 5 || hits[1].MatchStart != 4 || hits[1].MatchEnd != 9 {
		t.Errorf("second hit = %+v", hits[1])
	}
	if hits[2].Rel != "sub/c.txt" || hits[2].Line != 1 {
		t.Errorf("third hit = %+v", hits[2])
	}
	if got := hits[1].Text[hits[1].MatchStart:hits[1].MatchEnd]; got != "hello" {
		t.Errorf("MatchStart:MatchEnd = %q", got)
	}

	if got := Search(root, "Hello", true, 0); len(got) != 1 || got[0].Line != 3 {
		t.Errorf("case-sensitive Search = %+v", got)
	}
	if got := Search(root, "hello", false, 1); len(got) != 1 {
		t.Errorf("max=1 returned %d hits", len(got))
	}
	if got := Search(root, "", false, 0); got != nil && len(got) != 0 {
		t.Errorf("empty query returned %d hits", len(got))
	}
	if got := Search(filepath.Join(root, "nope"), "hello", false, 0); len(got) != 0 {
		t.Errorf("missing root returned %d hits", len(got))
	}
}

func TestGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}

	dir := t.TempDir()
	if st := Git(dir); st.Branch != "" || len(st.Changed) != 0 {
		t.Errorf("Git(non-repo) = %+v", st)
	}

	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	runGit("init")
	mustWrite(t, filepath.Join(dir, "tracked.txt"), "one\n")
	runGit("add", "-A")
	runGit("-c", "user.email=t@t", "-c", "user.name=t", "commit", "-m", "init")

	st := Git(dir)
	if st.Branch == "" || len(st.Changed) != 0 {
		t.Fatalf("Git(clean repo) = %+v", st)
	}
	wantBranch := strings.TrimSpace(string(mustOutput(t, "git", "-C", dir, "rev-parse", "--abbrev-ref", "HEAD")))
	if st.Branch != wantBranch {
		t.Errorf("Branch = %q, want %q", st.Branch, wantBranch)
	}

	mustWrite(t, filepath.Join(dir, "tracked.txt"), "two\n")
	mustWrite(t, filepath.Join(dir, "new.txt"), "new\n")
	mustWrite(t, filepath.Join(dir, "sub", "deep.txt"), "deep\n")
	st = Git(dir)
	set := map[string]bool{}
	for _, p := range st.Changed {
		set[p] = true
	}
	for _, want := range []string{"tracked.txt", "new.txt", "sub/deep.txt"} {
		if !set[want] {
			t.Errorf("Changed = %v, missing %q", st.Changed, want)
		}
	}
	if len(st.Changed) != 3 {
		t.Errorf("Changed = %v, want 3 entries", st.Changed)
	}
}

func mustOutput(t *testing.T, name string, args ...string) []byte {
	t.Helper()
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		t.Fatalf("%s %v: %v", name, args, err)
	}
	return out
}

func TestFiles(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.txt")
	if err := WriteText(p, "hello"); err != nil {
		t.Fatalf("WriteText: %v", err)
	}
	if got, err := ReadText(p); err != nil || got != "hello" {
		t.Fatalf("ReadText = %q, %v", got, err)
	}

	np := filepath.Join(dir, "new.txt")
	if err := CreateFile(np); err != nil {
		t.Fatalf("CreateFile: %v", err)
	}
	if err := CreateFile(np); err == nil || !errors.Is(err, os.ErrExist) {
		t.Errorf("second CreateFile err = %v, want os.ErrExist", err)
	}

	nd := filepath.Join(dir, "sub", "deep")
	if err := CreateDir(nd); err != nil {
		t.Fatalf("CreateDir: %v", err)
	}
	if fi, err := os.Stat(nd); err != nil || !fi.IsDir() {
		t.Errorf("CreateDir did not create a directory: %v", err)
	}

	if err := Rename(np, filepath.Join(dir, "renamed.txt")); err != nil {
		t.Fatalf("Rename: %v", err)
	}
	if _, err := os.Stat(np); !os.IsNotExist(err) {
		t.Errorf("old path should be gone: %v", err)
	}
	if err := Delete(filepath.Join(dir, "renamed.txt")); err != nil {
		t.Fatalf("Delete file: %v", err)
	}
	if err := Delete(nd); err != nil {
		t.Fatalf("Delete dir: %v", err)
	}
	if _, err := os.Stat(nd); !os.IsNotExist(err) {
		t.Errorf("deleted dir still exists: %v", err)
	}

	if got := Rel(dir, filepath.Join(dir, "sub", "x.go")); got != "sub/x.go" {
		t.Errorf("Rel = %q, want sub/x.go", got)
	}
	if got := Rel(dir, dir); got != "." {
		t.Errorf("Rel(dir, dir) = %q, want .", got)
	}

	if !IsGoFile("main.go") || !IsGoFile("MAIN.GO") || IsGoFile("go.mod") || IsGoFile("main.go.bak") {
		t.Errorf("IsGoFile is wrong")
	}

	cases := map[string]string{
		"main.go":       "go",
		"go.mod":        "mod",
		"README.md":     "md",
		"package.json":  "json",
		"config.yml":    "yaml",
		"notes.txt":     "text",
		"logo.png":      "image",
		"archive.tgz":   "other",
		"Makefile":      "text",
		"weird.unknown": "other",
	}
	for name, want := range cases {
		if got := Classify(name); got != want {
			t.Errorf("Classify(%q) = %q, want %q", name, got, want)
		}
	}
}
