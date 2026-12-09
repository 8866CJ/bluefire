//go:build windows

package engine

import (
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type sysClock struct{}

// SystemClock is the real clock of the machine.
func SystemClock() Clock { return sysClock{} }

func (sysClock) Wall() time.Time          { return time.Now() }
func (sysClock) SinceBoot() time.Duration { return windows.DurationSinceBoot() }

// Active is the unbiased interrupt time: it does not advance during sleep.
func (sysClock) Active() time.Duration {
	var t uint64
	if r, _, _ := procUnbiased.Call(uintptr(unsafe.Pointer(&t))); r == 0 {
		return windows.DurationSinceBoot()
	}
	return time.Duration(t) * 100
}

var procUnbiased = windows.NewLazySystemDLL("kernel32.dll").NewProc("QueryUnbiasedInterruptTime")

// BootID is constant on Windows. The kernel's boot time moves when the system clock is stepped
// (w32time, VMware Tools) and Fast Startup does not change it, so it cannot tell boots apart;
// the engine uses the monotonic counters going backwards instead.
func (sysClock) BootID() string { return "win" }
