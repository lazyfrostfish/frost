// Orbit is an IDE whose shell is a TypeScript (React) frontend and whose
// services live in Go, hosted in a native window by mygo.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"

	"orbit/internal/orbit"
)

func main() {
	root := ""
	if v := os.Getenv("ORBIT_ROOT"); v != "" {
		root = v
	}
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		if args[i] == "--root" && i+1 < len(args) {
			root = args[i+1]
			i++
		} else if !strings.HasPrefix(args[i], "-") && args[i] != "" {
			root = args[i]
		}
	}

	mygo.App.SetName("Orbit")
	mygo.App.SetVersion("1.0.0")

	svc := orbit.New()
	mygo.Bind(svc)
	mygo.BindWindowControls()

	mygo.App.WhenReady(func() {
		if root != "" {
			if abs, err := filepath.Abs(root); err == nil {
				if st, err := os.Stat(abs); err == nil && st.IsDir() {
					_, _ = svc.OpenProject(abs)
				}
			}
		}
		w, h := initialSize()
		mygo.NewWindow(mygo.WindowOptions{
			Title:           "Orbit",
			URL:             "/",
			Width:           w,
			Height:          h,
			MinWidth:        900,
			MinHeight:       520,
			Frameless:       true,
			CornerRadius:    10,
			StateKey:        "orbit-main",
			BackgroundColor: "#26282C",
		})
	})

	if err := mygo.App.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "orbit:", err)
		os.Exit(1)
	}
}

// initialSize fits the window to the primary display's work area so that it
// opens comfortably on a laptop screen instead of overflowing it.
func initialSize() (int, int) {
	w, h := 1280, 800
	if d := mygo.Screen.PrimaryDisplay(); d.WorkArea.Width > 0 && d.WorkArea.Height > 0 {
		maxW := int(float64(d.WorkArea.Width) * 0.86)
		maxH := int(float64(d.WorkArea.Height) * 0.86)
		if w > maxW {
			w = maxW
		}
		if h > maxH {
			h = maxH
		}
	}
	if w < 900 {
		w = 900
	}
	if h < 520 {
		h = 520
	}
	return w, h
}
