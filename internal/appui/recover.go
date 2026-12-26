package appui

import (
	"orbit/internal/core"

	"github.com/egoist/mygo/ui"
)

// safeRun calls fn and recovers any panic it raises, writing the panic and
// its stack to Orbit's error log (see core.LogPanic). It is the single
// place where background work, UI callbacks and effect bodies funnel their
// panics so one bad callback cannot crash the whole process.
func safeRun(fn func()) {
	defer func() {
		if r := recover(); r != nil {
			core.LogPanic("appui", r)
		}
	}()
	fn()
}

// safeGo runs fn in a new goroutine with the same protection as safeRun.
func safeGo(where string, fn func()) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				core.LogPanic(where, r)
			}
		}()
		fn()
	}()
}

// safeEffect is ui.Effect with panic protection: a panic in the effect body
// (for example a ui.Current() call outside a window) is logged instead of
// unwinding through the engine's flush or frame code.
func safeEffect(fn func()) {
	ui.Effect(func() {
		defer func() {
			if r := recover(); r != nil {
				core.LogPanic("appui effect", r)
			}
		}()
		fn()
	})
}
