package orbit

import (
	"bytes"
	"context"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"

	"orbit/internal/core"
)

const (
	searchMaxFileSize   = 2 << 20
	searchRegexCacheMax = 64
	maxSearchWorkers    = 8
)

// searchSkipDirs are directory names Search never descends into, matching
// core.SearchWith.
var searchSkipDirs = map[string]bool{
	".git":         true,
	"node_modules": true,
	".idea":        true,
	"dist":         true,
}

// searchRegexCache keeps recently compiled query patterns so repeated
// searches (as the user types) do not recompile the same regexp.
var searchRegexCache struct {
	mu sync.Mutex
	m  map[string]*regexp.Regexp
}

func compileSearchRegex(query string, opts core.SearchOptions) *regexp.Regexp {
	pattern := regexp.QuoteMeta(query)
	if opts.Regex {
		pattern = query
	}
	if opts.WholeWord {
		// Matches core.SearchWith's pattern byte-for-byte.
		pattern = "\b(?:" + pattern + ")\b"
	}
	if !opts.CaseSensitive {
		pattern = "(?i)" + pattern
	}

	searchRegexCache.mu.Lock()
	if re, ok := searchRegexCache.m[pattern]; ok {
		searchRegexCache.mu.Unlock()
		return re
	}
	searchRegexCache.mu.Unlock()

	re, err := regexp.Compile(pattern)
	if err != nil {
		re = nil
	}

	searchRegexCache.mu.Lock()
	if len(searchRegexCache.m) >= searchRegexCacheMax {
		searchRegexCache.m = make(map[string]*regexp.Regexp)
	}
	if searchRegexCache.m == nil {
		searchRegexCache.m = make(map[string]*regexp.Regexp)
	}
	searchRegexCache.m[pattern] = re
	searchRegexCache.mu.Unlock()
	return re
}

// searchMatcher selects between the regexp matcher and a plain byte matcher.
// Plain queries (no regex, no whole-word) skip regexp on every line.
type searchMatcher struct {
	re        *regexp.Regexp
	plain     bool
	needle    []byte
	foldASCII bool
}

func isASCIIQuery(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

func newSearchMatcher(query string, opts core.SearchOptions) *searchMatcher {
	if query == "" {
		return nil
	}
	if !opts.Regex && !opts.WholeWord {
		if opts.CaseSensitive || isASCIIQuery(query) {
			needle := []byte(query)
			if !opts.CaseSensitive {
				for i, b := range needle {
					if b >= 'A' && b <= 'Z' {
						needle[i] = b + ('a' - 'A')
					}
				}
			}
			return &searchMatcher{plain: true, needle: needle, foldASCII: !opts.CaseSensitive}
		}
	}
	re := compileSearchRegex(query, opts)
	if re == nil {
		return nil
	}
	return &searchMatcher{re: re}
}

// searchProject mirrors core.SearchWith's matching, skipping, ordering and
// max-hit cutoff, but reads and matches files with a bounded worker pool.
func searchProject(root, query string, opts core.SearchOptions, max int) []core.Hit {
	m := newSearchMatcher(query, opts)
	if m == nil {
		return nil
	}
	relRoot := absRoot(root)
	workers := runtime.GOMAXPROCS(0) * 2
	if workers < 1 {
		workers = 1
	}
	if workers > maxSearchWorkers {
		workers = maxSearchWorkers
	}
	if workers == 1 {
		return searchProjectSequentialM(root, relRoot, m, max)
	}
	return searchProjectParallelM(root, relRoot, m, max, workers)
}

func searchProjectSequential(root, relRoot string, re *regexp.Regexp, max int) []core.Hit {
	return searchProjectSequentialM(root, relRoot, &searchMatcher{re: re}, max)
}

func searchProjectSequentialM(root, relRoot string, m *searchMatcher, max int) []core.Hit {
	var hits []core.Hit
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			if path != root && searchSkipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		limit := 0
		if max > 0 {
			limit = max - len(hits)
			if limit <= 0 {
				return fs.SkipAll
			}
		}
		hits = append(hits, searchFileHits(path, relRoot, m, limit)...)
		if max > 0 && len(hits) >= max {
			return fs.SkipAll
		}
		return nil
	})
	sortSearchHits(hits)
	return hits
}

type searchJob struct {
	index int
	path  string
	entry fs.DirEntry
}

type searchResult struct {
	index int
	hits  []core.Hit
}

func searchProjectParallel(root, relRoot string, re *regexp.Regexp, max, workers int) []core.Hit {
	return searchProjectParallelM(root, relRoot, &searchMatcher{re: re}, max, workers)
}

func searchProjectParallelM(root, relRoot string, m *searchMatcher, max, workers int) []core.Hit {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	jobs := make(chan searchJob, workers*2)
	results := make(chan searchResult, workers*2)
	// slots bounds jobs in flight so a slow early file cannot let later
	// results pile up in the reorder buffer without limit.
	slots := make(chan struct{}, workers*4)

	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		core.Go("orbit: search worker", func() {
			defer wg.Done()
			for job := range jobs {
				res := searchResult{
					index: job.index,
					hits:  searchFileHits(job.path, relRoot, m, max),
				}
				select {
				case results <- res:
				case <-ctx.Done():
					return
				}
			}
		})
	}
	go func() {
		wg.Wait()
		close(results)
	}()

	go func() {
		defer close(jobs)
		index := 0
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				if d != nil && d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if d.IsDir() {
				if path != root && searchSkipDirs[d.Name()] {
					return filepath.SkipDir
				}
				return nil
			}
			job := searchJob{index: index, path: path, entry: d}
			index++
			select {
			case slots <- struct{}{}:
			case <-ctx.Done():
				return fs.SkipAll
			}
			select {
			case jobs <- job:
				return nil
			case <-ctx.Done():
				return fs.SkipAll
			}
		})
	}()

	var hits []core.Hit
	next := 0
	pending := make(map[int]searchResult)
	stopped := false
	appendResult := func(res searchResult) bool {
		for _, h := range res.hits {
			hits = append(hits, h)
			if max > 0 && len(hits) >= max {
				return true
			}
		}
		return false
	}
	consume := func(res searchResult) bool {
		stop := appendResult(res)
		next++
		select {
		case <-slots:
		default:
		}
		return stop
	}
	for res := range results {
		if res.index != next {
			pending[res.index] = res
			continue
		}
		if consume(res) {
			stopped = true
			break
		}
		for {
			nxt, ok := pending[next]
			if !ok {
				break
			}
			delete(pending, next)
			if consume(nxt) {
				stopped = true
				break
			}
		}
		if stopped {
			break
		}
	}
	if stopped {
		cancel()
	}
	sortSearchHits(hits)
	return hits
}

// indexFoldASCII finds needle (already lowercased ASCII) in line[start:],
// matching ASCII letters case-insensitively while preserving byte offsets.
func indexFoldASCII(line, needle []byte, start int) int {
	n := len(needle)
	if n == 0 {
		return -1
	}
	first := needle[0]
	for i := start; i+n <= len(line); i++ {
		b := line[i]
		if b >= 'A' && b <= 'Z' {
			b += 'a' - 'A'
		}
		if b != first {
			continue
		}
		ok := true
		for j := 1; j < n; j++ {
			c := line[i+j]
			if c >= 'A' && c <= 'Z' {
				c += 'a' - 'A'
			}
			if c != needle[j] {
				ok = false
				break
			}
		}
		if ok {
			return i
		}
	}
	return -1
}

// searchFileHits reads one file and returns its matches in line/column
// order. A positive limit caps the hits returned for this file.
func searchFileHits(path string, relRoot string, m *searchMatcher, limit int) []core.Hit {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	// Read at most the search size cap plus one byte; this doubles as the
	// size check without an extra Stat call on every file.
	data, err := io.ReadAll(io.LimitReader(f, searchMaxFileSize+1))
	if err != nil || len(data) > searchMaxFileSize || isBinary(data) {
		return nil
	}
	if m.plain {
		return searchPlainFileHits(path, relRoot, data, m, limit)
	}
	rel := relTo(relRoot, path)
	lines := strings.Split(string(data), "\n")
	var hits []core.Hit
	for i, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		for _, loc := range m.re.FindAllStringIndex(line, -1) {
			hits = append(hits, core.Hit{
				Path:       path,
				Rel:        rel,
				Line:       i + 1,
				Col:        utf8.RuneCountInString(line[:loc[0]]) + 1,
				Text:       line,
				MatchStart: loc[0],
				MatchEnd:   loc[1],
			})
			if limit > 0 && len(hits) >= limit {
				return hits
			}
		}
	}
	return hits
}

// searchPlainFileHits matches a plain query directly on the raw file bytes,
// skipping lines (and per-line allocations) entirely for files that do not
// contain the needle. This is the hot path for ordinary project searches.
func searchPlainFileHits(path, relRoot string, data []byte, m *searchMatcher, limit int) []core.Hit {
	if m.foldASCII {
		if indexFoldASCII(data, m.needle, 0) < 0 {
			return nil
		}
	} else if bytes.Index(data, m.needle) < 0 {
		return nil
	}
	rel := ""
	var hits []core.Hit
	lineNo := 1
	for start := 0; start <= len(data); {
		off := bytes.IndexByte(data[start:], '\n')
		end := len(data)
		if off >= 0 {
			end = start + off
		}
		lineBytes := data[start:end]
		if len(lineBytes) > 0 && lineBytes[len(lineBytes)-1] == '\r' {
			lineBytes = lineBytes[:len(lineBytes)-1]
		}
		for from := 0; from <= len(lineBytes); {
			loc := -1
			if m.foldASCII {
				loc = indexFoldASCII(lineBytes, m.needle, from)
			} else if j := bytes.Index(lineBytes[from:], m.needle); j >= 0 {
				loc = from + j
			}
			if loc < 0 {
				break
			}
			if rel == "" {
				rel = relTo(relRoot, path)
			}
			endPos := loc + len(m.needle)
			hits = append(hits, core.Hit{
				Path:       path,
				Rel:        rel,
				Line:       lineNo,
				Col:        utf8.RuneCount(lineBytes[:loc]) + 1,
				Text:       string(lineBytes),
				MatchStart: loc,
				MatchEnd:   endPos,
			})
			if limit > 0 && len(hits) >= limit {
				return hits
			}
			if endPos <= loc {
				break
			}
			from = endPos
		}
		if off < 0 {
			break
		}
		start = end + 1
		lineNo++
	}
	return hits
}

func sortSearchHits(hits []core.Hit) {
	sort.SliceStable(hits, func(i, j int) bool {
		a, b := hits[i], hits[j]
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.MatchStart < b.MatchStart
	})
}
