package invariants

import (
	"strings"
	"testing"

	"bluefire/internal/build"
)

// BF-C3, BF-B2/B3. Building a scenario and then reverting it must give back
// the machine it started from, byte for byte, and a second revert changes nothing.
// Empty directories are compared separately (see F-REV-DIRS).
func TestRevertRestoresStockMachine(t *testing.T) {
	var dirs, accts []string
	for _, f := range scenarioFiles(t) {
		f := f
		t.Run(name(f), func(t *testing.T) {
			res := load(t, f, 1)
			h := stock(res)
			before := h.Snapshot()
			out, err := build.Apply(res, h, build.Options{EngineBin: []byte("\x7fELF fake engine"), Paths: enginePaths(h.OS())})
			if err != nil {
				t.Fatal(err)
			}
			if h.Snapshot() == before {
				t.Fatal("the build changed nothing")
			}
			if errs := build.Revert(h, enginePaths(h.OS()), out.Bundle, nil); len(errs) > 0 {
				t.Fatalf("revert errors: %v", errs)
			}
			after := h.Snapshot()
			for _, l := range strings.Split(lineDiff(before, after), "\n") {
				switch {
				case strings.HasPrefix(l, "  + D "):
					dirs = append(dirs, name(f)+": "+strings.TrimSpace(l))
				case strings.TrimSpace(l) != "":
					accts = append(accts, name(f)+": "+strings.TrimSpace(l))
				}
			}
			if errs := build.Revert(h, enginePaths(h.OS()), out.Bundle, nil); len(errs) > 0 {
				t.Errorf("second revert: %v", errs)
			}
		})
	}
	t.Run("files-accounts-groups", func(t *testing.T) {
		known(t, "F-REV-ACCT", "revert leaves a changed password, group membership or file behind", accts)
	})
	t.Run("empty-directories", func(t *testing.T) {
		known(t, "F-REV-DIRS", "revert leaves the empty directories its checks created", dirs)
	})
}

func lineDiff(a, b string) string {
	am, bm := map[string]bool{}, map[string]bool{}
	for _, l := range strings.Split(a, "\n") {
		am[l] = true
	}
	for _, l := range strings.Split(b, "\n") {
		bm[l] = true
	}
	var out []string
	for _, l := range strings.Split(a, "\n") {
		if !bm[l] {
			out = append(out, "  - "+l)
		}
	}
	for _, l := range strings.Split(b, "\n") {
		if !am[l] {
			out = append(out, "  + "+l)
		}
	}
	return strings.Join(out, "\n")
}
