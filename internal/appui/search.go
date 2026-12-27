package appui

import (
	"context"
	"strings"

	"orbit/internal/orbit"

	"github.com/egoist/mygo/ui"
)

// textSearch belongs to one search surface. Only the UI thread changes its
// state. A canceled request may already have a callback queued on that thread.
type textSearch struct {
	cancel context.CancelFunc
	hits   *ui.Signal[[]orbit.SearchHit]
}

func newTextSearch() textSearch {
	return textSearch{hits: sliceSignal([]orbit.SearchHit{})}
}

func (s *textSearch) stop() {
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
}

func (s *textSearch) clear() {
	s.stop()
	s.hits.Set(nil)
}

func (s *textSearch) start(svc *orbit.Service, query string, opts orbit.SearchOptions, limit int) {
	s.clear()
	if strings.TrimSpace(query) == "" {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	safeGo("project search", func() {
		hits := svc.SearchContext(ctx, query, opts, limit)
		if ctx.Err() != nil {
			return
		}
		postUI(func() {
			if ctx.Err() == nil {
				s.hits.Set(hits)
			}
		})
	})
}

func (a *App) searchOptions() orbit.SearchOptions {
	return orbit.SearchOptions{
		CaseSensitive: a.searchCase.Peek(),
		WholeWord:     a.searchWord.Peek(),
		Regex:         a.searchRegex.Peek(),
	}
}

func (a *App) search() {
	a.panelSearch.start(a.svc, a.searchQuery.Peek(), a.searchOptions(), 500)
}
