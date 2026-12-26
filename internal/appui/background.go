package appui

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"

	xdraw "golang.org/x/image/draw"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	// backgroundSrc holds the decoded, scaled, filtered background picture.
	backgroundSrc = ui.NewSignal[ui.ImageSource](nil)

	bgStateMu    sync.Mutex
	bgImageKey   string
	bgGlassKey   string
	bgLoadToken  uint64
	bgLoadedPath string
)

// syncBackgroundSettings reacts to background/glass setting changes: it
// (re)loads the picture when the path or filter changed and re-applies the
// theme when glass panel colors changed.
func (a *App) syncBackgroundSettings() {
	path := strings.TrimSpace(setBackgroundImage.Peek())
	blur := setBackgroundBlur.Peek()
	sat := setBackgroundSaturation.Peek()
	imgKey := fmt.Sprintf("%s|%.1f|%.1f", path, blur, sat)
	glassKey := fmt.Sprintf("%v|%.1f|%.1f|%s", setGlassSurface.Peek(), setSurfaceOpacity.Peek(), setPopupOpacity.Peek(), path)

	bgStateMu.Lock()
	imageChanged := imgKey != bgImageKey
	glassChanged := bgGlassKey != "" && glassKey != bgGlassKey
	bgImageKey = imgKey
	bgGlassKey = glassKey
	var token uint64
	if imageChanged {
		bgLoadToken++
		token = bgLoadToken
		bgLoadedPath = path
	}
	bgStateMu.Unlock()

	if imageChanged {
		if path == "" {
			backgroundSrc.Set(nil)
		} else {
			safeGo("appui goroutine", func() {
				src, err := loadBackgroundImage(path, blur, sat)
				postUI(func() {
					bgStateMu.Lock()
					current := bgLoadToken == token
					bgStateMu.Unlock()
					if !current {
						return
					}
					if err != nil {
						trace("background image load failed: %v", err)
						return
					}
					backgroundSrc.Set(src)
				})
			})
		}
	}
	if glassChanged {
		a.applyThemeNow(appliedThemeName)
		chromeThemeTick.Update(func(v int) int { return v + 1 })
	}
}

// refreshBackground forces the background picture to reload (used after
// picking/clearing the file from the settings page).
func (a *App) refreshBackground() {
	bgStateMu.Lock()
	bgImageKey = ""
	bgStateMu.Unlock()
	a.syncBackgroundSettings()
}

// chooseBackgroundImage opens the native picker and sets the chosen picture
// as the background image.
func (a *App) chooseBackgroundImage() {
	safeGo("appui goroutine", func() {
		f, err := a.svc.PickFile(context.Background())
		if err != nil || f.Path == "" {
			return
		}
		postUI(func() {
			setBackgroundImage.Set(f.Path)
			a.refreshBackground()
			a.toast("已设置背景图片：" + filepath.Base(f.Path))
		})
	})
}

// backgroundActive reports whether a background picture setting is active.
func backgroundActive() bool {
	return strings.TrimSpace(setBackgroundImage.Peek()) != ""
}

// backgroundLayer renders the background picture behind content. scope is
// "window" at the root and "editor" inside the editor pane; the user's
// apply-scope setting decides which one shows it.
func (a *App) backgroundLayer(scope string) {
	ui.Dynamic(func() {
		if !backgroundActive() {
			return
		}
		sc := setBackgroundScope.Get()
		switch scope {
		case "window":
			if sc == "editor" {
				return
			}
		case "editor":
			if sc != "editor" {
				return
			}
		}
		src := backgroundSrc.Get()
		if src == nil {
			return
		}
		op := float32(setBackgroundOpacity.Get()) / 100
		if op <= 0 {
			return
		}
		ui.Box().
			Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
				s.Overflow(s.Clip), s.Opacity(op)).
			Children(func() {
				fit := ui.Cover
				switch setBackgroundFill.Get() {
				case "contain":
					fit = ui.Contain
				case "stretch":
					fit = ui.FillBox
				}
				px, py := backgroundPosition(setBackgroundPosition.Get())
				ui.Image(func() ui.ImageSource { return src }).
					Fit(fit).
					ObjectPosition(px, py).
					Style(s.Width(s.Fill), s.Height(s.Fill))
			})
	})
}

func backgroundPosition(pos string) (float32, float32) {
	switch pos {
	case "top":
		return 0.5, 0
	case "bottom":
		return 0.5, 1
	case "left":
		return 0, 0.5
	case "right":
		return 1, 0.5
	case "top-left":
		return 0, 0
	case "top-right":
		return 1, 0
	case "bottom-left":
		return 0, 1
	case "bottom-right":
		return 1, 1
	}
	return 0.5, 0.5
}

// loadBackgroundImage decodes a picture, scales it down to a sensible desktop
// size, applies saturation and a soft blur, and returns a bitmap for Image.
func loadBackgroundImage(path string, blur, saturation float64) (ui.ImageSource, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var img image.Image
	if strings.EqualFold(filepath.Ext(path), ".ico") {
		img, err = decodeICO(data)
	} else {
		img, _, err = image.Decode(bytes.NewReader(data))
	}
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	if b.Dx() <= 0 || b.Dy() <= 0 {
		return nil, fmt.Errorf("空的背景图片")
	}
	// Downscale very large pictures so filtering stays fast.
	const maxSide = 1920
	scale := 1.0
	if b.Dx() > maxSide || b.Dy() > maxSide {
		if b.Dx() >= b.Dy() {
			scale = float64(maxSide) / float64(b.Dx())
		} else {
			scale = float64(maxSide) / float64(b.Dy())
		}
	}
	w := max(1, int(math.Round(float64(b.Dx())*scale)))
	h := max(1, int(math.Round(float64(b.Dy())*scale)))
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, b, xdraw.Src, nil)

	if saturation != 100 && saturation >= 0 {
		applySaturation(dst, float32(saturation/100))
	}
	if blur > 0 {
		r := int(math.Round(blur * scale))
		if r > 80 {
			r = 80
		}
		if r > 0 {
			boxBlurNRGBA(dst, r)
			boxBlurNRGBA(dst, r)
		}
	}
	return ui.NewBitmap(dst), nil
}

// applySaturation scales each pixel's distance from its luminance.
func applySaturation(img *image.NRGBA, sat float32) {
	pix := img.Pix
	for i := 0; i+3 < len(pix); i += 4 {
		r := float32(pix[i])
		g := float32(pix[i+1])
		b := float32(pix[i+2])
		l := 0.299*r + 0.587*g + 0.114*b
		pix[i] = clampByte(l + (r-l)*sat)
		pix[i+1] = clampByte(l + (g-l)*sat)
		pix[i+2] = clampByte(l + (b-l)*sat)
	}
}

func clampByte(v float32) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v + 0.5)
}

// boxBlurNRGBA applies a separable box blur of radius to an NRGBA image,
// operating on opaque colors while keeping each pixel's alpha.
func boxBlurNRGBA(img *image.NRGBA, radius int) {
	if radius <= 0 {
		return
	}
	w, h := img.Rect.Dx(), img.Rect.Dy()
	stride := img.Stride
	tmp := make([]byte, len(img.Pix))
	copy(tmp, img.Pix)
	r := float32(2*radius + 1)
	// horizontal
	for y := 0; y < h; y++ {
		row := y * stride
		var sr, sg, sb, sa float32
		edge := radius + 1
		for i := -radius; i <= radius; i++ {
			x := min(max(i, 0), w-1)
			p := row + x*4
			sr += float32(img.Pix[p])
			sg += float32(img.Pix[p+1])
			sb += float32(img.Pix[p+2])
			sa += float32(img.Pix[p+3])
		}
		for x := 0; x < w; x++ {
			p := row + x*4
			q := row + min(max(x-radius, 0), w-1)*4
			tmp[p] = clampByte(sr / r)
			tmp[p+1] = clampByte(sg / r)
			tmp[p+2] = clampByte(sb / r)
			tmp[p+3] = clampByte(sa / r)
			add := row + min(x+edge, w-1)*4
			sr += float32(img.Pix[add]) - float32(img.Pix[q])
			sg += float32(img.Pix[add+1]) - float32(img.Pix[q+1])
			sb += float32(img.Pix[add+2]) - float32(img.Pix[q+2])
			sa += float32(img.Pix[add+3]) - float32(img.Pix[q+3])
		}
	}
	// vertical
	for x := 0; x < w; x++ {
		var sr, sg, sb, sa float32
		edge := radius + 1
		for i := -radius; i <= radius; i++ {
			y := min(max(i, 0), h-1)
			p := y*stride + x*4
			sr += float32(tmp[p])
			sg += float32(tmp[p+1])
			sb += float32(tmp[p+2])
			sa += float32(tmp[p+3])
		}
		for y := 0; y < h; y++ {
			p := y*stride + x*4
			q := min(max(y-radius, 0), h-1)*stride + x*4
			img.Pix[p] = clampByte(sr / r)
			img.Pix[p+1] = clampByte(sg / r)
			img.Pix[p+2] = clampByte(sb / r)
			img.Pix[p+3] = clampByte(sa / r)
			add := min(y+edge, h-1)*stride + x*4
			sr += float32(tmp[add]) - float32(tmp[q])
			sg += float32(tmp[add+1]) - float32(tmp[q+1])
			sb += float32(tmp[add+2]) - float32(tmp[q+2])
			sa += float32(tmp[add+3]) - float32(tmp[q+3])
		}
	}
}
