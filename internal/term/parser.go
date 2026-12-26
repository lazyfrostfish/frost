package term

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// parser feeds raw PTY bytes into the screen, interpreting ANSI/VT escapes.
type parser struct {
	s *screen

	// escape-sequence state machine
	state int
	buf   []byte // accumulated CSI/OSC bytes
	oscs  bool   // in OSC (terminated by BEL or ST)
}

const (
	stGround = iota
	stEsc
	stCSI
	stOSC
)

// wideRune reports whether r takes two cells.
func wideRune(r rune) bool {
	return r > 0x1100 && (isWideBlock(r))
}

func isWideBlock(r rune) bool {
	switch {
	case r >= 0x1100 && r <= 0x115F, // Hangul Jamo
		r >= 0x2E80 && r <= 0x303E, // CJK radicals, Kangxi
		r >= 0x3041 && r <= 0x33FF, // Hiragana..CJK symbols
		r >= 0x3400 && r <= 0x4DBF, // CJK ext A
		r >= 0x4E00 && r <= 0x9FFF, // CJK unified
		r >= 0xA000 && r <= 0xA4CF, // Yi
		r >= 0xAC00 && r <= 0xD7A3, // Hangul syllables
		r >= 0xF900 && r <= 0xFAFF, // CJK compat
		r >= 0xFE30 && r <= 0xFE4F, // CJK compat forms
		r >= 0xFF00 && r <= 0xFF60, // fullwidth forms
		r >= 0xFFE0 && r <= 0xFFE6,
		r >= 0x20000 && r <= 0x3FFFD: // CJK ext B+
		return true
	}
	return false
}

// Feed consumes raw output bytes from the PTY.
func (p *parser) Feed(data []byte) {
	s := p.s
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := 0; i < len(data); i++ {
		b := data[i]
		switch p.state {
		case stGround:
			if b == 0x1B {
				p.state = stEsc
				p.buf = p.buf[:0]
				continue
			}
			if b == '\r' {
				s.cx = 0
				continue
			}
			if b == '\n' || b == 0x0B || b == 0x0C {
				s.lineFeed()
				continue
			}
			if b == '\b' {
				if s.cx > 0 {
					s.cx--
				}
				continue
			}
			if b == '\t' {
				s.cx = min(s.cols-1, (s.cx/8+1)*8)
				continue
			}
			if b < 0x20 {
				continue // other C0 controls ignored
			}
			// decode one rune (may span bytes)
			r, size := utf8.DecodeRune(data[i:])
			if r == utf8.RuneError && size <= 1 {
				continue
			}
			i += size - 1
			if r == 0x1B {
				p.state = stEsc
				continue
			}
			w := 1
			if wideRune(r) {
				w = 2
				if s.cx+1 >= s.cols {
					s.cx = 0
					s.lineFeed()
				}
			}
			s.put(r, w)
		case stEsc:
			switch b {
			case '[':
				p.state = stCSI
				p.buf = p.buf[:0]
			case ']':
				p.state = stOSC
				p.buf = p.buf[:0]
				p.oscs = true
			case '7': // DECSC save cursor
				s.savedX, s.savedY = s.cx, s.cy
				p.state = stGround
			case '8': // DECRC restore cursor
				s.cx, s.cy = s.savedX, s.savedY
				p.state = stGround
			case 'M': // RI reverse linefeed
				s.reverseLineFeed()
				p.state = stGround
			case 'D': // IND linefeed
				s.lineFeed()
				p.state = stGround
			case 'E': // NEL newline
				s.cx = 0
				s.lineFeed()
				p.state = stGround
			case 'c': // RIS full reset
				s.resetMain()
				s.cx, s.cy = 0, 0
				s.scrollTop, s.scrollBot = 0, s.rows-1
				s.epoch++
				p.state = stGround
			case '(', ')': // charset designation: consume next byte
				p.buf = append(p.buf, b)
				p.state = stCSI // reuse buf accumulation; next byte ends it
				p.buf = append(p.buf, 0xFF)
			default:
				p.state = stGround
			}
		case stCSI:
			if b >= 0x40 && b <= 0x7E {
				// final byte: dispatch
				p.dispatchCSI(string(p.buf), string(b))
				p.state = stGround
				continue
			}
			p.buf = append(p.buf, b)
		case stOSC:
			if b == 0x07 { // BEL terminator
				p.dispatchOSC(string(p.buf))
				p.state = stGround
			} else if b == 0x1B {
				// ST: ESC \ — consume the backslash
				p.oscs = false
				p.state = stEsc
				p.buf = append(p.buf, 0) // mark: OSC pending terminator
			} else {
				p.buf = append(p.buf, b)
			}
		default:
			p.state = stGround
		}
	}
	s.epoch++
}

// dispatchCSI interprets a CSI sequence: params string + final byte.
func (p *parser) dispatchCSI(params, final string) {
	s := p.s
	nums := parseParams(params)
	priv := strings.HasPrefix(params, "?")
	if priv {
		nums = parseParams(strings.TrimPrefix(params, "?"))
	}
	arg := func(i int, def int) int {
		if i < len(nums) && nums[i] > 0 {
			return nums[i]
		}
		return def
	}
	switch final {
	case "A": // CUU cursor up
		s.cy = max(0, s.cy-arg(0, 1))
	case "B", "e": // CUD cursor down
		s.cy = min(s.rows-1, s.cy+arg(0, 1))
	case "C", "a": // CUF cursor forward
		s.cx = min(s.cols-1, s.cx+arg(0, 1))
	case "D": // CUB cursor back
		s.cx = max(0, s.cx-arg(0, 1))
	case "E": // CNL next line
		s.cy = min(s.rows-1, s.cy+arg(0, 1))
		s.cx = 0
	case "F": // CPL previous line
		s.cy = max(0, s.cy-arg(0, 1))
		s.cx = 0
	case "G", "`": // CHA cursor horizontal absolute
		s.cx = clamp(arg(0, 1)-1, 0, s.cols-1)
	case "H", "f": // CUP cursor position
		s.cy = clamp(arg(0, 1)-1, 0, s.rows-1)
		s.cx = clamp(arg(1, 1)-1, 0, s.cols-1)
	case "d": // VPA line position absolute
		s.cy = clamp(arg(0, 1)-1, 0, s.rows-1)
	case "J": // ED erase display
		s.eraseDisplay(arg(0, 0))
	case "K": // EL erase line
		s.eraseLine(arg(0, 0))
	case "L": // IL insert lines
		s.insertLines(arg(0, 1))
	case "M": // DL delete lines
		s.deleteLines(arg(0, 1))
	case "P": // DCH delete characters
		s.deleteChars(arg(0, 1))
	case "@": // ICH insert characters
		s.insertChars(arg(0, 1))
	case "X": // ECH erase characters
		s.eraseChars(arg(0, 1))
	case "S": // SU scroll up
		s.scrollUp(arg(0, 1))
	case "T": // SD scroll down
		s.scrollDown(arg(0, 1))
	case "m": // SGR
		p.sgr(nums)
	case "h": // DECSET
		if priv {
			for _, n := range nums {
				if n == 1049 || n == 47 || n == 1047 { // alt screen
					s.enterAlt()
				} else if n == 25 {
					// cursor visibility — always shown here
				}
			}
		}
	case "l": // DECRST
		if priv {
			for _, n := range nums {
				if n == 1049 || n == 47 || n == 1047 {
					s.leaveAlt()
				}
			}
		}
	case "r": // DECSTBM scroll region
		top := arg(0, 1) - 1
		bot := arg(1, s.rows) - 1
		if top < bot && bot < s.rows {
			s.scrollTop, s.scrollBot = top, bot
			s.cx, s.cy = 0, 0
		}
	case "s": // SCP save cursor
		s.savedX, s.savedY = s.cx, s.cy
	case "u": // RCP restore cursor
		s.cx, s.cy = s.savedX, s.savedY
	}
}

// dispatchOSC handles Operating System Commands we care about.
func (p *parser) dispatchOSC(body string) {
	// 0;title / 2;title set the window title — kept for future use.
	_ = body
}

// parseParams parses "1;5;3" into ints, dropping empty and sub-params.
func parseParams(s string) []int {
	parts := strings.Split(s, ";")
	out := make([]int, 0, len(parts))
	for _, part := range parts {
		part = strings.SplitN(part, ":", 2)[0]
		if part == "" {
			out = append(out, 0)
			continue
		}
		if n, err := strconv.Atoi(part); err == nil {
			out = append(out, n)
		}
	}
	return out
}

func clamp(v, lo, hi int) int { return max(lo, min(hi, v)) }

// lineFeed moves down one row, scrolling inside the region at the bottom.
func (s *screen) lineFeed() {
	if s.cy == s.scrollBot {
		s.scrollUp(1)
		return
	}
	if s.cy < s.rows-1 {
		s.cy++
	}
}

// reverseLineFeed moves up, scrolling at the top of the region.
func (s *screen) reverseLineFeed() {
	if s.cy == s.scrollTop {
		s.scrollDown(1)
		return
	}
	if s.cy > 0 {
		s.cy--
	}
}

// scrollUp rolls the scroll region up n lines (new blanks at the bottom).
func (s *screen) scrollUp(n int) {
	top, bot := s.scrollTop, s.scrollBot
	if top > bot {
		return
	}
	n = min(n, bot-top+1)
	for i := 0; i < n; i++ {
		// shift rows top..bot-1 up by one
		copy(s.grid[top*s.cols:(bot)*s.cols], s.grid[(top+1)*s.cols:(bot+1)*s.cols])
		for x := 0; x < s.cols; x++ {
			s.grid[bot*s.cols+x] = Cell{Width: 1}
		}
	}
	s.epoch++
}

// scrollDown rolls the region down (new blanks at the top).
func (s *screen) scrollDown(n int) {
	top, bot := s.scrollTop, s.scrollBot
	if top > bot {
		return
	}
	n = min(n, bot-top+1)
	for i := 0; i < n; i++ {
		copy(s.grid[(top+1)*s.cols:(bot+1)*s.cols], s.grid[top*s.cols:(bot)*s.cols])
		for x := 0; x < s.cols; x++ {
			s.grid[top*s.cols+x] = Cell{Width: 1}
		}
	}
	s.epoch++
}

func (s *screen) eraseDisplay(mode int) {
	switch mode {
	case 0: // cursor to end
		s.eraseLineFrom(s.cx, s.cy)
		for y := s.cy + 1; y < s.rows; y++ {
			for x := 0; x < s.cols; x++ {
				s.grid[y*s.cols+x] = Cell{Width: 1}
			}
		}
	case 1: // start to cursor
		for y := 0; y < s.cy; y++ {
			for x := 0; x < s.cols; x++ {
				s.grid[y*s.cols+x] = Cell{Width: 1}
			}
		}
		s.eraseLineFrom(0, s.cy)
	case 2, 3: // whole screen
		for i := range s.grid {
			s.grid[i] = Cell{Width: 1}
		}
	}
	s.epoch++
}

func (s *screen) eraseLineFrom(x, y int) {
	for i := y*s.cols + x; i < (y+1)*s.cols; i++ {
		s.grid[i] = Cell{Width: 1}
	}
}

func (s *screen) eraseLine(mode int) {
	switch mode {
	case 0:
		s.eraseLineFrom(s.cx, s.cy)
	case 1:
		for x := 0; x <= s.cx; x++ {
			s.grid[s.cy*s.cols+x] = Cell{Width: 1}
		}
	case 2:
		s.eraseLineFrom(0, s.cy)
	}
	s.epoch++
}

func (s *screen) insertLines(n int) {
	top, bot := s.scrollTop, s.scrollBot
	if s.cy < top || s.cy > bot {
		return
	}
	for i := 0; i < n; i++ {
		copy(s.grid[(s.cy+1)*s.cols:(bot+1)*s.cols], s.grid[s.cy*s.cols:bot*s.cols])
		for x := 0; x < s.cols; x++ {
			s.grid[s.cy*s.cols+x] = Cell{Width: 1}
		}
	}
	s.epoch++
}

func (s *screen) deleteLines(n int) {
	top, bot := s.scrollTop, s.scrollBot
	if s.cy < top || s.cy > bot {
		return
	}
	for i := 0; i < n; i++ {
		copy(s.grid[s.cy*s.cols:bot*s.cols], s.grid[(s.cy+1)*s.cols:(bot+1)*s.cols])
		for x := 0; x < s.cols; x++ {
			s.grid[bot*s.cols+x] = Cell{Width: 1}
		}
	}
	s.epoch++
}

func (s *screen) deleteChars(n int) {
	row := s.cy * s.cols
	for x := s.cx; x+n < s.cols; x++ {
		s.grid[row+x] = s.grid[row+x+n]
	}
	for x := max(s.cx, s.cols-n); x < s.cols; x++ {
		s.grid[row+x] = Cell{Width: 1}
	}
	s.epoch++
}

func (s *screen) insertChars(n int) {
	row := s.cy * s.cols
	for x := s.cols - 1; x >= s.cx+n; x-- {
		s.grid[row+x] = s.grid[row+x-n]
	}
	for x := s.cx; x < min(s.cols, s.cx+n); x++ {
		s.grid[row+x] = Cell{Width: 1}
	}
	s.epoch++
}

func (s *screen) eraseChars(n int) {
	row := s.cy * s.cols
	for x := s.cx; x < min(s.cols, s.cx+n); x++ {
		s.grid[row+x] = Cell{Width: 1}
	}
	s.epoch++
}

func (s *screen) enterAlt() {
	if s.alt {
		return
	}
	s.alt = true
	s.altGrid = blankGrid(s.cols, s.rows)
	s.altCX, s.altCY = s.cx, s.cy
	s.grid, s.altGrid = s.altGrid, s.grid
	s.cx, s.cy = 0, 0
	s.scrollTop, s.scrollBot = 0, s.rows-1
	s.epoch++
}

func (s *screen) leaveAlt() {
	if !s.alt {
		return
	}
	s.alt = false
	s.grid, s.altGrid = s.altGrid, s.grid
	s.altGrid = nil
	s.cx, s.cy = s.altCX, s.altCY
	s.scrollTop, s.scrollBot = 0, s.rows-1
	s.epoch++
}

// sgr applies Select Graphic Rendition parameters.
func (p *parser) sgr(nums []int) {
	s := p.s
	if len(nums) == 0 {
		nums = []int{0}
	}
	for i := 0; i < len(nums); i++ {
		n := nums[i]
		switch {
		case n == 0:
			s.fg, s.bg = defaultColor, defaultColor
			s.bold, s.italic, s.under, s.strike, s.inv = false, false, false, false, false
		case n == 1:
			s.bold = true
		case n == 2:
			// faint: treat as normal
		case n == 3:
			s.italic = true
		case n == 4:
			s.under = true
		case n == 7:
			s.inv = true
		case n == 9:
			s.strike = true
		case n == 22:
			s.bold = false
		case n == 23:
			s.italic = false
		case n == 24:
			s.under = false
		case n == 27:
			s.inv = false
		case n == 29:
			s.strike = false
		case n >= 30 && n <= 37:
			s.fg = color{ModePal, uint32(n - 30)}
		case n == 38: // extended fg
			c, adv := parseExtColor(nums[i+1:])
			if adv > 0 {
				s.fg = c
				i += adv
			}
		case n == 39:
			s.fg = defaultColor
		case n >= 40 && n <= 47:
			s.bg = color{ModePal, uint32(n - 40)}
		case n == 48: // extended bg
			c, adv := parseExtColor(nums[i+1:])
			if adv > 0 {
				s.bg = c
				i += adv
			}
		case n == 49:
			s.bg = defaultColor
		case n >= 90 && n <= 97:
			s.fg = color{ModePal, uint32(n - 90 + 8)}
		case n >= 100 && n <= 107:
			s.bg = color{ModePal, uint32(n - 100 + 8)}
		}
	}
}

// parseExtColor reads 38/48 payloads: 5;N (256) or 2;R;G;B (rgb).
// It returns the color and how many extra params it consumed.
func parseExtColor(rest []int) (color, int) {
	if len(rest) == 0 {
		return defaultColor, 0
	}
	switch rest[0] {
	case 5:
		if len(rest) >= 2 {
			return color{ModePal, uint32(min(255, rest[1]))}, 2
		}
		return defaultColor, 1
	case 2:
		if len(rest) >= 4 {
			r := uint32(min(255, rest[1])) << 16
			g := uint32(min(255, rest[2])) << 8
			b := uint32(min(255, rest[3]))
			return color{ModeRGB, r | g | b}, 4
		}
		return defaultColor, min(4, len(rest))
	}
	return defaultColor, 0
}
