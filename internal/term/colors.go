package term

import s "github.com/egoist/mygo/style"

// xterm 256-color palette, Islands-dark biased for the first 16.
var ansi16 = [16]uint32{
	0x191a1c, // black
	0xf57e84, // red
	0x5fbf6b, // green
	0xe0a33a, // yellow
	0x71a1fe, // blue
	0xc792ea, // magenta
	0x3ec8b0, // cyan
	0xdfe1e5, // white
	0x6b6f76, // bright black
	0xff8f95, // bright red
	0x7bd488, // bright green
	0xf0b855, // bright yellow
	0x8fb6ff, // bright blue
	0xd7a8f2, // bright magenta
	0x5ad8c2, // bright cyan
	0xffffff, // bright white
}

// palette256 fills the standard xterm cube and grayscale ramp.
func palette256(i int) uint32 {
	if i < 16 {
		return ansi16[i]
	}
	if i < 232 {
		i -= 16
		r := i / 36
		g := (i % 36) / 6
		b := i % 6
		conv := func(v int) uint32 {
			if v == 0 {
				return 0
			}
			return uint32(55 + v*40)
		}
		return conv(r)<<16 | conv(g)<<8 | conv(b)
	}
	v := 8 + (i-232)*10
	return uint32(v)<<16 | uint32(v)<<8 | uint32(v)
}

// resolve turns a cell color into 0xRRGGBB for painting.
func resolve(c color) uint32 {
	switch c.mode {
	case ModeRGB:
		return c.v
	case ModePal:
		return palette256(int(c.v))
	default:
		return 0xdfe1e5 // foreground default
	}
}

// resolvePal turns a cell color into 0xRRGGBB using the terminal's active
// 16-color palette when one is set.
func resolvePal(c color, ansi *[16]uint32, fg s.Color) uint32 {
	switch c.mode {
	case ModeRGB:
		return c.v
	case ModePal:
		if ansi != nil && c.v < 16 {
			return ansi[c.v]
		}
		return palette256(int(c.v))
	default:
		return uint32(fg.R)<<16 | uint32(fg.G)<<8 | uint32(fg.B)
	}
}

// isDefault reports whether the color is the terminal default.
func (c color) isDefault() bool { return c.mode == ModeDefault }
