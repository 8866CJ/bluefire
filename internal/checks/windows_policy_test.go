package checks

import (
	"errors"
	"testing"

	"bluefire/internal/check"
	"bluefire/internal/host"
)

type busyPolicy struct{ host.Host }

func (busyPolicy) PolicyGet(string, string) (string, error) { return "", errors.New("0x800106ba") }

// a failed Defender read (busy) must be Unknown, never Fail
func TestPolModuleReadErrorIsUnknown(t *testing.T) {
	f := host.NewFakeWindows(false)
	m := &polModule{domain: "defender", key: "pref:DisableRealtimeMonitoring", expect: "False"}
	c := &Ctx{Host: f, Stash: map[string]string{}}
	if st, _ := m.Check(c); st != check.Pass {
		t.Fatalf("fixed value: got %v want Pass", st)
	}
	c.Host = busyPolicy{f}
	if st, _ := m.Check(c); st != check.Unknown {
		t.Fatalf("read error: got %v want Unknown", st)
	}
}
