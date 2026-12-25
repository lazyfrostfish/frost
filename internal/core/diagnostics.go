package core

import (
	"context"
	"go/parser"
	"go/scanner"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Issue is one diagnostic shown in the Problems panel.
//
// Start and End are byte offsets into the source file (End is exclusive);
// Line and Col are 1-based. Severity is "error", "warning" or "info".
type Issue struct {
	Path     string
	Line     int
	Col      int
	Start    int
	End      int
	Message  string
	Severity string
}

// GoDiagnostics parses src as Go source with go/parser (parser.AllErrors)
// and turns every syntax error into an Issue with Severity "error".
// It returns nil for valid source.
func GoDiagnostics(path string, src []byte) []Issue {
	fset := token.NewFileSet()
	_, err := parser.ParseFile(fset, path, src, parser.AllErrors)
	if err == nil {
		return nil
	}

	var out []Issue
	if list, ok := err.(scanner.ErrorList); ok {
		for _, e := range list {
			if e == nil {
				continue
			}
			line, col := e.Pos.Line, e.Pos.Column
			if line < 1 {
				line = 1
			}
			if col < 1 {
				col = 1
			}
			start, end := issueSpan(src, e.Pos.Offset)
			out = append(out, Issue{
				Path:     path,
				Line:     line,
				Col:      col,
				Start:    start,
				End:      end,
				Message:  e.Msg,
				Severity: "error",
			})
		}
		return out
	}

	if err != nil {
		out = append(out, Issue{
			Path:     path,
			Line:     1,
			Col:      1,
			Start:    0,
			End:      0,
			Message:  err.Error(),
			Severity: "error",
		})
	}
	return out
}

// issueSpan widens the zero-width parser error position at offset into a
// small [start, end) byte range suitable for an editor squiggle.
func issueSpan(src []byte, offset int) (int, int) {
	if offset < 0 {
		offset = 0
	}
	if offset > len(src) {
		offset = len(src)
	}
	end := offset + 1
	if end > len(src) {
		end = len(src)
	}
	for end < len(src) && isWordByte(src[end]) {
		end++
	}
	return offset, end
}

func isWordByte(b byte) bool {
	return b == '_' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= 0x80
}

var (
	vetWithCol = regexp.MustCompile(`^(.+?\.go):(\d+):(\d+):\s*(.*)$`)
	vetNoCol   = regexp.MustCompile(`^(.+?\.go):(\d+):\s*(.*)$`)
)

// Vet runs `go vet ./...` in dir and returns its findings as Issues with
// Severity "warning". Output lines that are not file:line:col: message
// diagnostics (package headers, build errors, ...) are ignored.
func Vet(ctx context.Context, dir string) []Issue {
	if ctx == nil {
		ctx = context.Background()
	}
	cmd := exec.CommandContext(ctx, "go", "vet", "./...")
	cmd.Dir = dir
	hideWindow(cmd)
	out, _ := cmd.CombinedOutput()
	return parseVetOutput(dir, out)
}

func parseVetOutput(dir string, out []byte) []Issue {
	var issues []Issue
	for _, raw := range strings.Split(string(out), "\n") {
		line := strings.TrimSpace(strings.TrimRight(raw, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "vet: ")

		var file, msg string
		var lineNo, colNo int

		if m := vetWithCol.FindStringSubmatch(line); m != nil {
			file = m[1]
			lineNo, _ = strconv.Atoi(m[2])
			colNo, _ = strconv.Atoi(m[3])
			msg = strings.TrimSpace(m[4])
		} else if m := vetNoCol.FindStringSubmatch(line); m != nil {
			file = m[1]
			lineNo, _ = strconv.Atoi(m[2])
			colNo = 1
			msg = strings.TrimSpace(m[3])
		} else {
			continue
		}
		if lineNo < 1 {
			lineNo = 1
		}
		if colNo < 1 {
			colNo = 1
		}
		if !filepath.IsAbs(file) {
			file = filepath.Join(dir, file)
		}
		file = filepath.Clean(file)
		issues = append(issues, Issue{
			Path:     file,
			Line:     lineNo,
			Col:      colNo,
			Message:  msg,
			Severity: "warning",
		})
	}
	return issues
}

// Todo is one TODO/FIXME/HACK marker found by TodoScanner.
// Kind is the normalized uppercase keyword; Text is the remainder of the
// line after the keyword (trimmed, without a leading colon).
type Todo struct {
	Path string
	Rel  string
	Line int
	Col  int
	Kind string
	Text string
}

var todoRe = regexp.MustCompile(`(?i)\b(TODO|FIXME|HACK)\b`)

const maxTodos = 500

// TodoScanner walks root and returns TODO/FIXME/HACK markers found in
// .go, .md and .ts files, in deterministic path/line order. At most 500
// markers are returned.
func TodoScanner(root string) []Todo {
	var out []Todo
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			if path != root && skipTreeEntry(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if len(out) >= maxTodos {
			return fs.SkipAll
		}
		switch strings.ToLower(filepath.Ext(d.Name())) {
		case ".go", ".md", ".ts":
		default:
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		rel := Rel(root, path)
		lines := strings.Split(string(data), "\n")
		for i, line := range lines {
			line = strings.TrimSuffix(line, "\r")
			for _, m := range todoRe.FindAllStringSubmatchIndex(line, -1) {
				if len(out) >= maxTodos {
					return fs.SkipAll
				}
				kind := strings.ToUpper(line[m[2]:m[3]])
				rest := strings.TrimSpace(line[m[3]:])
				rest = strings.TrimSpace(strings.TrimLeft(rest, ":：-"))
				out = append(out, Todo{
					Path: path,
					Rel:  rel,
					Line: i + 1,
					Col:  utf8.RuneCountInString(line[:m[0]]) + 1,
					Kind: kind,
					Text: rest,
				})
			}
		}
		return nil
	})
	return out
}
