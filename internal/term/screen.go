// Package term is Orbit's terminal emulator: an ANSI/VT screen model plus a
// native mygo widget that renders the grid and feeds keys to a ConPTY. It
// covers the subset of VT/ANSI that shells and CLI tools actually emit:
// SGR colors (16/256/RGB), cursor movement, erasing, scrolling and the
// alternate screen.
package term

import (
	"strings"
	"sync"
)

// Cell is one character cell of the screen grid.
type Cell struct {
	R                                rune
	FG, BG                           color // color carries its mode (default / palette / rgb)
	Bold, Italic, Under, Strike, Inv bool
	Width                            int // 1, or 2 for wide runes; 0 marks a wide-rune spacer
}

// color is a color state: default, palette index or direct RGB.
type color struct {
	mode BGMode
	v    uint32
}

var defaultColor = color{}

// BGMode says how a color value is interpreted.
type BGMode uint8

const (
	ModeDefault BGMode = iota
	ModePal            // v is a palette index 0..255
	ModeRGB            // v is 0xRRGGBB
)

// screen is a grid of cells with a cursor and the current SGR state.
type screen struct {
	mu   sync.Mutex
	cols int
	rows int
	grid []Cell // rows*cols, row-major

	cx, cy         int
	savedX, savedY int

	fg, bg                           color
	bold, italic, under, strike, inv bool

	alt          bool
	altGrid      []Cell
	altCX, altCY int

	scrollTop, scrollBot int

	epoch uint64 // bumped on paint-worthy changes
}

func newScreen(cols, rows int) *screen {
	s := &screen{cols: cols, rows: rows}
	s.resetMain()
	s.scrollTop, s.scrollBot = 0, rows-1
	return s
}

func (s *screen) resetMain() {
	s.grid = blankGrid(s.cols, s.rows)
}

func blankGrid(cols, rows int) []Cell {
	g := make([]Cell, cols*rows)
	for i := range g {
		g[i].Width = 1
	}
	return g
}

// Resize grows or shrinks the grid, keeping content where it fits.
func (s *screen) Resize(cols, rows int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.resizeLocked(cols, rows)
}

func (s *screen) resizeLocked(cols, rows int) {
	if cols < 2 {
		cols = 2
	}
	if rows < 2 {
		rows = 2
	}
	if cols == s.cols && rows == s.rows {
		return
	}
	g := blankGrid(cols, rows)
	for y := 0; y < min(rows, s.rows); y++ {
		n := min(cols, s.cols)
		copy(g[y*cols:y*cols+n], s.grid[y*s.cols:y*s.cols+n])
	}
	s.grid = g
	s.cols, s.rows = cols, rows
	s.scrollTop, s.scrollBot = 0, rows-1
	if s.cx >= cols {
		s.cx = cols - 1
	}
	if s.cy >= rows {
		s.cy = rows - 1
	}
	s.epoch++
}

// Epoch returns a paint generation counter; the widget repaints when it changes.
func (s *screen) Epoch() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.epoch
}

// Size returns the current columns and rows.
func (s *screen) Size() (int, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cols, s.rows
}

// put writes one rune at the cursor with the active SGR state.
func (s *screen) put(r rune, width int) {
	if s.cy >= s.rows {
		s.cy = s.rows - 1
	}
	if s.cx >= s.cols {
		s.cx = s.cols - 1
	}
	c := Cell{R: r, Width: width, FG: s.fg, BG: s.bg,
		Bold: s.bold, Italic: s.italic, Under: s.under, Strike: s.strike, Inv: s.inv}
	i := s.cy*s.cols + s.cx
	s.grid[i] = c
	if width == 2 && s.cx+1 < s.cols {
		s.grid[i+1] = Cell{Width: 0}
	}
	s.cx += width
}

// lineText extracts one visible row as a string.
func (s *screen) lineText(y int) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lineTextLocked(y)
}

func (s *screen) lineTextLocked(y int) string {
	var b strings.Builder
	for x := 0; x < s.cols; x++ {
		c := s.grid[y*s.cols+x]
		if c.Width == 0 {
			continue
		}
		if c.R == 0 {
			b.WriteRune(' ')
		} else {
			b.WriteRune(c.R)
		}
	}
	return strings.TrimRight(b.String(), " ")
}

// Text returns the visible screen as plain text.
func (s *screen) Text() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	lines := make([]string, s.rows)
	for y := 0; y < s.rows; y++ {
		lines[y] = s.lineTextLocked(y)
	}
	return strings.Join(lines, "\n")
}
