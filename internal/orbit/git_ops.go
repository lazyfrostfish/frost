package orbit

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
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

// GitStatusDetailed returns the full working-tree status of the open project.
func (s *Service) GitStatusDetailed() GitDetailed {
	s.mu.RLock()
	root := s.root
	s.mu.RUnlock()
	if root == "" {
		return GitDetailed{}
	}
	return s.cachedGitDetailed(root)
}

func gitStatusDetailed(root string) GitDetailed {
	if root == "" {
		return GitDetailed{}
	}
	out, statusOK, branchOut, branchOK := gitRunPair(root, 5*time.Second,
		[]string{"status", "--porcelain=v1", "-uall"},
		[]string{"rev-parse", "--abbrev-ref", "HEAD"})
	if !statusOK {
		return GitDetailed{}
	}
	d := GitDetailed{IsGit: true}
	if branchOK {
		d.Branch = strings.TrimSpace(branchOut)
	}
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimRight(raw, "\r")
		if len(line) < 4 {
			continue
		}
		x, y := line[0], line[1]
		p := line[3:]
		if i := strings.Index(p, " -> "); i >= 0 {
			p = p[i+4:]
		}
		p = unquoteGitPath(p)
		if p == "" {
			continue
		}
		f := GitFile{
			Path:   filepath.Join(root, filepath.FromSlash(p)),
			Rel:    filepath.ToSlash(p),
			Status: string([]byte{x, y}),
		}
		if x == '?' && y == '?' {
			d.Untracked = append(d.Untracked, f)
			continue
		}
		if x != ' ' && x != '?' {
			d.Staged = append(d.Staged, f)
		}
		if y != ' ' && y != '?' {
			d.Unstaged = append(d.Unstaged, f)
		}
	}
	return d
}

// GitStage adds the given relative path (or all changes when rel is empty)
// to the index.
func (s *Service) GitStage(rel string) error {
	root := s.projectRoot()
	if root == "" {
		return errors.New("没有打开的项目")
	}
	if rel == "" {
		_, _, err := gitRunErr(root, 30*time.Second, "add", "-A")
		s.invalidateGitStatusCaches()
		return err
	}
	_, _, err := gitRunErr(root, 30*time.Second, "add", "--", rel)
	s.invalidateGitStatusCaches()
	return err
}

// GitUnstage removes the given path from the index, keeping the working tree
// change. An empty rel unstages everything.
func (s *Service) GitUnstage(rel string) error {
	root := s.projectRoot()
	if root == "" {
		return errors.New("没有打开的项目")
	}
	var err error
	if rel == "" {
		_, _, err = gitRunErr(root, 30*time.Second, "reset", "-q", "HEAD", "--")
	} else {
		_, _, err = gitRunErr(root, 30*time.Second, "reset", "-q", "HEAD", "--", rel)
	}
	if err != nil {
		// A repository without commits has no HEAD: fall back to rm --cached.
		if rel == "" {
			_, _, err = gitRunErr(root, 30*time.Second, "rm", "-r", "--cached", "-q", "--ignore-unmatch", ".")
		} else {
			_, _, err = gitRunErr(root, 30*time.Second, "rm", "--cached", "-q", "--ignore-unmatch", "--", rel)
		}
	}
	s.invalidateGitStatusCaches()
	return err
}

// GitStageAll stages every change in the working tree.
func (s *Service) GitStageAll() error {
	return s.GitStage("")
}

// GitUnstageAll removes every change from the index.
func (s *Service) GitUnstageAll() error {
	return s.GitUnstage("")
}

// GitDiscard restores a tracked file to its index state, or removes an
// untracked file. rel is relative to the project root and is rejected when
// it escapes the root.
func (s *Service) GitDiscard(rel string) error {
	root := s.projectRoot()
	if root == "" {
		return errors.New("没有打开的项目")
	}
	rel, abs, err := resolveGitPath(root, rel)
	if err != nil {
		return err
	}
	if _, _, err := gitRunErr(root, 5*time.Second, "ls-files", "--error-unmatch", "--", rel); err == nil {
		_, _, err := gitRunErr(root, 30*time.Second, "checkout", "--", rel)
		s.invalidateWorkingTreeCaches()
		return err
	}
	info, err := os.Lstat(abs)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return errors.New("只能丢弃文件")
	}
	err = os.Remove(abs)
	s.invalidateWorkingTreeCaches()
	return err
}

// GitCommit commits the staged changes with message.
func (s *Service) GitCommit(msg string) error {
	root := s.projectRoot()
	if root == "" {
		return errors.New("没有打开的项目")
	}
	msg = strings.TrimSpace(msg)
	if msg == "" {
		return errors.New("请输入提交说明")
	}
	_, _, err := gitRunErr(root, 60*time.Second, "commit", "-m", msg)
	s.invalidateHeadCaches()
	return err
}

// GitPush pushes the current branch.
func (s *Service) GitPush(ctx context.Context) error {
	root := s.projectRoot()
	if root == "" {
		return errors.New("没有打开的项目")
	}
	_, _, err := gitRunCtxErr(ctx, root, 120*time.Second, "push")
	return err
}

// GitPull pulls the current branch.
func (s *Service) GitPull(ctx context.Context) error {
	root := s.projectRoot()
	if root == "" {
		return errors.New("没有打开的项目")
	}
	_, _, err := gitRunCtxErr(ctx, root, 120*time.Second, "pull")
	s.invalidateCaches()
	return err
}

// GitHeadFile returns the content of rel as it is in HEAD, for the
// editor's change gutter. Files not tracked in HEAD have none.
func (s *Service) GitHeadFile(rel string) (string, bool) {
	root := s.projectRoot()
	rel = strings.TrimSpace(rel)
	if root == "" || rel == "" {
		return "", false
	}
	return s.cachedGitHeadFile(root, rel)
}

func (s *Service) projectRoot() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.root
}

// resolveGitPath validates rel against the project root and returns both
// its slash form and its absolute path.
func resolveGitPath(root, rel string) (string, string, error) {
	if strings.TrimSpace(rel) == "" {
		return "", "", errors.New("缺少文件路径")
	}
	if strings.ContainsRune(rel, 0) {
		return "", "", errors.New("文件路径无效")
	}
	clean := filepath.Clean(filepath.FromSlash(rel))
	if filepath.IsAbs(clean) || filepath.VolumeName(clean) != "" || clean == "." || clean == ".." ||
		strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", "", errors.New("文件路径不在项目内")
	}
	abs := filepath.Join(root, clean)
	trimmed, err := filepath.Rel(root, abs)
	if err != nil || trimmed == ".." || strings.HasPrefix(trimmed, ".."+string(filepath.Separator)) || filepath.IsAbs(trimmed) {
		return "", "", errors.New("文件路径不在项目内")
	}
	return filepath.ToSlash(trimmed), abs, nil
}

// inGitRepo is a cheap pre-check that avoids spawning git for workspaces
// outside a repository (common for scratch folders and temporary dirs).
// Environment overrides that change git's discovery rules fall through to
// git itself so behavior stays identical.
func inGitRepo(root string) bool {
	if root == "" {
		return false
	}
	if os.Getenv("GIT_DIR") != "" || os.Getenv("GIT_WORK_TREE") != "" ||
		os.Getenv("GIT_CEILING_DIRECTORIES") != "" || os.Getenv("GIT_DISCOVERY_ACROSS_FILESYSTEM") != "" {
		return true
	}
	dir, err := filepath.Abs(root)
	if err != nil {
		return true
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return true
		}
		// A bare repository has HEAD, objects and refs at its root.
		if st, err := os.Stat(filepath.Join(dir, "HEAD")); err == nil && !st.IsDir() {
			if ost, err := os.Stat(filepath.Join(dir, "objects")); err == nil && ost.IsDir() {
				if rst, err := os.Stat(filepath.Join(dir, "refs")); err == nil && rst.IsDir() {
					return true
				}
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return false
		}
		dir = parent
	}
}

// gitStatusSnapshot mirrors core.Git (branch + changed paths) while running
// rev-parse and status concurrently.
func gitStatusSnapshot(root string) core.GitStatus {
	var st core.GitStatus
	if root == "" {
		return st
	}
	branchOut, branchOK, statusOut, statusOK := gitRunPair(root, 0,
		[]string{"rev-parse", "--abbrev-ref", "HEAD"},
		[]string{"status", "--porcelain=v1", "-uall"})
	if !branchOK {
		return st
	}
	st.Branch = strings.TrimSpace(branchOut)
	if !statusOK {
		return st
	}
	for _, raw := range strings.Split(statusOut, "\n") {
		line := strings.TrimRight(raw, "\r")
		if len(line) < 4 {
			continue
		}
		p := line[3:]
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

// gitRun runs git in root and returns its stdout when it exits cleanly.
func gitRun(root string, timeout time.Duration, args ...string) (string, bool) {
	if !inGitRepo(root) {
		return "", false
	}
	return gitRunNoCheck(root, timeout, args...)
}

func gitRunNoCheck(root string, timeout time.Duration, args ...string) (string, bool) {
	out, _, err := gitRunCtxErr(context.Background(), root, timeout, args...)
	if err != nil {
		return "", false
	}
	return out, true
}

// gitRunPair runs two independent read-only git commands in parallel after
// a single repository check. A non-positive timeout runs without a deadline.
func gitRunPair(root string, timeout time.Duration, argsA, argsB []string) (string, bool, string, bool) {
	if !inGitRepo(root) {
		return "", false, "", false
	}
	var aOut, bOut string
	var aOK, bOK bool
	var wg sync.WaitGroup
	wg.Add(2)
	core.Go("orbit: git pair A", func() {
		defer wg.Done()
		aOut, aOK = gitRunNoCheck(root, timeout, argsA...)
	})
	core.Go("orbit: git pair B", func() {
		defer wg.Done()
		bOut, bOK = gitRunNoCheck(root, timeout, argsB...)
	})
	wg.Wait()
	return aOut, aOK, bOut, bOK
}

// gitRunErr runs git in root and returns stdout, stderr and the error.
func gitRunErr(root string, timeout time.Duration, args ...string) (string, string, error) {
	return gitRunCtxErr(context.Background(), root, timeout, args...)
}

func gitRunCtxErr(ctx context.Context, root string, timeout time.Duration, args ...string) (string, string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	// A non-positive timeout runs ctx without adding a deadline, matching
	// the untimed git invocation used by core.Git.
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	all := make([]string, 0, len(args)+2)
	all = append(all, "-C", root)
	all = append(all, args...)
	cmd := exec.CommandContext(ctx, "git", all...)
	hideWindow(cmd)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(stdout.String())
		}
		if msg == "" {
			msg = err.Error()
		}
		return stdout.String(), stderr.String(), errors.New(msg)
	}
	return stdout.String(), stderr.String(), nil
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

// GitCommitInfo is one entry of the recent commit history.
type GitCommitInfo struct {
	Hash    string   `json:"hash"`
	Author  string   `json:"author"`
	When    string   `json:"when"`
	Subject string   `json:"subject"`
	Parents []string `json:"parents,omitempty"`
	Refs    string   `json:"refs,omitempty"`
}

// GitBranches lists the local branch names and returns the current branch.
func (s *Service) GitBranches() ([]string, string) {
	root := s.projectRoot()
	if root == "" {
		return []string{}, ""
	}
	out, ok := gitRun(root, 5*time.Second, "branch", "--format=%(refname:short)")
	if !ok {
		return []string{}, ""
	}
	branches := []string{}
	for _, l := range strings.Split(out, "\n") {
		l = strings.TrimSpace(l)
		if l != "" {
			branches = append(branches, l)
		}
	}
	cur := ""
	if c, ok := gitRun(root, 5*time.Second, "rev-parse", "--abbrev-ref", "HEAD"); ok {
		cur = strings.TrimSpace(c)
	}
	return branches, cur
}

// GitCheckout switches to an existing local branch.
func (s *Service) GitCheckout(name string) error {
	root := s.projectRoot()
	if root == "" {
		return errors.New("没有打开的项目")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("请输入分支名")
	}
	_, _, err := gitRunErr(root, 30*time.Second, "checkout", name)
	s.invalidateCaches()
	return err
}

// GitCreateBranch creates and checks out a new branch.
func (s *Service) GitCreateBranch(name string) error {
	root := s.projectRoot()
	if root == "" {
		return errors.New("没有打开的项目")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("请输入分支名")
	}
	_, _, err := gitRunErr(root, 30*time.Second, "checkout", "-b", name)
	s.invalidateCaches()
	return err
}

// GitSwitchBranch switches to the named local branch and returns git's
// output on success.
func (s *Service) GitSwitchBranch(name string) (string, error) {
	root := s.projectRoot()
	if root == "" {
		return "", errors.New("没有打开的项目")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("请输入分支名")
	}
	if strings.HasPrefix(name, "-") || strings.ContainsAny(name, " \t\r\n") {
		return "", errors.New("分支名无效")
	}
	out, _, err := gitRunErr(root, 30*time.Second, "checkout", name)
	s.invalidateCaches()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// GitDiff returns the diff of rel against HEAD, including staged and
// unstaged changes. Untracked files are rendered as a new-file diff.
func (s *Service) GitDiff(rel string) (string, bool) {
	root := s.projectRoot()
	if root == "" {
		return "", false
	}
	rel, abs, err := resolveGitPath(root, rel)
	if err != nil {
		return "", false
	}
	if _, _, err := gitRunErr(root, 5*time.Second, "ls-files", "--error-unmatch", "--", rel); err != nil {
		data, err := os.ReadFile(abs)
		if err != nil {
			return "", false
		}
		return newFileDiff(rel, string(data)), true
	}
	if out, _, err := gitRunErr(root, 30*time.Second, "diff", "HEAD", "--", rel); err == nil {
		return out, true
	}
	// A repository without commits has no HEAD: fall back to the index or
	// the working tree.
	if out, _, err := gitRunErr(root, 30*time.Second, "diff", "--cached", "--", rel); err == nil {
		return out, true
	}
	if out, _, err := gitRunErr(root, 30*time.Second, "diff", "--", rel); err == nil {
		return out, true
	}
	return "", false
}

// newFileDiff renders text as a unified diff from /dev/null.
func newFileDiff(rel, text string) string {
	text = strings.TrimSuffix(text, "\n")
	lines := strings.Split(text, "\n")
	var b strings.Builder
	b.WriteString("--- /dev/null\n+++ b/" + rel + "\n")
	b.WriteString("@@ -0,0 +1," + strconv.Itoa(len(lines)) + " @@\n")
	for _, line := range lines {
		b.WriteString("+" + line + "\n")
	}
	return b.String()
}

// GitLog returns the most recent commits (newest first).
func (s *Service) GitLog(limit int) []GitCommitInfo {
	root := s.projectRoot()
	if root == "" {
		return []GitCommitInfo{}
	}
	if limit <= 0 {
		limit = 20
	}
	out, ok := gitRun(root, 5*time.Second, "log", "-n", strconv.Itoa(limit), "--decorate=short",
		"--format=%h%x1f%p%x1f%an%x1f%ar%x1f%s%x1f%D")
	if !ok {
		return []GitCommitInfo{}
	}
	res := []GitCommitInfo{}
	for _, l := range strings.Split(out, "\n") {
		l = strings.TrimRight(l, "\r")
		if strings.TrimSpace(l) == "" {
			continue
		}
		p := strings.SplitN(l, "\x1f", 6)
		if len(p) < 4 {
			continue
		}
		c := GitCommitInfo{Hash: p[0], Author: p[2], When: p[3]}
		if len(p) > 4 {
			c.Subject = p[4]
		}
		if p[1] != "" {
			c.Parents = strings.Fields(p[1])
		}
		if len(p) > 5 {
			c.Refs = strings.TrimSpace(p[5])
		}
		res = append(res, c)
	}
	return res
}

// GitDiffFor returns the staged or working-tree diff of rel.
func (s *Service) GitDiffFor(rel string, staged bool) (string, bool) {
	root := s.projectRoot()
	if root == "" {
		return "", false
	}
	rel, abs, err := resolveGitPath(root, rel)
	if err != nil {
		return "", false
	}
	if staged {
		out, _, err := gitRunErr(root, 30*time.Second, "diff", "--cached", "--no-color", "--unified=3", "--", rel)
		if err != nil || out == "" {
			return "", false
		}
		return out, true
	}
	if _, _, err := gitRunErr(root, 5*time.Second, "ls-files", "--error-unmatch", "--", rel); err != nil {
		data, err := os.ReadFile(abs)
		if err != nil {
			return "", false
		}
		return newFileDiff(rel, string(data)), true
	}
	out, _, err := gitRunErr(root, 30*time.Second, "diff", "--no-color", "--unified=3", "--", rel)
	if err != nil || out == "" {
		return "", false
	}
	return out, true
}

// GitApplyHunk stages or unstages one hunk of rel. hunkText is a single
// unified-diff hunk starting at "@@" as rendered by GitDiffFor.
func (s *Service) GitApplyHunk(rel, hunkText string, staged bool) error {
	root := s.projectRoot()
	if root == "" {
		return errors.New("no project is open")
	}
	rel, _, err := resolveGitPath(root, rel)
	if err != nil {
		return err
	}
	hunkText = strings.ReplaceAll(hunkText, "\r\n", "\n")
	if !strings.HasPrefix(hunkText, "@@") {
		return errors.New("无效的 hunk")
	}
	if !strings.HasSuffix(hunkText, "\n") {
		hunkText += "\n"
	}
	if !staged {
		// Untracked files have no unstaged diff to patch: stage the whole file.
		if _, _, err := gitRunErr(root, 5*time.Second, "ls-files", "--error-unmatch", "--", rel); err != nil {
			return s.GitStage(rel)
		}
	}
	args := []string{"diff", "--no-color", "--unified=3", "--", rel}
	if staged {
		args = []string{"diff", "--cached", "--no-color", "--unified=3", "--", rel}
	}
	diffText, _, err := gitRunErr(root, 30*time.Second, args...)
	if err != nil {
		return err
	}
	header := diffFileHeader(diffText)
	if header == "" {
		return errors.New("找不到该变更")
	}
	patch := header + hunkText
	applyArgs := []string{"apply", "--cached", "--recount", "--whitespace=nowarn"}
	if staged {
		applyArgs = append(applyArgs, "--reverse")
	}
	applyArgs = append(applyArgs, "-")
	_, stderr, err := gitRunStdin(root, patch, applyArgs...)
	if err != nil {
		if strings.TrimSpace(stderr) != "" {
			return errors.New(strings.TrimSpace(stderr))
		}
		return err
	}
	s.invalidateGitStatusCaches()
	return nil
}

// diffFileHeader returns the file-level header lines of a unified diff
// (everything before the first hunk).
func diffFileHeader(diffText string) string {
	var b strings.Builder
	found := false
	for _, line := range strings.SplitAfter(diffText, "\n") {
		if strings.HasPrefix(line, "@@") {
			found = true
			break
		}
		if line != "" {
			b.WriteString(line)
		}
	}
	if !found {
		return ""
	}
	return b.String()
}

// gitRunStdin runs git in root with stdin and returns stdout, stderr, error.
func gitRunStdin(root, stdin string, args ...string) (string, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	all := make([]string, 0, len(args)+2)
	all = append(all, "-C", root)
	all = append(all, args...)
	cmd := exec.CommandContext(ctx, "git", all...)
	hideWindow(cmd)
	cmd.Stdin = strings.NewReader(stdin)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(stdout.String())
		}
		if msg == "" {
			msg = err.Error()
		}
		return stdout.String(), stderr.String(), errors.New(msg)
	}
	return stdout.String(), stderr.String(), nil
}

// BlameLine is one annotated line returned by GitBlame.
// Time is the author timestamp in Unix seconds.
type BlameLine struct {
	Line    int    `json:"line"`
	Hash    string `json:"hash"`
	Author  string `json:"author"`
	Time    int64  `json:"time"`
	Summary string `json:"summary"`
	Text    string `json:"text"`
}

// GitBlame annotates lines of rel with their last commit.
func (s *Service) GitBlame(rel string) []BlameLine {
	root := s.projectRoot()
	if root == "" {
		return []BlameLine{}
	}
	rel, _, err := resolveGitPath(root, rel)
	if err != nil {
		return []BlameLine{}
	}
	out, _, err := gitRunErr(root, 30*time.Second, "blame", "--line-porcelain", "--", rel)
	if err != nil {
		return []BlameLine{}
	}
	res := []BlameLine{}
	cur := BlameLine{}
	for _, raw := range strings.Split(out, "\n") {
		raw = strings.TrimSuffix(raw, "\r")
		if strings.HasPrefix(raw, "\t") {
			cur.Text = raw[1:]
			res = append(res, cur)
			cur = BlameLine{}
			continue
		}
		if raw == "" {
			continue
		}
		fields := strings.Fields(raw)
		hash := ""
		if len(fields) > 0 {
			hash = strings.TrimPrefix(fields[0], "^")
		}
		if len(fields) >= 3 && len(hash) >= 7 && isHexString(hash) {
			n, _ := strconv.Atoi(fields[2])
			cur.Line = n
			cur.Hash = hash
			if len(cur.Hash) > 8 {
				cur.Hash = cur.Hash[:8]
			}
			continue
		}
		if i := strings.IndexByte(raw, ' '); i > 0 {
			switch raw[:i] {
			case "author":
				cur.Author = strings.TrimSpace(raw[i+1:])
			case "author-time":
				cur.Time, _ = strconv.ParseInt(strings.TrimSpace(raw[i+1:]), 10, 64)
			case "summary":
				cur.Summary = strings.TrimSpace(raw[i+1:])
			}
		}
	}
	return res
}

func isHexString(v string) bool {
	for _, c := range v {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
			return false
		}
	}
	return v != ""
}
