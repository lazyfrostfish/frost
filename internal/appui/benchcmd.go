package appui

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"orbit/internal/orbit"

	"github.com/egoist/mygo/ui/editor"
)

// RunBench executes the Phase 0 headless benchmark suite (service bootstrap,
// project search, 100 MB file open, editor buffer construction and input
// latency) and prints a report. Windowed UI metrics are recorded separately
// with ORBIT_TRACE=1.
func RunBench(out io.Writer) error {
	tmp, err := os.MkdirTemp("", "orbit-bench-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	proj := filepath.Join(tmp, "medium")
	line := "var filler = \"abcdefghijklmnopqrstuvwxyz\"\n"
	for i := 0; i < 1000; i++ {
		dir := filepath.Join(proj, "pkg", fmt.Sprintf("dir%02d", i/25))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		body := strings.Repeat(line, 80) + "// needle\n"
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("file%03d.go", i)), []byte(body), 0o644); err != nil {
			return err
		}
	}

	runtime.GC()
	var before runtime.MemStats
	runtime.ReadMemStats(&before)

	svc := orbit.New()
	svc.SetUserDataDir(tmp)
	t0 := time.Now()
	if _, err := svc.OpenProject(proj); err != nil {
		return err
	}
	st := svc.Bootstrap()
	bootstrapMs := float64(time.Since(t0).Microseconds()) / 1000
	runtime.GC()
	var afterProject runtime.MemStats
	runtime.ReadMemStats(&afterProject)

	t0 = time.Now()
	hits := svc.SearchWith("needle", orbit.SearchOptions{})
	searchMs := float64(time.Since(t0).Microseconds()) / 1000

	// Build a 100 MB text file in 1 MB writes.
	chunk := strings.Repeat("0123456789abcdefghijklmnopqrstuvwxyz\n", 1<<20/37+1)[:1<<20]
	bigPath := filepath.Join(tmp, "big-100mb.log")
	f, err := os.Create(bigPath)
	if err != nil {
		return err
	}
	for i := 0; i < 100; i++ {
		if _, err := f.WriteString(chunk); err != nil {
			f.Close()
			return err
		}
	}
	if err := f.Close(); err != nil {
		return err
	}

	t0 = time.Now()
	info, err := svc.ReadFile(bigPath)
	readMs := float64(time.Since(t0).Microseconds()) / 1000
	if err != nil {
		return err
	}
	displayText, truncated := largeFileText(info.Text)
	t0 = time.Now()
	bigBuf := editor.NewBuffer(displayText)
	bufMs := float64(time.Since(t0).Microseconds()) / 1000
	runtime.GC()
	var afterBig runtime.MemStats
	runtime.ReadMemStats(&afterBig)

	// Input latency: 100 insert+delete pairs in a typical 4000-line buffer.
	small := editor.NewBuffer(strings.Repeat("func run() { println(\"orbit\") }\n", 4000))
	off := small.Len()
	start := time.Now()
	for i := 0; i < 100; i++ {
		small.Edit(editor.Edit{Start: off, End: off, Text: "x"})
		small.Edit(editor.Edit{Start: off, End: off + 1, Text: ""})
	}
	inputUs := float64(time.Since(start).Microseconds()) / 200

	fmt.Fprintf(out, "Orbit Phase 0 headless benchmark (%s/%s)\n", runtime.GOOS, runtime.GOARCH)
	fmt.Fprintf(out, "  Medium project: 1000 Go files (~%.1f KB each)\n", float64(len(line)*80)/1024)
	fmt.Fprintf(out, "  Tree/Bootstrap: %.1f ms (top-level=%d, files=%d)\n", bootstrapMs, len(st.Tree), countTreeFiles(st.Tree))
	fmt.Fprintf(out, "  Search (1000 files): %.1f ms (hits=%d)\n", searchMs, len(hits))
	fmt.Fprintf(out, "  Heap after project open: %.1f MB\n", float64(afterProject.HeapAlloc-before.HeapAlloc)/(1<<20))
	fmt.Fprintf(out, "  100 MB file read: %.1f ms (large=%v, preview truncated=%v)\n", readMs, info.Large, truncated)
	fmt.Fprintf(out, "  Editor buffer create (preview): %.1f ms (open total %.1f ms)\n", bufMs, readMs+bufMs)
	fmt.Fprintf(out, "  Heap after 100 MB open: %.1f MB\n", float64(afterBig.HeapAlloc-afterProject.HeapAlloc)/(1<<20))
	fmt.Fprintf(out, "  Buffer edit latency (4000 lines): %.1f us/edit\n", inputUs)
	_ = bigBuf
	return nil
}

func countTreeFiles(entries []orbit.TreeEntry) int {
	n := 0
	for _, e := range entries {
		if e.Dir {
			n += countTreeFiles(e.Children)
		} else {
			n++
		}
	}
	return n
}
