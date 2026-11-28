//go:build linux

package engine

import (
	"os"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

type sysClock struct{}

// SystemClock is the real clock of the machine.
func SystemClock() Clock { return sysClock{} }

func (sysClock) Wall() time.Time { return time.Now() }

func (sysClock) SinceBoot() time.Duration {
	b, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0
	}
	f, _ := strconv.ParseFloat(strings.Fields(string(b))[0], 64)
	return time.Duration(f * float64(time.Second))
}

// Active is CLOCK_MONOTONIC, which stops while the machine is suspended.
func (sysClock) Active() time.Duration {
	var ts unix.Timespec
	if unix.ClockGettime(unix.CLOCK_MONOTONIC, &ts) != nil {
		return sysClock{}.SinceBoot()
	}
	return time.Duration(ts.Nano())
}

func (sysClock) BootID() string {
	b, _ := os.ReadFile("/proc/sys/kernel/random/boot_id")
	return strings.TrimSpace(string(b))
}
