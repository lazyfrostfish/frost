package orbit

import (
	"context"

	"orbit/internal/core"
)

// Search runs a full-text search in the open project.
func (s *Service) Search(query string, caseSensitive bool) []SearchHit {
	return s.SearchWith(query, SearchOptions{CaseSensitive: caseSensitive})
}

// SearchOptions mirrors core.SearchOptions over the wire.
type SearchOptions struct {
	CaseSensitive bool `json:"caseSensitive"`
	WholeWord     bool `json:"wholeWord"`
	Regex         bool `json:"regex"`
}

// SearchWith runs a project-wide text search with regex / whole-word options.
func (s *Service) SearchWith(query string, opts SearchOptions) []SearchHit {
	return s.SearchContext(context.Background(), query, opts, 500)
}

// SearchContext stops scanning when the caller cancels a superseded query.
func (s *Service) SearchContext(ctx context.Context, query string, opts SearchOptions, limit int) []SearchHit {
	root := s.projectRoot()
	if root == "" {
		return []SearchHit{}
	}
	hits := core.SearchContext(ctx, root, query, core.SearchOptions(opts), limit)
	out := make([]SearchHit, 0, len(hits))
	for _, h := range hits {
		out = append(out, SearchHit{
			Path: h.Path, Rel: h.Rel, Line: h.Line, Col: h.Col,
			Text: h.Text, MatchStart: h.MatchStart, MatchEnd: h.MatchEnd,
		})
	}
	return out
}
