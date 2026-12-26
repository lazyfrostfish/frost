package orbit

import (
	"os"
	"path/filepath"
	"time"

	"orbit/internal/core"
)

const headFileCacheLimit = 512

type headFileCacheEntry struct {
	text string
	ok   bool
}

// resetCachesLocked drops every cached value for a new project root.
// The caller holds s.cacheMu.
func (s *Service) resetCachesLocked(root string) {
	s.cacheRoot = root
	s.cacheGen++
	s.treeCache = nil
	s.treeValid = false
	s.gitStatusCache = core.GitStatus{}
	s.gitStatusValid = false
	s.gitDetailedCache = GitDetailed{}
	s.gitDetailedValid = false
	s.headFiles = nil
}

// invalidateCaches drops everything derived from the project root or its
// working tree. Callers use it for Refresh, OpenProject/CloseProject and
// any file or git mutation.
func (s *Service) invalidateCaches() {
	s.cacheMu.Lock()
	s.cacheGen++
	s.treeCache = nil
	s.treeValid = false
	s.gitStatusCache = core.GitStatus{}
	s.gitStatusValid = false
	s.gitDetailedCache = GitDetailed{}
	s.gitDetailedValid = false
	s.headFiles = nil
	s.cacheMu.Unlock()
}

// invalidateWorkingTreeCaches drops the tree and git status caches after a
// file write without touching cached HEAD blobs (HEAD did not move).
func (s *Service) invalidateWorkingTreeCaches() {
	s.cacheMu.Lock()
	s.cacheGen++
	s.treeCache = nil
	s.treeValid = false
	s.gitStatusCache = core.GitStatus{}
	s.gitStatusValid = false
	s.gitDetailedCache = GitDetailed{}
	s.gitDetailedValid = false
	s.cacheMu.Unlock()
}

// invalidateGitStatusCaches drops working-tree git status after index-only
// operations such as stage/unstage; HEAD blobs stay valid.
func (s *Service) invalidateGitStatusCaches() {
	s.cacheMu.Lock()
	s.cacheGen++
	s.gitStatusCache = core.GitStatus{}
	s.gitStatusValid = false
	s.gitDetailedCache = GitDetailed{}
	s.gitDetailedValid = false
	s.cacheMu.Unlock()
}

// invalidateHeadCaches drops cached HEAD blobs and status after a commit;
// the working tree and its tree cache are unchanged.
func (s *Service) invalidateHeadCaches() {
	s.cacheMu.Lock()
	s.cacheGen++
	s.gitStatusCache = core.GitStatus{}
	s.gitStatusValid = false
	s.gitDetailedCache = GitDetailed{}
	s.gitDetailedValid = false
	s.headFiles = nil
	s.cacheMu.Unlock()
}

// cachedTree returns a fresh copy of the workspace tree for root, scanning
// only when no valid cache entry exists.
func (s *Service) cachedTree(root string) []TreeEntry {
	if root == "" {
		return []TreeEntry{}
	}
	s.cacheMu.Lock()
	if s.cacheRoot != root {
		s.resetCachesLocked(root)
	}
	if s.treeValid {
		out := cloneTreeEntries(s.treeCache)
		s.cacheMu.Unlock()
		return out
	}
	gen := s.cacheGen
	s.cacheMu.Unlock()

	entries := scanTreeEntries(root)

	s.cacheMu.Lock()
	if s.cacheGen == gen && s.cacheRoot == root {
		s.treeCache = entries
		s.treeValid = true
	}
	out := cloneTreeEntries(entries)
	s.cacheMu.Unlock()
	return out
}

func scanTreeEntries(root string) []TreeEntry {
	node, err := core.Scan(root)
	if err != nil || node == nil {
		return []TreeEntry{}
	}
	return toEntries(root, node.Children)
}

func cloneTreeEntries(in []TreeEntry) []TreeEntry {
	if len(in) == 0 {
		return []TreeEntry{}
	}
	out := make([]TreeEntry, len(in))
	for i := range in {
		out[i] = in[i]
		out[i].Children = cloneTreeEntries(in[i].Children)
	}
	return out
}

// cachedGitStatus caches core.Git's branch + changed-path snapshot.
func (s *Service) cachedGitStatus(root string) core.GitStatus {
	if root == "" {
		return core.GitStatus{}
	}
	s.cacheMu.Lock()
	if s.cacheRoot != root {
		s.resetCachesLocked(root)
	}
	if s.gitStatusValid {
		st := cloneGitStatus(s.gitStatusCache)
		s.cacheMu.Unlock()
		return st
	}
	gen := s.cacheGen
	s.cacheMu.Unlock()

	st := gitStatusSnapshot(root)

	s.cacheMu.Lock()
	if s.cacheGen == gen && s.cacheRoot == root {
		s.gitStatusCache = st
		s.gitStatusValid = true
	}
	s.cacheMu.Unlock()
	return cloneGitStatus(st)
}

func cloneGitStatus(st core.GitStatus) core.GitStatus {
	st.Changed = append([]string(nil), st.Changed...)
	return st
}

// cachedGitDetailed caches GitStatusDetailed's staged/unstaged/untracked view.
func (s *Service) cachedGitDetailed(root string) GitDetailed {
	if root == "" {
		return GitDetailed{}
	}
	s.cacheMu.Lock()
	if s.cacheRoot != root {
		s.resetCachesLocked(root)
	}
	if s.gitDetailedValid {
		out := cloneGitDetailed(s.gitDetailedCache)
		s.cacheMu.Unlock()
		return out
	}
	gen := s.cacheGen
	s.cacheMu.Unlock()

	detailed := gitStatusDetailed(root)

	s.cacheMu.Lock()
	if s.cacheGen == gen && s.cacheRoot == root {
		s.gitDetailedCache = detailed
		s.gitDetailedValid = true
	}
	out := cloneGitDetailed(detailed)
	s.cacheMu.Unlock()
	return out
}

func cloneGitDetailed(d GitDetailed) GitDetailed {
	d.Staged = append([]GitFile(nil), d.Staged...)
	d.Unstaged = append([]GitFile(nil), d.Unstaged...)
	d.Untracked = append([]GitFile(nil), d.Untracked...)
	return d
}

// cachedGitHeadFile caches `git show HEAD:<rel>` blobs. HEAD only moves on
// commit/checkout/pull or Refresh, which clear this cache.
func (s *Service) cachedGitHeadFile(root, rel string) (string, bool) {
	key := filepath.ToSlash(rel)
	s.cacheMu.Lock()
	if s.cacheRoot != root {
		s.resetCachesLocked(root)
	}
	if entry, ok := s.headFiles[key]; ok {
		s.cacheMu.Unlock()
		return entry.text, entry.ok
	}
	gen := s.cacheGen
	s.cacheMu.Unlock()

	out, ok := gitRun(root, 5*time.Second, "show", "HEAD:"+key)
	if !ok {
		out = ""
	}

	s.cacheMu.Lock()
	if s.cacheGen == gen && s.cacheRoot == root {
		if s.headFiles == nil || len(s.headFiles) >= headFileCacheLimit {
			s.headFiles = make(map[string]headFileCacheEntry)
		}
		s.headFiles[key] = headFileCacheEntry{text: out, ok: ok}
	}
	s.cacheMu.Unlock()
	return out, ok
}

// relForRoot is core.Rel with the root absolute-path conversion hoisted so
// per-call callers with an already-absolute project root skip one Abs.
func relForRoot(root, path string) string {
	relRoot := root
	if relRoot != "" && !filepath.IsAbs(relRoot) {
		if abs, err := filepath.Abs(relRoot); err == nil {
			relRoot = abs
		}
	}
	return relTo(relRoot, path)
}

// relTo returns path relative to an already-absolute root using forward
// slashes, matching core.Rel's fallback to the absolute path.
func relTo(relRoot, path string) string {
	if filepath.IsAbs(path) && relRoot != "" {
		if r, err := filepath.Rel(relRoot, path); err == nil {
			return filepath.ToSlash(r)
		}
	}
	p := path
	if !filepath.IsAbs(p) {
		if abs, err := filepath.Abs(p); err == nil {
			p = abs
		}
	}
	if relRoot != "" {
		if r, err := filepath.Rel(relRoot, p); err == nil {
			return filepath.ToSlash(r)
		}
	}
	return filepath.ToSlash(filepath.Clean(p))
}

func absRoot(root string) string {
	if root == "" {
		return ""
	}
	if abs, err := filepath.Abs(root); err == nil {
		return abs
	}
	return root
}

// resolveExistingHome avoids an environment lookup on every State call.
func resolveExistingHome() string {
	if home, err := os.UserHomeDir(); err == nil {
		return home
	}
	return ""
}
