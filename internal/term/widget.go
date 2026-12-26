package term

import (
	"fmt"
	"sync"
	"sync/atomic"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"orbit/internal/core"
)

// currentTermContext returns the active window context. It tracks the last
// window the widget was viewed in and returns nil when there is none, so a
// terminal widget built before the window exists never panics.
func currentTermContext() (ctx *ui.Context) {
	defer func() {
		if r := recover(); r != nil {
			ctx = nil
		}
	}()
	return ui.Current()
}

// Widget is a native terminal view: it renders the screen grid and feeds
// keyboard input to a writer (the PTY). Mount it inside a fixed-size box;
// it handles focus, keys, IME text, wheel scrolling and the clicks of its
// scroll bar.
type Widget struct {
	scr    *screen
	parser *parser
	write  func([]byte) // sends bytes to the PTY

	mu        sync.Mutex
	lineH     float32
	cellW     float32
	ascent    float32
	scrollRow int // top visible row offset for scrollback (0 = live)

	el ui.Element

	// ctx is the window context captured when the view is built. PTY
	// goroutines never touch UI signals directly: Feed/Resize post a
	// coalesced invalidation to the UI thread through it.
	ctx     *ui.Context
	closed  atomic.Bool
	pending atomic.Bool

	// onResize, when set, is told the grid the element's box asks for
	// (cols, rows) while it differs from the current screen size.
	onResize func(cols, rows int)
	reqCols  int
	reqRows  int

	// outVer ticks on every output chunk so the UI thread repaints the
	// widget from a ui.Effect (Draw itself does not follow signals).
	outVer *ui.Signal[uint64]

	// lastBox is the element box from the most recent paint, relative to
	// which the IME caret box is reported.
	lastBox ui.Rect

	// shapedCache keeps per-row shaped glyphs between paints; the row's
	// text+style fingerprint invalidates it.
	shaped  shapedRowCache
	fontKey string

	// fgColor and ansiPalette override the terminal's default foreground and
	// the 16 ANSI colors when ViewOnTheme is used (console color presets).
	fgColor     s.Color
	hasFgColor  bool
	ansiPalette [16]uint32
	hasPalette  bool
}

// SetResize sets the callback told of a new grid size the view's box asks
// for as it is laid out (used to resize the PTY).
func (w *Widget) SetResize(fn func(cols, rows int)) {
	if w == nil {
		return
	}
	w.mu.Lock()
	w.onResize = fn
	w.mu.Unlock()
}

// Focus gives the terminal view keyboard focus so typed keys go to it.
func (w *Widget) Focus() {
	if w == nil || !w.el.Valid() {
		return
	}
	w.el.Focus(ui.FocusOptions{NoRing: true})
}

// NewWidget creates a terminal widget writing to write (the PTY).
func NewWidget(cols, rows int, write func([]byte)) *Widget {
	scr := newScreen(cols, rows)
	w := &Widget{
		scr:    scr,
		parser: &parser{s: scr},
		write:  write,
		outVer: ui.NewSignal[uint64](0),
	}
	return w
}

// Feed passes raw PTY output through the parser and wakes the view. It is
// called from the PTY reader goroutine, so the repaint signal is updated on
// the UI thread a frame later (coalescing bursts of output).
func (w *Widget) Feed(data []byte) {
	if w == nil || w.closed.Load() {
		return
	}
	defer func() {
		if r := recover(); r != nil {
			core.LogPanic("term: widget feed", r)
		}
	}()
	w.parser.Feed(data)
	w.wake()
}

// Resize resizes the screen grid and wakes the view.
func (w *Widget) Resize(cols, rows int) {
	if w == nil || w.closed.Load() {
		return
	}
	w.scr.Resize(cols, rows)
	w.wake()
}

// wake posts one repaint invalidation to the window's UI goroutine.
func (w *Widget) wake() {
	if !w.pending.CompareAndSwap(false, true) {
		return
	}
	c := w.ctx
	if c == nil {
		w.pending.Store(false)
		return
	}
	c.Post(func() {
		w.pending.Store(false)
		if w.closed.Load() {
			return
		}
		defer func() {
			if r := recover(); r != nil {
				core.LogPanic("term: repaint wake", r)
			}
		}()
		w.outVer.Update(func(v uint64) uint64 { return v + 1 })
	})
}

// close stops future feeds from waking a window that may be gone.
func (w *Widget) close() {
	if w != nil {
		w.closed.Store(true)
	}
}

// Screen exposes the screen model (tests).
func (w *Widget) Screen() *screen { return w.scr }

// View builds the widget element. Font is the monospace family name.
func (w *Widget) View(family string, size float32) ui.Element {
	return w.ViewOn(family, size, s.Hex("#1e1f22"))
}

// ViewOnTheme builds the terminal view with an explicit background, default
// foreground and 16-color ANSI palette so console color presets can restyle
// the shell canvas.
func (w *Widget) ViewOnTheme(family string, size float32, bg, fg s.Color, ansi [16]uint32) ui.Element {
	w.fgColor, w.hasFgColor = fg, true
	w.ansiPalette, w.hasPalette = ansi, true
	return w.viewOn(family, size, bg)
}

// ViewOn builds the terminal view with an explicit background color so the
// terminal follows the active editor theme.
func (w *Widget) ViewOn(family string, size float32, bg s.Color) ui.Element {
	w.hasFgColor, w.hasPalette = false, false
	return w.viewOn(family, size, bg)
}

func (w *Widget) viewOn(family string, size float32, bg s.Color) ui.Element {
	w.ctx = currentTermContext()
	font := ui.Font{Family: family, Size: size}
	metrics := font.Metrics()
	key := fmt.Sprintf("%s|%v", family, size)
	w.mu.Lock()
	w.lineH = metrics.Ascent + metrics.Descent + metrics.LineGap
	w.ascent = metrics.Ascent
	if w.fontKey != key {
		w.fontKey = key
		w.cellW = 0
	}
	w.mu.Unlock()

	// measure cell width from a probe line
	w.mu.Lock()
	if w.cellW == 0 {
		glyphs := ui.Shape("MMMMMMMMMM", font)
		if n := len(glyphs); n > 0 {
			w.cellW = glyphs[n-1].X + glyphs[n-1].Advance
			if w.cellW > 0 {
				w.cellW /= float32(n)
			}
		}
	}
	w.mu.Unlock()

	// Remember whether the view had focus so a theme/font rebuild of the
	// element (ViewOnTheme is called again inside ui.Dynamic) hands focus
	// back to the new node instead of dropping keys typed into the shell.
	hadFocus := false
	if w.el.Valid() {
		func() {
			defer func() { _ = recover() }()
			hadFocus = w.el.Focused()
		}()
	}
	row := ui.Box().
		Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.Background(bg)).
		Focusable().
		TextInputClient(w).
		AutoFocus(ui.FocusOptions{NoRing: true}).
		OnPointer(func(ev ui.PointerEvent) {
			// Clicking anywhere in the terminal focuses it for typing.
			if ev.Kind == ui.PointerPress {
				w.el.Focus(ui.FocusOptions{NoRing: true})
			}
		}).
		OnKey(func(ev ui.KeyEvent) bool {
			return w.handleKey(ev)
		}).
		Draw(func(p *ui.Painter, r ui.Rect) {
			w.paint(p, r, font)
		})

	w.el = row
	if hadFocus {
		row.Focus(ui.FocusOptions{NoRing: true, PreventScroll: true})
	}
	safeEffect(func() {
		w.outVer.Get()
		if w.el.Valid() {
			w.el.Repaint()
		}
	})
	return row
}

// safeEffect is ui.Effect that logs a panic in the effect body instead of
// letting it unwind through the window's frame code.
func safeEffect(fn func()) {
	ui.Effect(func() {
		defer func() {
			if r := recover(); r != nil {
				core.LogPanic("term: repaint effect", r)
			}
		}()
		fn()
	})
}

// handleKey converts key events into PTY bytes. Returns true when taken.
// Keys that merely type are left to the text input client (ReplaceText),
// so layout characters and input methods reach the shell as text.
func (w *Widget) handleKey(ev ui.KeyEvent) bool {
	if isTypingKey(ev) {
		return false
	}
	if seq, ok := keySequence(ev); ok {
		w.send([]byte(seq))
		return true
	}
	return false
}

// send writes bytes to the PTY.
func (w *Widget) send(b []byte) {
	if w.write != nil {
		w.write(b)
	}
}

// paint renders the visible grid.
func (w *Widget) paint(p *ui.Painter, r ui.Rect, font ui.Font) {
	scr := w.scr
	scr.mu.Lock()
	defer scr.mu.Unlock()

	cols, rows := scr.cols, scr.rows
	lh := w.lineH
	cw := w.cellW
	if cw <= 0 || lh <= 0 {
		return
	}
	maxRows := int(r.H / lh)
	if maxRows < rows {
		rows = maxRows
	}
	// Ask for a new grid when the box no longer matches the screen.
	if w.onResize != nil && lh > 0 {
		nc, nr := int(r.W/cw), int(r.H/lh)
		if nc > 0 && nr > 0 && (nc != scr.cols || nr != scr.rows) {
			w.mu.Lock()
			need := w.reqCols != nc || w.reqRows != nr
			if need {
				w.reqCols, w.reqRows = nc, nr
				fn := w.onResize
				w.mu.Unlock()
				go fn(nc, nr)
				return // repaint follows the resize
			}
			w.mu.Unlock()
		}
	}
	fgDefault := s.Hex("#dfe1e5")
	if w.hasFgColor {
		fgDefault = w.fgColor
	}
	var ansi *[16]uint32
	if w.hasPalette {
		ansi = &w.ansiPalette
	}

	for y := 0; y < rows; y++ {
		rowY := r.Y + float32(y)*lh
		// build the run list of styled segments
		x := 0
		for x < cols {
			c := scr.grid[y*cols+x]
			if c.Width == 0 { // wide spacer
				x++
				continue
			}
			if c.R == 0 {
				x++
				continue
			}
			// collect a run of same-style cells
			runEnd := x
			for runEnd < cols {
				n := scr.grid[y*cols+runEnd]
				if n.Width == 0 || n.R == 0 {
					break
				}
				if !sameStyle(c, n) {
					break
				}
				runEnd++
			}
			// assemble the run text
			var txt []rune
			for i := x; i < runEnd; i++ {
				cc := scr.grid[y*cols+i]
				if cc.Width != 0 {
					txt = append(txt, cc.R)
				}
			}
			text := string(txt)
			// colors
			fg := fgDefault
			if !c.FG.isDefault() {
				fg = s.Hex(rgbHex(resolvePal(c.FG, ansi, fgDefault)))
			}
			bgCol, hasBG := bgOf(c, ansi)
			if c.Inv {
				fg, bgCol = bgCol, fg
				hasBG = true
			}
			if hasBG {
				p.Fill(ui.Rect{X: r.X + float32(x)*cw, Y: rowY, W: float32(runEnd-x) * cw, H: lh}, bgCol, 0)
			}
			glyphs := ui.Shape(text, font)
			px := r.X + float32(x)*cw
			if c.Under {
				p.Line(r.X+float32(x)*cw, rowY+lh-1, r.X+float32(runEnd)*cw, rowY+lh-1, 1, fg)
			}
			if c.Strike {
				p.Line(r.X+float32(x)*cw, rowY+lh*0.55, r.X+float32(runEnd)*cw, rowY+lh*0.55, 1, fg)
			}
			p.Glyphs(glyphs, px, rowY+w.ascent, fg)
			x = runEnd
		}
	}
	// cursor: a bar at the caret cell of the live bottom area
	if rows > 0 {
		cy := scr.cy
		cx := scr.cx
		if cy < rows {
			curY := r.Y + float32(cy)*lh
			p.Fill(ui.Rect{X: r.X + float32(cx)*cw, Y: curY, W: 2, H: lh}, fgDefault, 1)
		}
	}
}

// bgOf resolves a cell's effective background.
func bgOf(c Cell, ansi *[16]uint32) (s.Color, bool) {
	if c.BG.isDefault() {
		return s.Color{}, false
	}
	return s.Hex(rgbHex(resolvePal(c.BG, ansi, s.Hex("#dfe1e5")))), true
}

func sameStyle(a, b Cell) bool {
	return a.FG == b.FG && a.BG == b.BG &&
		a.Bold == b.Bold && a.Italic == b.Italic &&
		a.Under == b.Under && a.Strike == b.Strike && a.Inv == b.Inv
}

func rgbHex(v uint32) string {
	const digits = "0123456789abcdef"
	out := []byte{'#', '0', '0', '0', '0', '0', '0'}
	out[1] = digits[(v>>20)&0xF]
	out[2] = digits[(v>>16)&0xF]
	out[3] = digits[(v>>12)&0xF]
	out[4] = digits[(v>>8)&0xF]
	out[5] = digits[(v>>4)&0xF]
	out[6] = digits[v&0xF]
	return string(out)
}

// shapedRowCache is a placeholder for per-row glyph caching (future).
type shapedRowCache struct{}
