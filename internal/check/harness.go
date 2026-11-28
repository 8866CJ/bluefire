package check

import (
	"fmt"

	"bluefire/internal/host"
	"bluefire/internal/rng"
)

// Lifecycle runs one fixture through the full module contract on h:
//
//	scored:  Inject → Check=Fail → Fix   → Check=Pass → Revert
//	penalty: Inject → Check=Pass → Break → Check=Fail → [Restore → Check=Pass] → Revert
//
// snapshot, when not nil, must return a canonical dump of the host; Revert is
// then required to restore the pre-Inject state exactly.
func Lifecycle(t *Type, fx Fixture, h host.Host, snapshot func() string) (err error) {
	facts := fx.Facts
	if facts == nil {
		facts = DefaultFacts(h.OS())
	} else if facts.OS == "" {
		c := *facts
		c.OS, c.BindAddr = h.OS(), "127.0.0.1"
		facts = &c
	}
	if fx.Setup != nil {
		if err := fx.Setup(h); err != nil {
			return fmt.Errorf("setup: %w", err)
		}
	}
	params := t.WithDefaults(fx.Params)
	if t.Validate != nil {
		if msgs := t.Validate(params, facts); len(msgs) > 0 {
			return fmt.Errorf("fixture fails its own Validate: %v", msgs)
		}
	}
	m := t.New(params, facts)
	d := m.Describe()
	if d.Title == "" || d.Fix == "" || d.Dedupe == "" || len(d.Changes) == 0 {
		return fmt.Errorf("describe: Title, Fix, Dedupe and Changes are all required (got %+v)", d)
	}
	before := ""
	if snapshot != nil {
		before = snapshot()
	}
	c := &Ctx{Host: h, Stash: map[string]string{}, Rand: rng.New(1).Stream("fixture/" + t.Name + "/" + fx.Name)}
	reverted := false
	defer func() {
		if !reverted {
			if rerr := m.Revert(c); rerr != nil && err == nil {
				err = fmt.Errorf("revert (cleanup): %w", rerr)
			}
		}
	}()
	if snapshot != nil {
		// First, the plain undo: Inject then Revert with nothing in between must
		// leave the machine exactly as it was.
		pre := &Ctx{Host: h, Stash: map[string]string{}, Rand: rng.New(1).Stream("fixture/" + t.Name + "/" + fx.Name)}
		if err := m.Inject(pre); err != nil {
			return fmt.Errorf("inject: %w", err)
		}
		if err := m.Revert(pre); err != nil {
			return fmt.Errorf("revert straight after inject: %w", err)
		}
		if after := snapshot(); after != before {
			return fmt.Errorf("revert straight after inject did not restore the host:\n%s", diff(before, after))
		}
	}
	if err := m.Inject(c); err != nil {
		return fmt.Errorf("inject: %w", err)
	}
	// The engine rebuilds modules from sealed params and the stash; do the same
	// here so a module that keeps state in struct fields fails the harness.
	sealed := params
	if t.Seal != nil {
		sealed = t.Seal(params)
	}
	m = t.New(sealed, facts)
	c.Rand = nil

	first, second, act, verb := Fail, Pass, fx.Fix, "fix"
	if t.Penalty {
		first, second, act, verb = Pass, Fail, fx.Break, "break"
	}
	if st, ev := m.Check(c); st != first {
		return fmt.Errorf("after inject: want %v, got %v (%s)", first, st, ev)
	} else if ev == "" {
		return fmt.Errorf("after inject: check returned no evidence")
	}
	if err := act(h); err != nil {
		return fmt.Errorf("%s: %w", verb, err)
	}
	if st, ev := m.Check(c); st != second {
		return fmt.Errorf("after %s: want %v, got %v (%s)", verb, second, st, ev)
	} else if ev == "" {
		return fmt.Errorf("after %s: check returned no evidence", verb)
	}
	if t.Penalty && fx.Restore != nil {
		if err := fx.Restore(h); err != nil {
			return fmt.Errorf("restore: %w", err)
		}
		if st, ev := m.Check(c); st != Pass {
			return fmt.Errorf("after restore: want pass, got %v (%s)", st, ev)
		}
	}
	reverted = true
	if err := m.Revert(c); err != nil {
		return fmt.Errorf("revert: %w", err)
	}
	// Revert must be idempotent: the build tool may call it twice.
	if err := m.Revert(c); err != nil {
		return fmt.Errorf("second revert: %w", err)
	}
	if snapshot != nil && !fx.KeepsFix {
		if after := snapshot(); after != before {
			return fmt.Errorf("revert did not restore the host:\n%s", diff(before, after))
		}
	}
	return nil
}

func diff(a, b string) string {
	am, bm := map[string]bool{}, map[string]bool{}
	al, bl := splitLines(a), splitLines(b)
	for _, l := range al {
		am[l] = true
	}
	for _, l := range bl {
		bm[l] = true
	}
	out := ""
	for _, l := range al {
		if !bm[l] {
			out += "  - " + l + "\n"
		}
	}
	for _, l := range bl {
		if !am[l] {
			out += "  + " + l + "\n"
		}
	}
	return out
}

func splitLines(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return out
}
