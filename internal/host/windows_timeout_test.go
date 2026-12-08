//go:build windows

package host

import (
	"strings"
	"testing"
	"time"
)

// A hung command must not stall the caller: with a short CmdTimeout, Run returns a
// timeout error soon after the limit (WaitDelay stops it waiting on the output pipe).
func TestRunTimesOut(t *testing.T) {
	w := &Windows{CmdTimeout: 2 * time.Second}
	start := time.Now()
	_, code, err := w.Run("powershell.exe", "-NoProfile", "-Command", "Start-Sleep 30")
	took := time.Since(start)
	if err == nil || !strings.Contains(err.Error(), "timed out") || code != -1 {
		t.Fatalf("want a timeout error and code -1, got code %d err %v", code, err)
	}
	if took > 15*time.Second {
		t.Fatalf("Run took %s; it should give up shortly after the 2s limit", took)
	}
}
