package appui

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"path/filepath"
	"strings"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"

	"github.com/egoist/mygo/ui"
)

// decodePreviewImage decodes an image file for the preview dialog. PNG, JPEG,
// GIF, BMP, WebP and TIFF go through the standard/x-image decoders registered
// in this package; Windows .ico files are decoded by decodeICO.
func decodePreviewImage(path string, data []byte) (ui.ImageSource, error) {
	if strings.EqualFold(filepath.Ext(path), ".ico") {
		img, err := decodeICO(data)
		if err != nil {
			return nil, err
		}
		return ui.NewBitmap(img), nil
	}
	bmp, err := ui.DecodeBitmap(data)
	if err != nil {
		return nil, err
	}
	return bmp, nil
}

// decodeICO decodes the largest entry of a Windows icon/cursor file. PNG
// compressed entries are decoded with image.Decode; classic DIB entries are
// expanded from their palette, XOR and AND masks for 1/4/8/24/32-bit icons.
func decodeICO(data []byte) (image.Image, error) {
	if len(data) < 6 {
		return nil, errors.New("ICO 数据过短")
	}
	if binary.LittleEndian.Uint16(data[0:2]) != 0 ||
		(binary.LittleEndian.Uint16(data[2:4]) != 1 && binary.LittleEndian.Uint16(data[2:4]) != 2) {
		return nil, errors.New("不是有效的 ICO 文件头")
	}
	count := int(binary.LittleEndian.Uint16(data[4:6]))
	if count <= 0 || len(data) < 6+count*16 {
		return nil, errors.New("ICO 目录为空")
	}
	type entry struct {
		w, h  int
		size  int
		off   int
		color int
	}
	best := entry{}
	bestScore := -1
	for i := 0; i < count; i++ {
		e := data[6+i*16:]
		w := int(e[0])
		if w == 0 {
			w = 256
		}
		h := int(e[1])
		if h == 0 {
			h = 256
		}
		sz := int(binary.LittleEndian.Uint32(e[8:12]))
		off := int(binary.LittleEndian.Uint32(e[12:16]))
		if sz <= 0 || off < 0 || off+sz > len(data) {
			continue
		}
		bpp := int(binary.LittleEndian.Uint16(e[6:8]))
		score := w*h*100 + bpp
		if score > bestScore {
			bestScore = score
			best = entry{w: w, h: h, size: sz, off: off, color: bpp}
		}
	}
	if bestScore < 0 {
		return nil, errors.New("ICO 中没有可用图像")
	}
	raw := data[best.off : best.off+best.size]
	// PNG-compressed icon entry.
	if len(raw) >= 8 && bytes.Equal(raw[:8], []byte("\x89PNG\r\n\x1a\n")) {
		img, _, err := image.Decode(bytes.NewReader(raw))
		if err != nil {
			return nil, err
		}
		return img, nil
	}
	return decodeICODIB(raw, best.w, best.h)
}

// decodeICODIB expands a classic 32-bit BITMAPINFOHEADER icon entry.
func decodeICODIB(raw []byte, wantW, wantH int) (image.Image, error) {
	if len(raw) < 40 {
		return nil, errors.New("ICO 位图数据过短")
	}
	le := binary.LittleEndian
	hdrSize := int(le.Uint32(raw[0:4]))
	if hdrSize < 40 || hdrSize > len(raw) {
		return nil, errors.New("ICO 位图头无效")
	}
	w := int(int32(le.Uint32(raw[4:8])))
	h2 := int(int32(le.Uint32(raw[8:12])))
	bpp := int(le.Uint16(raw[14:16]))
	compression := le.Uint32(raw[16:20])
	if w <= 0 || h2 <= 0 || w > 4096 || h2 > 8192 {
		return nil, errors.New("ICO 尺寸无效")
	}
	h := h2 / 2
	if h <= 0 {
		return nil, errors.New("ICO 高度无效")
	}
	if wantW > 0 && wantH > 0 && (wantW != w || wantH != h) {
		// The directory is authoritative for the displayed size; the DIB
		// header may disagree in malformed files. Keep the header's pixels.
		_ = wantW
		_ = wantH
	}
	if compression != 0 {
		return nil, fmt.Errorf("不支持的 ICO 压缩方式 %d", compression)
	}
	if bpp != 1 && bpp != 4 && bpp != 8 && bpp != 24 && bpp != 32 {
		return nil, fmt.Errorf("不支持的 ICO 位深 %d", bpp)
	}
	clrUsed := int(le.Uint32(raw[32:36]))
	paletteEntries := 0
	if bpp <= 8 {
		paletteEntries = clrUsed
		if paletteEntries == 0 {
			paletteEntries = 1 << bpp
		}
		if paletteEntries > 256 {
			paletteEntries = 256
		}
	}
	paletteOff := hdrSize
	xorOff := paletteOff + paletteEntries*4
	stride := ((w*bpp + 31) / 32) * 4
	xorSize := stride * h
	if xorOff+xorSize > len(raw) {
		return nil, errors.New("ICO 像素数据被截断")
	}
	andStride := ((w + 31) / 32) * 4
	andOff := xorOff + xorSize
	hasMask := andOff+andStride*h <= len(raw)

	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	pal := make([][3]byte, paletteEntries)
	for i := 0; i < paletteEntries; i++ {
		p := paletteOff + i*4
		if p+4 > len(raw) {
			break
		}
		pal[i] = [3]byte{raw[p], raw[p+1], raw[p+2]} // B, G, R
	}
	maskBit := func(row, x int) bool {
		if !hasMask {
			return false
		}
		b := raw[andOff+row*andStride+x/8]
		return b&(0x80>>(uint(x)%8)) != 0
	}
	for row := 0; row < h; row++ {
		y := h - 1 - row // DIB rows are bottom-up
		line := raw[xorOff+row*stride : xorOff+(row+1)*stride]
		for x := 0; x < w; x++ {
			transparent := maskBit(row, x)
			var r, g, b, a uint8
			switch bpp {
			case 32:
				p := x * 4
				b, g, r, a = line[p], line[p+1], line[p+2], line[p+3]
				if a == 0 {
					if transparent {
						a = 0
					} else {
						a = 255
					}
				}
			case 24:
				p := x * 3
				b, g, r, a = line[p], line[p+1], line[p+2], 255
				if transparent {
					a = 0
				}
			case 8:
				idx := int(line[x])
				if idx < len(pal) {
					b, g, r = pal[idx][0], pal[idx][1], pal[idx][2]
				}
				a = 255
				if transparent {
					a = 0
				}
			case 4:
				byteIdx := line[x/2]
				idx := int(byteIdx >> 4)
				if x%2 == 1 {
					idx = int(byteIdx & 0x0f)
				}
				if idx < len(pal) {
					b, g, r = pal[idx][0], pal[idx][1], pal[idx][2]
				}
				a = 255
				if transparent {
					a = 0
				}
			case 1:
				idx := 0
				if line[x/8]&(0x80>>(uint(x)%8)) != 0 {
					idx = 1
				}
				if idx < len(pal) {
					b, g, r = pal[idx][0], pal[idx][1], pal[idx][2]
				}
				a = 255
				if transparent {
					a = 0
				}
			}
			out.SetNRGBA(x, y, color.NRGBA{R: r, G: g, B: b, A: a})
		}
	}
	return out, nil
}
