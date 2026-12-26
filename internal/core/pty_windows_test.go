//go:build windows

package core

import (
	"strings"
	"testing"
	"time"
)

// TestPTYWaitExitCode runs a tiny command in ConPTY and checks Wait reports
// its exit code. If ConPTY is unavailable in this environment the test is
// skipped rather than failed.
func TestPTYWaitExitCode(t *testing.T) {
	var out strings.Builder
	pty, err := StartPTY(`cmd.exe /C exit 7`, "", 40, 10, nil, func(b []byte) {
		out.Write(b)
	})
	if err != nil {
		t.Skipf("ConPTY unavailable: %v", err)
	}
	if pty == nil {
		t.Fatal("StartPTY returned nil PTY without error")
	}
	go func() {
		// Drain any pending output; Done closes when the reader finishes.
		<-pty.Done()
	}()
	type result struct{ code int }
	ch := make(chan result, 1)
	go func() { ch <- result{pty.Wait()} }()
	select {
	case r := <-ch:
		if r.code != 7 {
			t.Fatalf("Wait exit code = %d, want 7", r.code)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("PTY.Wait did not return")
	}
	_ = pty.Close()
}
