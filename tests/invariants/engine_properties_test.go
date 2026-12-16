package invariants

import (
	"fmt"
	"math"
	"math/rand"
	"testing"

	"bluefire/internal/check"
	"bluefire/internal/engine"
	"bluefire/internal/scenario"
)

// BF-E1..E3, BF-C8, BF-S3. The reference model below is written from the
// scoring rules in docs/DESIGN.md and CyberPatriot practice (a fact scores
// once, a check locked behind a failing prerequisite scores nothing, an
// unknown result never moves points), not from engine.Score.

type refCheck struct {
	id       string
	penalty  bool
	points   int
	requires []string
	key      string
	state    check.State
}

func refScore(cs []refCheck) (points, penalties int) {
	by := map[string]refCheck{}
	for _, c := range cs {
		by[c.id] = c
	}
	var open func(id string, depth int) bool
	open = func(id string, depth int) bool {
		if depth > 64 {
			return false
		}
		for _, r := range by[id].requires {
			if _, ok := by[r]; ok && (by[r].state != check.Pass || !open(r, depth+1)) {
				return false
			}
		}
		return true
	}
	bestScored, bestPen := map[string]int{}, map[string]int{}
	for _, c := range cs {
		switch {
		case !c.penalty && c.state == check.Pass && open(c.id, 0):
			if c.points > bestScored[c.key] {
				bestScored[c.key] = c.points
			}
		case c.penalty && c.state == check.Fail:
			if -c.points > bestPen[c.key] {
				bestPen[c.key] = -c.points
			}
		}
	}
	for _, v := range bestScored {
		points += v
	}
	for _, v := range bestPen {
		penalties -= v
	}
	return
}

func randomChecks(r *rand.Rand) ([]refCheck, []scenario.CheckDef, map[string]check.Desc, map[string]engine.Result) {
	n := 1 + r.Intn(14)
	var ref []refCheck
	var defs []scenario.CheckDef
	descs := map[string]check.Desc{}
	res := map[string]engine.Result{}
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("c%d", i)
		pen := r.Intn(4) == 0
		pts := 1 + r.Intn(9)
		ty := "user.unauthorized"
		if pen {
			pts, ty = -pts, "user.authorized"
		}
		var req []string
		for j := 0; j < i && !pen; j++ {
			if r.Intn(5) == 0 {
				req = append(req, fmt.Sprintf("c%d", j))
			}
		}
		key := fmt.Sprintf("k%d", r.Intn(n+3)) // collisions are the point
		st := []check.State{check.Pass, check.Fail, check.Unknown}[r.Intn(3)]
		ref = append(ref, refCheck{id, pen, pts, req, key, st})
		defs = append(defs, scenario.CheckDef{ID: id, Type: ty, Points: pts, Requires: req})
		descs[id] = check.Desc{Title: id, Dedupe: key}
		res[id] = engine.Result{State: st}
	}
	return ref, defs, descs, res
}

func TestScoreMatchesReferenceModel(t *testing.T) {
	r := rand.New(rand.NewSource(20260101))
	for i := 0; i < 3000; i++ {
		ref, defs, descs, res := randomChecks(r)
		aw := engine.Score(defs, nil, descs, res)
		got := engine.Summarize(aw, nil)
		wp, wpen := refScore(ref)
		if got.Points != wp || got.Penalties != wpen {
			t.Fatalf("case %d: engine says %d points %d penalties, the rules say %d / %d\nchecks: %+v", i, got.Points, got.Penalties, wp, wpen, ref)
		}
		// idempotent: scoring the same results again changes nothing
		again := engine.Summarize(engine.Score(defs, nil, descs, res), nil)
		if again != got {
			t.Fatalf("case %d: scoring twice differs: %+v vs %+v", i, got, again)
		}
	}
}

// An Unknown result (the check could not run) never gains or loses points.
func TestUnknownNeverMovesPoints(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	for i := 0; i < 1500; i++ {
		_, defs, descs, res := randomChecks(r)
		for id := range res {
			res[id] = engine.Result{State: check.Unknown}
		}
		got := engine.Summarize(engine.Score(defs, nil, descs, res), nil)
		if got.Points != 0 || got.Penalties != 0 {
			t.Fatalf("all-unknown scored %+v", got)
		}
	}
}

// More passing never means fewer points (a competitor's fix must not cost points).
func TestFixingNeverLowersTheScore(t *testing.T) {
	r := rand.New(rand.NewSource(11))
	for i := 0; i < 2000; i++ {
		_, defs, descs, res := randomChecks(r)
		before := engine.Summarize(engine.Score(defs, nil, descs, res), nil)
		c := defs[r.Intn(len(defs))]
		if _, pen := check.Lookup(c.Type), check.Lookup(c.Type).Penalty; pen {
			continue
		}
		res[c.ID] = engine.Result{State: check.Pass}
		after := engine.Summarize(engine.Score(defs, nil, descs, res), nil)
		if after.Points < before.Points {
			t.Fatalf("case %d: passing %s lowered the score from %d to %d", i, c.ID, before.Points, after.Points)
		}
	}
}

// BF-S3: the maximum a scenario advertises must be reachable. With every
// scored check passing and every penalty check passing, the engine must award
// exactly Max.
func TestAdvertisedMaxIsReachable(t *testing.T) {
	for _, f := range scenarioFiles(t) {
		for _, seed := range seeds {
			res := load(t, f, seed)
			descs := map[string]check.Desc{}
			rs := map[string]engine.Result{}
			for i := range res.Checks {
				c := res.Checks[i]
				m, _ := scenario.Module(&c, &res.Facts)
				descs[c.ID] = m.Describe()
				rs[c.ID] = engine.Result{State: check.Pass}
			}
			got := engine.Summarize(engine.Score(res.Checks, res.Groups, descs, rs), nil)
			if got.Points != got.Max || got.Penalties != 0 {
				t.Errorf("%s seed %d: every check passes yet the engine awards %d of an advertised %d (some points can never be earned)", name(f), seed, got.Points, got.Max)
			}
			if got.Max != res.MaxPoints() {
				t.Errorf("%s seed %d: engine max %d != scenario max %d", name(f), seed, got.Max, res.MaxPoints())
			}
		}
	}
}

// Groups: the points of a group are fixed by how many of its members pass, never by the members' own values.
func TestGroupScoringMatchesRules(t *testing.T) {
	r := rand.New(rand.NewSource(31))
	for i := 0; i < 1500; i++ {
		n := 1 + r.Intn(7)
		var defs []scenario.CheckDef
		descs := map[string]check.Desc{}
		res := map[string]engine.Result{}
		ok := 0
		for j := 0; j < n; j++ {
			id := fmt.Sprintf("m%d", j)
			defs = append(defs, scenario.CheckDef{ID: id, Type: "user.unauthorized", Points: 1 + r.Intn(9), Group: "g"})
			descs[id] = check.Desc{Title: id, Dedupe: "k" + id}
			st := []check.State{check.Pass, check.Fail, check.Unknown}[r.Intn(3)]
			if st == check.Pass {
				ok++
			}
			res[id] = engine.Result{State: st}
		}
		pts := 3 + r.Intn(20)
		for _, mode := range []string{"proportional", "all_or_nothing"} {
			g := []scenario.Group{{ID: "g", Points: pts, Mode: mode}}
			got := engine.Summarize(engine.Score(defs, g, descs, res), nil)
			want := 0
			switch {
			case mode == "all_or_nothing" && ok == n:
				want = pts
			case mode == "proportional":
				want = int(math.Floor(float64(pts)*float64(ok)/float64(n) + 0.5))
			}
			if got.Points != want || got.Max != pts {
				t.Fatalf("case %d %s: %d of %d members pass, group worth %d: engine says %d points / max %d, the rules say %d / %d", i, mode, ok, n, pts, got.Points, got.Max, want, pts)
			}
		}
	}
}
