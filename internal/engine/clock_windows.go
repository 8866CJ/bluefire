//go:build windows

package engine

import (
	"strconv"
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

// BootID is the kernel's recorded boot time, which is constant for one boot.
func (sysClock) BootID() string {
	var info struct {
		BootTime, CurrentTime, TimeZoneBias int64
		TimeZoneID                          uint32
		Reserved                            uint32
		BootTimeBias, SleepTimeBias         uint64
	}
	var n uint32
	if err := windows.NtQuerySystemInformation(windows.SystemTimeOfDayInformation, unsafe.Pointer(&info), uint32(unsafe.Sizeof(info)), &n); err == nil && info.BootTime != 0 {
		return strconv.FormatInt(info.BootTime, 10)
	}
	// Fallback: boot time derived from the tick count, in 10-minute buckets.
	return "t" + strconv.FormatInt(time.Now().Add(-windows.DurationSinceBoot()).Unix()/600, 10)
}
