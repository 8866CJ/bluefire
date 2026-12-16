package checks

import (
	"testing"

	"bluefire/internal/check"
	"bluefire/internal/host"
)

func fakeFor(os string) *host.Fake {
	if os == "windows" {
		return host.NewFakeWindows(false)
	}
	if os == "freebsd" {
		return host.NewFakeFreeBSD()
	}
	return host.NewFakeLinux("ubuntu", "22.04")
}

// TestLifecycleAllTypes runs every fixture of every registered type through
// inject → check → fix/break → check → revert on the fake host and requires
// revert to restore the machine exactly.
func TestLifecycleAllTypes(t *testing.T) {
	n := 0
	for _, ty := range check.Types() {
		for _, fx := range ty.Fixtures {
			for _, os := range ty.OS {
				if fx.OS != "" && fx.OS != os {
					continue
				}
				n++
				t.Run(ty.Name+"/"+fx.Name+"/"+os, func(t *testing.T) {
					h := fakeFor(os)
					if err := check.Lifecycle(ty, fx, h, h.Snapshot); err != nil {
						t.Fatal(err)
					}
				})
			}
		}
		covered := map[string]bool{}
		for _, fx := range ty.Fixtures {
			if fx.OS == "" {
				for _, o := range ty.OS {
					covered[o] = true
				}
			}
			covered[fx.OS] = true
		}
		for _, o := range ty.OS {
			if !covered[o] {
				t.Errorf("%s claims to support %s but has no fixture for it", ty.Name, o)
			}
		}
	}
	t.Logf("%d lifecycle runs over %d types", n, len(check.Types()))
}
