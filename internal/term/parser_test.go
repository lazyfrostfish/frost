package term

import "testing"

// feedString is a helper that pushes text through a fresh screen+parser.
func feedString(cols, rows int, data string) *screen {
	scr := newScreen(cols, rows)
	p := &parser{s: scr}
	p.Feed([]byte(data))
	return scr
}

func TestPlainText(t *testing.T) {
	s := feedString(40, 10, "hello world")
	if got := s.lineText(0); got != "hello world" {
		t.Fatalf("line0 = %q", got)
	}
}

func TestCRLF(t *testing.T) {
	s := feedString(40, 10, "abc\r\ndef")
	if got := s.lineText(0); got != "abc" {
		t.Fatalf("line0 = %q", got)
	}
	if got := s.lineText(1); got != "def" {
		t.Fatalf("line1 = %q", got)
	}
}

func TestSGRColors(t *testing.T) {
	s := feedString(40, 10, "\x1b[31mred\x1b[0mplain")
	c := s.grid[0]
	if c.FG.mode != ModePal || c.FG.v != 1 {
		t.Fatalf("fg = %+v, want pal 1 (red)", c.FG)
	}
	if s.grid[7].FG.isDefault() != true {
		t.Fatalf("after reset fg should be default")
	}
}

func TestSGR256AndRGB(t *testing.T) {
	s := feedString(40, 10, "\x1b[38;5;196mX\x1b[0m")
	if c := s.grid[0]; c.FG.mode != ModePal || c.FG.v != 196 {
		t.Fatalf("256 fg = %+v", c.FG)
	}
	s2 := feedString(40, 10, "\x1b[38;2;10;20;30mY")
	if c := s2.grid[0]; c.FG.mode != ModeRGB || c.FG.v != 10<<16|20<<8|30 {
		t.Fatalf("rgb fg = %+v", c.FG)
	}
}

func TestCursorMove(t *testing.T) {
	// ESC[10;5H is row 10, column 5 (1-based) → cy=9; after writing X, cx=5.
	s := feedString(40, 10, "\x1b[10;5HX")
	if s.cx != 5 || s.cy != 9 {
		t.Fatalf("cursor = %d,%d want 5,9", s.cx, s.cy)
	}
	if got := s.lineText(9); got[4] != 'X' {
		t.Fatalf("line10 col5 = %q", got)
	}
}

func TestScrollOnBottom(t *testing.T) {
	s := feedString(10, 3, "1\r\n2\r\n3\r\n4")
	if got := s.lineText(0); got != "2" {
		t.Fatalf("top = %q want 2", got)
	}
	if got := s.lineText(2); got != "4" {
		t.Fatalf("bottom = %q want 4", got)
	}
}

func TestEraseDisplay(t *testing.T) {
	s := feedString(20, 5, "aaaa\r\nbbbb\r\n\x1b[2Jcc")
	if got := s.lineText(0); got != "" {
		t.Fatalf("line0 after 2J = %q", got)
	}
	if got := s.lineText(2); got != "cc" {
		t.Fatalf("line2 = %q", got)
	}
}

func TestAltScreen(t *testing.T) {
	s := feedString(20, 5, "main\x1b[?1049h alt\x1b[?1049l")
	if got := s.lineText(0); got != "main" {
		t.Fatalf("after leave alt = %q, want main", got)
	}
	// inside alt the main content was hidden (the leading space is content)
	s2 := feedString(20, 5, "main\x1b[?1049h alt")
	if got := s2.lineText(0); got != " alt" {
		t.Fatalf("alt content = %q, want \" alt\"", got)
	}
}

func TestBold(t *testing.T) {
	s := feedString(40, 10, "\x1b[1mbold")
	if !s.grid[0].Bold {
		t.Fatal("want bold")
	}
}

func TestWideRunes(t *testing.T) {
	s := feedString(20, 5, "你好")
	if s.grid[0].Width != 2 || s.grid[1].Width != 0 {
		t.Fatalf("wide cells = %+v %+v", s.grid[0], s.grid[1])
	}
	if got := s.lineText(0); got != "你好" {
		t.Fatalf("line = %q", got)
	}
}

func TestPalette256(t *testing.T) {
	if palette256(0) != ansi16[0] {
		t.Fatal("pal 0")
	}
	if palette256(196) != 0xff0000 {
		t.Fatalf("pal 196 = %x", palette256(196))
	}
	if palette256(231) != 0xffffff {
		t.Fatalf("pal 231 = %x", palette256(231))
	}
}
