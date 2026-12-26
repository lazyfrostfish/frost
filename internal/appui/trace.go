package appui

import (
	"fmt"
	"os"
	"sync"
	"time"
)

// traceTiming prints start-up milestones to stderr when ORBIT_TRACE is set.
var (
	traceOnce sync.Once
	traceOn   bool
	traceZero time.Time
	traceMu   sync.Mutex
)

func trace(format string, args ...any) {
	traceOnce.Do(func() {
		traceOn = os.Getenv("ORBIT_TRACE") != ""
		traceZero = time.Now()
	})
	if !traceOn {
		return
	}
	traceMu.Lock()
	defer traceMu.Unlock()
	fmt.Fprintf(os.Stderr, "[trace %s %6.1fms] %s\n", time.Now().Format("15:04:05.000"), float64(time.Since(traceZero).Microseconds())/1000, fmt.Sprintf(format, args...))
}
