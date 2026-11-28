// Package engine is the scoring engine: it evaluates checks, applies the
// scoring rules, detects tampering and writes the report.
package engine

import (
	"math"
	"sort"

	"bluefire/internal/check"
	"bluefire/internal/scenario"
)

// Result is the outcome of one check on one tick.
type Result struct {
	State    check.State `json:"state"`
	Evidence string      `json:"evidence"`
}

// Award is what one check (or group) is worth right now.
type Award struct {
	ID       string      `json:"id"`
	Title    string      `json:"title"`
	Type     string      `json:"type"`
	Points   int         `json:"points"`  // awarded now (negative for an active penalty)
	Value    int         `json:"value"`   // what it is worth when it counts
	Penalty  bool        `json:"penalty"` // a "don't break it" check
	State    check.State `json:"state"`
	Locked   bool        `json:"locked,omitempty"`  // prerequisites not met
	Deduped  bool        `json:"deduped,omitempty"` // another check scored the same fact
	Group    string      `json:"group,omitempty"`
	IsGroup  bool        `json:"is_group,omitempty"`
	Evidence string      `json:"evidence"`
	Fix      string      `json:"fix,omitempty"`
}

// Score applies the scoring rules to one set of results. It is a pure
// function: same inputs, same awards.
func Score(checks []scenario.CheckDef, groups []scenario.Group, descs map[string]check.Desc, res map[string]Result) []Award {
	byID := map[string]*scenario.CheckDef{}
	for i := range checks {
		byID[checks[i].ID] = &checks[i]
	}
	pass := func(id string) bool { return res[id].State == check.Pass }
	// A check is unlocked when everything it requires passes and is itself unlocked.
	memo := map[string]bool{}
	var unlocked func(id string, depth int) bool
	unlocked = func(id string, depth int) bool {
		if v, ok := memo[id]; ok {
			return v
		}
		ok := true
		if c := byID[id]; c != nil && depth < 64 {
			for _, r := range c.Requires {
				if byID[r] != nil && (!pass(r) || !unlocked(r, depth+1)) {
					ok = false
				}
			}
		}
		memo[id] = ok
		return ok
	}

	var out []Award
	for i := range checks {
		c := &checks[i]
		d := descs[c.ID]
		t := check.Lookup(c.Type)
		a := Award{ID: c.ID, Title: d.Title, Type: c.Type, Value: c.Points, Penalty: t != nil && t.Penalty,
			State: res[c.ID].State, Evidence: res[c.ID].Evidence, Group: c.Group, Fix: d.Fix}
		if a.Penalty {
			if a.State == check.Fail {
				a.Points = c.Points
			}
		} else {
			a.Locked = !unlocked(c.ID, 0)
			if a.State == check.Pass && !a.Locked && c.Group == "" {
				a.Points = c.Points
			}
		}
		out = append(out, a)
	}

	// Dedupe: one fact scores once. The highest-valued passing check keeps its points.
	// The same holds for penalties: one mistake is charged once (the largest).
	for _, penalty := range []bool{false, true} {
		best := map[string]int{}
		for i := range out {
			a := &out[i]
			active := a.State == check.Pass && !a.Locked
			if penalty {
				active = a.State == check.Fail
			}
			if a.Penalty != penalty || !active || a.Deduped {
				continue
			}
			keys := descs[a.ID].Keys()
			clash := -1
			for _, k := range keys {
				if j, seen := best[k]; seen && !(out[j].Group != "" && out[j].Group == a.Group) {
					clash = j
					break
				}
			}
			if clash < 0 {
				for _, k := range keys {
					if _, seen := best[k]; !seen {
						best[k] = i
					}
				}
				continue
			}
			loser, winner := a, clash
			if abs(a.Points) > abs(out[clash].Points) {
				loser, winner = &out[clash], i
			}
			loser.Points, loser.Deduped = 0, true
			for _, k := range append(keys, descs[out[clash].ID].Keys()...) {
				if j, seen := best[k]; !seen || j == clash || j == i {
					best[k] = winner
				}
			}
		}
	}

	for _, g := range groups {
		total, ok := 0, 0
		for _, a := range out {
			if a.Group == g.ID {
				total++
				if a.State == check.Pass && !a.Locked && !a.Deduped {
					ok++
				}
			}
		}
		ga := Award{ID: "group:" + g.ID, Title: g.Title, Type: "group", Value: g.Points, IsGroup: true, State: check.Fail}
		if ga.Title == "" {
			ga.Title = "Group " + g.ID
		}
		if total > 0 {
			switch g.Mode {
			case "all_or_nothing":
				if ok == total {
					ga.Points = g.Points
				}
			default:
				ga.Points = int(math.Round(float64(g.Points) * float64(ok) / float64(total)))
			}
			if ok == total {
				ga.State = check.Pass
			}
		}
		ga.Evidence = itoa(ok) + " of " + itoa(total) + " parts complete"
		out = append(out, ga)
	}
	return out
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b []byte
	for ; n > 0; n /= 10 {
		b = append([]byte{byte('0' + n%10)}, b...)
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}

// Totals summarizes a set of awards.
type Totals struct {
	Points    int `json:"points"`    // sum of positive awards
	Penalties int `json:"penalties"` // sum of negative awards and fines (a negative number)
	Found     int `json:"found"`     // scored checks currently counted
	Scored    int `json:"scored"`    // scored checks in the image
	Max       int `json:"max"`
}

func Summarize(awards []Award, fines []Fine) Totals {
	var t Totals
	for _, a := range awards {
		switch {
		case a.IsGroup:
			t.Points += a.Points
			t.Max += a.Value
		case a.Penalty:
			t.Penalties += a.Points
		default:
			t.Scored++
			if a.State == check.Pass && !a.Locked && !a.Deduped {
				t.Found++
			}
			t.Points += a.Points
			if a.Group == "" {
				t.Max += a.Value
			}
		}
	}
	for _, f := range fines {
		t.Penalties -= f.Points
	}
	return t
}

func sortEvents(ev []Event) {
	sort.SliceStable(ev, func(i, j int) bool { return ev[i].Seq < ev[j].Seq })
}
