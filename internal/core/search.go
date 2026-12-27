package core

import (
	"bytes"
	"context"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
)

const (
	searchMaxFileSize = 2 << 20
	maxSearchWorkers  = 8
)

// Hit is one full-text search match.
//
// Path is the absolute file path, Rel is the path relative to the search
// root (slash separated). Line and Col are 1-based; MatchStart and
// MatchEnd are byte offsets of the match inside Text (the line, without
// its trailing newline), End exclusive.
type Hit struct {
	Path       string
	Rel        string
	Line       int
	Col        int
	Text       string
	MatchStart int
	MatchEnd   int
}

// Search walks root and returns matches of query in text files.
//
// It skips directories named .git, node_modules, .idea, .direnv and dist, files
// larger than 2 MiB and binary files (a NUL byte in the first 8 KiB).
// With caseSensitive false the match is case-insensitive. max limits the
// number of hits; max <= 0 means unlimited. Results are sorted by path,
// line and column.
func Search(root, query string, caseSensitive bool, max int) []Hit {
	return SearchWith(root, query, SearchOptions{CaseSensitive: caseSensitive}, max)
}

// SearchOptions tunes SearchWith.
type SearchOptions struct {
	CaseSensitive bool
	WholeWord     bool
	Regex         bool
}

// SearchWith is Search with regular-expression and whole-word options.
func SearchWith(root, query string, opts SearchOptions, max int) []Hit {
	return SearchContext(context.Background(), root, query, opts, max)
}

// SearchContext searches files concurrently while applying the hit limit in
// directory walk order. Canceled searches discard partial results.
func SearchContext(ctx context.Context, root, query string, opts SearchOptions, limit int) []Hit {
	if ctx.Err() != nil {
		return nil
	}
	m := newSearchMatcher(query, opts)
	if m == nil {
		return nil
	}
	workers := min(runtime.GOMAXPROCS(0)*2, maxSearchWorkers)
	return searchParallel(ctx, root, m, limit, workers)
}

func walkSearchFiles(ctx context.Context, root string, visit func(string) error) {
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return fs.SkipAll
		}
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if path != root {
				switch d.Name() {
				case ".git", ".idea", ".direnv", "node_modules", "dist":
					return fs.SkipDir
				}
			}
			return nil
		}
		// Opening a FIFO can block a worker indefinitely.
		if d.Type()&fs.ModeSymlink != 0 {
			target, err := os.Stat(path)
			if err != nil || !target.Mode().IsRegular() {
				return nil
			}
		} else if !d.Type().IsRegular() {
			return nil
		}
		return visit(path)
	})
}

// Each worker reuses its own read buffer. Hits must own their text before
// the next file overwrites it.
func (m *searchMatcher) fileHits(buf *bytes.Buffer, path, root string, limit int) []Hit {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	// Most sources fit in the first read. Check binary signatures and
	// oversized files before growing a worker buffer for the remainder.
	const probe = 8192
	buf.Reset()
	n, err := buf.ReadFrom(io.LimitReader(f, probe))
	if err != nil || bytes.IndexByte(buf.Bytes(), 0) >= 0 {
		return nil
	}
	if n == probe {
		st, err := f.Stat()
		if err != nil || st.Size() > searchMaxFileSize {
			return nil
		}
		_, err = buf.ReadFrom(io.LimitReader(f, searchMaxFileSize-probe+1))
		if err != nil || buf.Len() > searchMaxFileSize {
			return nil
		}
	}
	data := buf.Bytes()
	return m.matches(path, root, data, limit)
}

type searchJob struct {
	index int
	path  string
}

type searchResult struct {
	index int
	hits  []Hit
}

func searchParallel(parent context.Context, root string, m *searchMatcher, max, workers int) []Hit {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()

	jobs := make(chan searchJob, workers*2)
	results := make(chan searchResult, workers*2)
	// slots bounds jobs in flight so a slow early file cannot let later
	// results pile up in the reorder buffer without limit.
	slots := make(chan struct{}, workers*4)

	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		Go("orbit: search worker", func() {
			defer wg.Done()
			var buf bytes.Buffer
			for job := range jobs {
				if ctx.Err() != nil {
					return
				}
				res := searchResult{
					index: job.index,
					hits:  m.fileHits(&buf, job.path, root, max),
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
		walkSearchFiles(ctx, root, func(path string) error {
			job := searchJob{index: index, path: path}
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

	var hits []Hit
	next := 0
	pending := make(map[int][]Hit)
collect:
	for res := range results {
		pending[res.index] = res.hits
		for {
			batch, ok := pending[next]
			if !ok {
				break
			}
			delete(pending, next)
			next++
			<-slots
			if max > 0 && len(batch) >= max-len(hits) {
				hits = append(hits, batch[:max-len(hits)]...)
				cancel()
				break collect
			}
			hits = append(hits, batch...)
		}
	}
	if parent.Err() != nil {
		return nil
	}
	sortSearchHits(hits)
	return hits
}

func sortSearchHits(hits []Hit) {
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
