package invariants

import (
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	"bluefire/internal/check"
	"bluefire/internal/scenario"
)

// BF-S1..S4 and BF-C4. Differential oracle: for every shipped scenario, on
// several seeds:
//
//	A. a fresh build scores 0 with no penalty;
//	B. a competitor applies the independent fixer of every scored check that
//	   has one (fixers_test.go): each such check must pass, and no penalty
//	   may fire (a hardening step must never fine the player);
//	C. for the remaining scored checks the check's own Revert stands in for a
//	   fix; the real engine must then award the scenario maximum. A shortfall
//	   here means "not shown passable", reported, and a failure under BF_STRICT=1.
func TestOracleEveryScenarioIsPassable(t *testing.T) {
	typed, reverted, stuck := map[string]int{}, map[string]int{}, map[string]int{}
	for _, f := range scenarioFiles(t) {
		for _, seed := range oracleSeeds() {
			f, seed := f, seed
			t.Run(fmt.Sprintf("%s/seed%d", name(f), seed), func(t *testing.T) {
				b := buildImage(t, f, seed)
				e, clk := engineFor(t, b)
				if r := e.Tick(); r.Points != 0 || r.Penalties != 0 {
					t.Fatalf("A: a fresh build must score 0 with no penalty, got %+v", r.Totals)
				}
				cs := append([]scenario.CheckDef(nil), b.Res.Checks...)
				sort.SliceStable(cs, func(i, j int) bool { // answer forensics first: fixing earlier costs an ordering fine
					return strings.HasPrefix(cs[i].Type, "forensics.") && !strings.HasPrefix(cs[j].Type, "forensics.")
				})
				fixed := map[string]bool{}
				for _, c := range cs {
					if _, ty := b.module(c); ty.Penalty {
						continue
					}
					if fx, ok := fixers[c.Type]; ok {
						done, err := fx(b, c)
						if err != nil {
							t.Errorf("B: %s (%s): fixer failed: %v", c.ID, c.Type, err)
						}
						if done {
							fixed[c.ID] = true
							typed[c.Type]++
						}
					}
				}
				clk.advance(time.Minute)
				r := e.Tick()
				for _, a := range r.Awards {
					if fixed[a.ID] && a.State != check.Pass {
						t.Errorf("B: %s was fixed the way a competitor would, but is %v: %s", a.ID, a.State, a.Evidence)
					}
				}
				if r.Penalties != 0 {
					t.Errorf("B: fixing checks fined the player: %v", r.Lost)
				}
				// C
				for _, c := range cs {
					m, ty := b.module(c)
					if ty.Penalty || fixed[c.ID] {
						continue
					}
					if st, _ := m.Check(b.ctx(c.ID)); st == check.Pass {
						continue
					}
					um, _ := scenario.Module(&c, &b.Res.Facts)
					um.Revert(b.ctx(c.ID))
					reverted[c.Type]++
				}
				clk.advance(time.Minute)
				r = e.Tick()
				if r.Points != r.Max {
					for _, a := range r.Awards {
						if a.State != check.Pass {
							stuck[a.ID[:0]+typeOf(b, a.ID)]++
						}
					}
					msg := fmt.Sprintf("C: %d/%d points after typed fixes and reverts; penalties %d", r.Points, r.Max, r.Penalties)
					if strict() {
						t.Error(msg)
					} else {
						t.Log(msg)
					}
				}
			})
		}
	}
	t.Logf("fixed with an independent fixer: %v", typed)
	t.Logf("no independent fixer, undone by Revert instead: %v", reverted)
	t.Logf("still not passing after both: %v", stuck)
}

func typeOf(b *built, id string) string {
	for _, c := range b.Res.Checks {
		if c.ID == id {
			return c.Type
		}
	}
	return "?"
}
