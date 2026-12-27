package core

import (
	"bytes"
	"regexp"
	"sync"
	"unicode/utf8"
)

const searchRegexCacheMax = 64

// searchRegexCache keeps recently compiled query patterns so repeated
// searches (as the user types) do not recompile the same regexp.
var searchRegexCache struct {
	mu sync.Mutex
	m  map[string]*regexp.Regexp
}

func compileSearchRegex(query string, opts SearchOptions) *regexp.Regexp {
	pattern := query
	if !opts.Regex {
		pattern = regexp.QuoteMeta(query)
	}
	if opts.WholeWord {
		pattern = `\b(?:` + pattern + `)\b`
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
	if searchRegexCache.m == nil || len(searchRegexCache.m) >= searchRegexCacheMax {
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

func newSearchMatcher(query string, opts SearchOptions) *searchMatcher {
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

// matches copies only lines that contain matches. Reuse the same string for
// every hit on a line and count columns incrementally for dense matches.
func (m *searchMatcher) matches(path, root string, data []byte, limit int) []Hit {
	var hits []Hit
	var rel string
	lineNo := 0
	for {
		// Jump directly to the next matching line for literal queries.
		first := -1
		if m.plain {
			first = m.index(data, 0)
			if first < 0 {
				break
			}
			skip := bytes.LastIndexByte(data[:first], '\n') + 1
			lineNo += bytes.Count(data[:skip], []byte{'\n'})
			data = data[skip:]
			first -= skip
		}
		line, rest, more := bytes.Cut(data, []byte{'\n'})
		line = bytes.TrimSuffix(line, []byte{'\r'})
		lineNo++
		var text string
		prev, col := 0, 1
		add := func(start, end int) bool {
			if rel == "" {
				rel = Rel(root, path)
			}
			if text == "" {
				text = string(line)
			}
			col += utf8.RuneCount(line[prev:start])
			prev = start
			hits = append(hits, Hit{Path: path, Rel: rel, Line: lineNo, Col: col, Text: text, MatchStart: start, MatchEnd: end})
			return limit > 0 && len(hits) >= limit
		}
		if m.plain {
			for pos := first; pos >= 0 && pos+len(m.needle) <= len(line); pos = m.index(line, pos+len(m.needle)) {
				if add(pos, pos+len(m.needle)) {
					return hits
				}
			}
		} else {
			remaining := -1
			if limit > 0 {
				remaining = limit - len(hits)
			}
			for _, loc := range m.re.FindAllIndex(line, remaining) {
				if add(loc[0], loc[1]) {
					return hits
				}
			}
		}
		if !more {
			break
		}
		data = rest
	}
	return hits
}

func (m *searchMatcher) index(data []byte, start int) int {
	if m.foldASCII {
		return indexFoldASCII(data, m.needle, start)
	}
	if i := bytes.Index(data[start:], m.needle); i >= 0 {
		return start + i
	}
	return -1
}
