//go:build freebsd

package engine

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

type sysClock struct{}

// SystemClock is the real clock of the machine.
func SystemClock() Clock { return sysClock{} }

func (sysClock) Wall() time.Time { return time.Now() }

// SinceBoot is CLOCK_UPTIME: FreeBSD's monotonic clock counted from boot.
func (sysClock) SinceBoot() time.Duration {
	var ts unix.Timespec
	if unix.ClockGettime(unix.CLOCK_UPTIME, &ts) != nil {
		return 0
	}
	return time.Duration(ts.Nano())
}

// Active is CLOCK_MONOTONIC. (FreeBSD's monotonic clocks both stop while the
// machine is suspended, which practice VMs never are.)
func (sysClock) Active() time.Duration {
	var ts unix.Timespec
	if unix.ClockGettime(unix.CLOCK_MONOTONIC, &ts) != nil {
		return sysClock{}.SinceBoot()
	}
	return time.Duration(ts.Nano())
}

// bootIDFile lives in /var/run, which rc.d/cleanvar empties at every boot.
// FreeBSD has no kernel boot id, and kern.boottime moves whenever the clock
// is stepped, so the first engine start of each boot writes a random one.
const bootIDFile = "/var/run/bluefire-boot-id"

func (sysClock) BootID() string {
	if b, err := os.ReadFile(bootIDFile); err == nil && len(strings.TrimSpace(string(b))) == 32 {
		return strings.TrimSpace(string(b))
	}
	r := make([]byte, 16)
	rand.Read(r)
	id := hex.EncodeToString(r)
	os.WriteFile(bootIDFile, []byte(id+"\n"), 0o600)
	return id
}
