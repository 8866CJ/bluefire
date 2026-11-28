// Package coverage measures a hardening script against a built image: which
// checks it fixed, which it missed, and which required things it broke.
package coverage

import (
	"fmt"
	"html"
	"sort"
	"strings"
	"time"

	"bluefire/internal/check"
	"bluefire/internal/engine"
	"bluefire/internal/host"
	"bluefire/internal/scenario"
	"bluefire/internal/seal"
)

type Row struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Title    string `json:"title"`
	Points   int    `json:"points"`
	Penalty  bool   `json:"penalty"`
	Before   string `json:"before"`
	After    string `json:"after"`
	Outcome  string `json:"outcome"` // fixed | missed | broke | kept | already | undone | unknown
	Evidence string `json:"evidence"`
	Fix      string `json:"fix"`
}

type Report struct {
	Image       string  `json:"image"`
	Script      string  `json:"script"`
	Exit        int     `json:"script_exit"`
	Seconds     float64 `json:"seconds"`
	Rows        []Row   `json:"rows"`
	Fixed       int     `json:"fixed"`
	Missed      int     `json:"missed"`
	Broke       int     `json:"broke"`
	Scorable    int     `json:"scorable"` // scored checks that were failing before the script ran
	ScoreBefore int     `json:"score_before"`
	ScoreAfter  int     `json:"score_after"`
	Max         int     `json:"max"`
}

func evaluate(b *seal.Bundle, h host.Host) (map[string]engine.Result, map[string]check.Desc) {
	res, descs := map[string]engine.Result{}, map[string]check.Desc{}
	for i := range b.Checks {
		c := &b.Checks[i]
		m, _ := scenario.Module(c, &b.Facts)
		if m == nil {
			res[c.ID] = engine.Result{State: check.Unknown, Evidence: "unknown check type"}
			continue
		}
		descs[c.ID] = m.Describe()
		st := b.Stash[c.ID]
		if st == nil {
			st = map[string]string{}
		}
		s, ev := m.Check(&check.Ctx{Host: h, Stash: st})
		res[c.ID] = engine.Result{State: s, Evidence: ev}
	}
	return res, descs
}

// Run evaluates every check, runs the script, and evaluates again.
func Run(b *seal.Bundle, h host.Host, name string, script func() (int, error)) (*Report, error) {
	before, descs := evaluate(b, h)
	start := time.Now()
	code, err := script()
	if err != nil {
		return nil, fmt.Errorf("running %s: %w", name, err)
	}
	after, _ := evaluate(b, h)
	r := &Report{Image: b.Name, Script: name, Exit: code, Seconds: time.Since(start).Seconds()}
	score := func(res map[string]engine.Result) engine.Totals {
		return engine.Summarize(engine.Score(b.Checks, b.Groups, descs, res), nil)
	}
	tb, ta := score(before), score(after)
	r.ScoreBefore, r.ScoreAfter, r.Max = tb.Points+tb.Penalties, ta.Points+ta.Penalties, ta.Max
	for _, c := range b.Checks {
		t := check.Lookup(c.Type)
		if t == nil {
			continue
		}
		bs, as := before[c.ID].State, after[c.ID].State
		row := Row{ID: c.ID, Type: c.Type, Title: descs[c.ID].Title, Points: c.Points, Penalty: t.Penalty,
			Before: bs.String(), After: as.String(), Evidence: after[c.ID].Evidence, Fix: descs[c.ID].Fix}
		switch {
		case as == check.Unknown:
			row.Outcome = "unknown"
		case t.Penalty && as == check.Fail && bs != check.Fail:
			row.Outcome = "broke"
			r.Broke++
		case t.Penalty:
			row.Outcome = "kept"
		case bs == check.Pass && as == check.Pass:
			row.Outcome = "already"
		case bs == check.Pass && as == check.Fail:
			row.Outcome = "undone"
			r.Scorable++
			r.Missed++
		case as == check.Pass:
			row.Outcome = "fixed"
			r.Scorable++
			r.Fixed++
		default:
			row.Outcome = "missed"
			r.Scorable++
			r.Missed++
		}
		r.Rows = append(r.Rows, row)
	}
	order := map[string]int{"broke": 0, "undone": 1, "missed": 2, "unknown": 3, "fixed": 4, "already": 5, "kept": 6}
	sort.SliceStable(r.Rows, func(i, j int) bool { return order[r.Rows[i].Outcome] < order[r.Rows[j].Outcome] })
	return r, nil
}

func (r *Report) pct() int {
	if r.Scorable == 0 {
		return 100
	}
	return 100 * r.Fixed / r.Scorable
}

// Text renders the report for a terminal.
func (r *Report) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Coverage of %s on %q\n", r.Script, r.Image)
	fmt.Fprintf(&b, "  script exit code %d, %.1fs\n  fixed %d of %d scored checks (%d%%), missed %d, broke %d required item(s)\n  score %d → %d of %d\n\n",
		r.Exit, r.Seconds, r.Fixed, r.Scorable, r.pct(), r.Missed, r.Broke, r.ScoreBefore, r.ScoreAfter, r.Max)
	label := map[string]string{"broke": "BROKE ", "undone": "UNDONE", "missed": "MISSED", "unknown": "??    ", "fixed": "fixed ", "already": "(was ok)", "kept": "kept  "}
	for _, row := range r.Rows {
		fmt.Fprintf(&b, "  %-8s %+4d  %-26s %s\n", label[row.Outcome], row.Points, row.ID, row.Title)
		if row.Outcome == "missed" || row.Outcome == "broke" || row.Outcome == "undone" || row.Outcome == "unknown" {
			fmt.Fprintf(&b, "                 now: %s\n                 fix: %s\n", row.Evidence, row.Fix)
		}
	}
	return b.String()
}

// HTML renders the report as a self-contained page.
func (r *Report) HTML() string {
	var b strings.Builder
	e := html.EscapeString
	b.WriteString(`<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Bluefire coverage</title><style>
body{font:15px/1.45 system-ui,sans-serif;margin:0;background:#f4f6fb;color:#14213d}main{max-width:1000px;margin:0 auto;padding:20px 16px}
@media (prefers-color-scheme:dark){body{background:#0d1424;color:#e8edf8}table{background:#151e33!important}td,th{border-color:#26324d!important}}
h1{font-size:1.4rem;border-bottom:3px solid #1f5eff;padding-bottom:8px}table{width:100%;border-collapse:collapse;background:#fff}td,th{border:1px solid #dfe4ee;padding:6px 9px;text-align:left;vertical-align:top}
.broke,.undone{color:#b3261e;font-weight:700}.missed{color:#8a5a00;font-weight:700}.fixed{color:#0b7a4b;font-weight:700}small{opacity:.75}.wrap{overflow-x:auto}</style></head><body><main>`)
	fmt.Fprintf(&b, "<h1>Coverage of %s</h1><p>Image: %s · script exit code %d · %.1fs</p><p><strong>Fixed %d of %d scored checks (%d%%)</strong>, missed %d, broke %d required item(s). Score %d → %d of %d.</p>",
		e(r.Script), e(r.Image), r.Exit, r.Seconds, r.Fixed, r.Scorable, r.pct(), r.Missed, r.Broke, r.ScoreBefore, r.ScoreAfter, r.Max)
	b.WriteString(`<div class="wrap"><table><tr><th>Result</th><th>Points</th><th>Check</th><th>State now</th><th>How to fix</th></tr>`)
	for _, row := range r.Rows {
		fmt.Fprintf(&b, `<tr><td class="%s">%s</td><td>%+d</td><td>%s<br><small>%s · %s</small></td><td>%s</td><td>%s</td></tr>`,
			row.Outcome, row.Outcome, row.Points, e(row.Title), e(row.ID), e(row.Type), e(row.Evidence), e(row.Fix))
	}
	b.WriteString("</table></div></main></body></html>\n")
	return b.String()
}
