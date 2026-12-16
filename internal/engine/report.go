package engine

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"strings"
	"time"

	"bluefire/internal/check"
)

// Line is one row of the report.
type Line struct {
	Title  string `json:"title"`
	Points int    `json:"points"`
}

// Report is the score at one moment.
type Report struct {
	Image     string    `json:"image"`
	Scenario  string    `json:"scenario"`
	Team      string    `json:"team"`
	Instance  string    `json:"instance"`
	Generated time.Time `json:"generated"`
	Elapsed   int64     `json:"elapsed"`
	TimeLimit int       `json:"time_limit"` // minutes, 0 = none
	Seq       int       `json:"seq"`
	Totals
	Gained   []Line  `json:"gained"`
	Lost     []Line  `json:"lost"` // active penalties and fines
	Flags    []Flag  `json:"flags"`
	History  []Point `json:"history"`
	Port     int     `json:"port"`
	Board    string  `json:"board,omitempty"`     // scoreboard status line
	Waiting  bool    `json:"waiting,omitempty"`   // start_button image whose round has not started
	TeamMode string  `json:"team_mode,omitempty"` // off | optional | required
	TimeUp   bool    `json:"time_up,omitempty"`   // time_limit reached: the score is final
	Ended    bool    `json:"ended,omitempty"`     // the round was ended on the review page: the score is final
	Review   bool    `json:"review,omitempty"`    // the image has a review page with an answer key
	// Debug data: never rendered in the competitor report.
	Awards []Award `json:"-"`
	Events []Event `json:"-"`
}

// WritePlaceholderReport gives the desktop shortcut something to open before the first scoring
// pass finishes (minutes on Windows). It refreshes itself; the first real report replaces it.
func (e *Engine) WritePlaceholderReport() {
	if _, err := os.Stat(e.Paths.Report); err == nil {
		return
	}
	writeAtomic(e.Paths.Report, []byte(`<!DOCTYPE html><html><head><meta charset="utf-8"><meta http-equiv="refresh" content="15"><title>Bluefire Score Report</title></head>`+
		`<body style="font:18px system-ui,sans-serif;margin:60px auto;max-width:640px;text-align:center"><h1>Bluefire is scoring this image for the first time</h1>`+
		`<p>This takes a few minutes. This page refreshes on its own and shows your score when it is ready.</p></body></html>`), 0o644)
}

// Port is the loopback port of the control page.
func (e *Engine) Port() int { return e.port() }

func (e *Engine) port() int {
	if p := e.Bundle.Engine.ReportPort; p > 0 {
		return p
	}
	return 8640
}

func (e *Engine) report(awards []Award, tot Totals, now time.Time) *Report {
	s := e.state
	r := &Report{Image: e.Bundle.Name, Scenario: e.Bundle.ScenarioID, Team: s.Team, Instance: s.Instance, Generated: now, Elapsed: s.Elapsed,
		TimeLimit: e.Bundle.Engine.TimeLimit, Seq: s.Seq, Totals: tot, Flags: append([]Flag(nil), s.Flags...),
		History: append([]Point(nil), s.History...), Port: e.port(), Awards: awards, Events: append([]Event(nil), s.Events...)}
	r.Board = e.board
	r.TeamMode = e.TeamMode()
	r.Waiting = e.Bundle.Engine.StartButton && !s.RoundStarted
	if r.TimeUp = s.TimeUp; r.TimeUp && r.TimeLimit > 0 {
		r.Elapsed = min(r.Elapsed, int64(r.TimeLimit)*60)
	}
	if r.Ended = s.Ended; r.Ended {
		r.Elapsed = min(r.Elapsed, s.EndedElapsed)
	}
	r.Review = len(e.Bundle.Review) > 0
	for _, a := range awards {
		switch {
		case a.Points > 0 && a.IsGroup:
			r.Gained = append(r.Gained, Line{fmt.Sprintf("%s (%s)", a.Title, a.Evidence), a.Points})
		case a.Points > 0:
			r.Gained = append(r.Gained, Line{a.Title, a.Points})
		case a.Points < 0:
			r.Lost = append(r.Lost, Line{a.Title, a.Points})
		case a.Group != "" && a.State == check.Pass && !a.Locked:
			r.Gained = append(r.Gained, Line{a.Title + " (part of a group)", 0})
		}
	}
	for _, f := range s.finesNow() {
		title := "Penalty"
		switch f.Kind {
		case "ordering":
			title = "A change was made before the forensics question that depended on it was answered"
		case "engine-stopped":
			title = "The scoring engine was stopped"
		}
		r.Lost = append(r.Lost, Line{title, -f.Points})
	}
	return r
}

func fmtDur(sec int64) string {
	return fmt.Sprintf("%d:%02d:%02d", sec/3600, sec%3600/60, sec%60)
}

var flagText = map[string]string{
	"engine-stopped":   "The scoring engine was stopped for a while",
	"clock-rollback":   "The system clock was set back",
	"time-jump":        "The system clock jumped (clock change or snapshot revert)",
	"integrity":        "The scoring engine was modified",
	"state-tamper":     "The saved score was modified and has been recomputed",
	"state-write":      "The score could not be saved",
	"snapshot-revert":  "The scoreboard saw this image go back to an earlier state",
	"answers-revealed": "The round was ended early to see the answers",
}

func spark(h []Point) template.HTML {
	if len(h) < 2 {
		return ""
	}
	minS, maxS, maxT := h[0].Score, h[0].Score, h[len(h)-1].Elapsed
	for _, p := range h {
		minS, maxS = min(minS, p.Score), max(maxS, p.Score)
	}
	if maxS == minS {
		maxS++
	}
	if maxT == 0 {
		maxT = 1
	}
	var b strings.Builder
	b.WriteString(`<svg viewBox="0 0 600 90" preserveAspectRatio="none" role="img" aria-label="Score over time"><polyline fill="none" stroke="currentColor" stroke-width="2" points="`)
	px, py := 0.0, 0.0
	for i, p := range h {
		x := 4 + 592*float64(p.Elapsed)/float64(maxT)
		y := 84 - 78*float64(p.Score-minS)/float64(maxS-minS)
		if i > 0 {
			fmt.Fprintf(&b, "%.1f,%.1f ", x, py) // step line: score holds until it changes
		}
		fmt.Fprintf(&b, "%.1f,%.1f ", x, y)
		px, py = x, y
	}
	_ = px
	b.WriteString(`"/></svg>`)
	return template.HTML(b.String())
}

var reportTmpl = template.Must(template.New("r").Funcs(template.FuncMap{
	"dur": fmtDur, "flag": func(k string) string {
		if t, ok := flagText[k]; ok {
			return t
		}
		return k
	},
	"neg": func(n int) int { return -n }, "spark": spark,
	"state": func(s check.State) string { return s.String() },
	"remaining": func(r *Report) string {
		left := int64(r.TimeLimit)*60 - r.Elapsed
		if left <= 0 {
			return "time is up"
		}
		return fmtDur(left) + " left"
	},
}).Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
{{if not .Debug}}<meta http-equiv="refresh" content="30">{{end}}
<title>Bluefire Score Report</title>
<style>
:root{--bg:#f4f6fb;--card:#fff;--ink:#14213d;--mute:#5b6781;--line:#dfe4ee;--accent:#1f5eff;--good:#0b7a4b;--bad:#b3261e;--warn:#8a5a00;--warnbg:#fff4d6}
@media (prefers-color-scheme:dark){:root{--bg:#0d1424;--card:#151e33;--ink:#e8edf8;--mute:#9aa7c2;--line:#26324d;--accent:#7aa2ff;--good:#4fd39a;--bad:#ff8a80;--warn:#ffd27a;--warnbg:#3a2e10}}
*{box-sizing:border-box}body{margin:0;background:var(--bg);color:var(--ink);font:16px/1.5 system-ui,-apple-system,"Segoe UI",Roboto,Ubuntu,sans-serif}
main{max-width:860px;margin:0 auto;padding:24px 16px 48px}
header{display:flex;align-items:baseline;justify-content:space-between;flex-wrap:wrap;gap:8px;border-bottom:3px solid var(--accent);padding-bottom:12px}
h1{font-size:1.5rem;margin:0;letter-spacing:-.01em}h1 span{color:var(--accent)}
h2{font-size:1rem;text-transform:uppercase;letter-spacing:.08em;color:var(--mute);margin:28px 0 8px}
.sub{color:var(--mute);font-size:.9rem}
.stats{display:grid;grid-template-columns:repeat(auto-fit,minmax(170px,1fr));gap:12px;margin-top:20px}
.stat{background:var(--card);border:1px solid var(--line);border-radius:10px;padding:14px 16px}
.stat b{display:block;font-size:1.9rem;line-height:1.1;font-variant-numeric:tabular-nums}.stat small{color:var(--mute)}
.stat.pen b{color:var(--bad)}
ul{list-style:none;margin:0;padding:0;background:var(--card);border:1px solid var(--line);border-radius:10px}
li{display:flex;justify-content:space-between;gap:16px;padding:10px 16px;border-top:1px solid var(--line)}li:first-child{border-top:0}
li .p{font-weight:600;white-space:nowrap;font-variant-numeric:tabular-nums}.gain .p{color:var(--good)}.loss .p{color:var(--bad)}
.empty{color:var(--mute);padding:14px 16px;background:var(--card);border:1px dashed var(--line);border-radius:10px}
.flags{background:var(--warnbg);color:var(--warn);border-radius:10px;padding:12px 16px;margin-top:20px}.flags p{margin:2px 0}
.chart{background:var(--card);border:1px solid var(--line);border-radius:10px;padding:8px;color:var(--accent)}.chart svg{display:block;width:100%;height:90px}
footer{margin-top:28px;color:var(--mute);font-size:.85rem}a{color:var(--accent)}
table{width:100%;border-collapse:collapse;background:var(--card);font-size:.85rem}td,th{border:1px solid var(--line);padding:6px 8px;text-align:left;vertical-align:top}
.pass{color:var(--good)}.fail{color:var(--bad)}.scroll{overflow-x:auto}
</style></head><body><main>
<header><h1><span>Bluefire</span> Score Report</h1><div class="sub">{{.R.Image}}{{if .R.Team}} · Team {{.R.Team}}{{end}} · Last updated {{.R.Generated.Format "15:04:05"}}</div></header>
<div class="stats">
<div class="stat"><b>{{.Score}}</b><small>points out of {{.R.Max}}</small></div>
<div class="stat"><b>{{.R.Found}} out of {{.R.Scored}}</b><small>scored vulnerabilities found</small></div>
<div class="stat pen"><b>{{.R.Penalties}}</b><small>penalty points</small></div>
<div class="stat"><b>{{dur .R.Elapsed}}</b><small>round time</small></div>
{{if .R.TimeLimit}}<div class="stat"><b>{{if .R.Ended}}Ended{{else if .R.TimeUp}}Time is up{{else}}{{remaining .R}}{{end}}</b><small>of {{.R.TimeLimit}} minutes</small></div>{{end}}
</div>
{{if .R.Ended}}<div class="flags" role="status"><strong>The round has ended.</strong> Your final score is {{.Score}} points. Changes made now no longer count.{{if not .Debug}} See what you missed on the review page: <a href="http://127.0.0.1:{{.R.Port}}/review">http://127.0.0.1:{{.R.Port}}/review</a>.{{end}}</div>
{{else if .R.TimeUp}}<div class="flags" role="status"><strong>Time is up.</strong> Your final score is {{.Score}} points. Changes made now no longer count.{{if not .Debug}} To see what you missed, open <a href="http://127.0.0.1:{{.R.Port}}/review">http://127.0.0.1:{{.R.Port}}/review</a>.{{end}}</div>{{end}}
{{if .R.Waiting}}<div class="flags" role="status"><strong>The round has not started.</strong> The clock starts when you press Start round on <a href="http://127.0.0.1:{{.R.Port}}/start">http://127.0.0.1:{{.R.Port}}/start</a>.</div>{{end}}
{{if .R.Flags}}<div class="flags" role="alert"><strong>Notices for your coach</strong>{{range .R.Flags}}<p>{{flag .Kind}}{{if gt .Count 1}} (×{{.Count}}){{end}}</p>{{end}}</div>{{end}}
<h2>Points gained</h2>
{{if .R.Gained}}<ul>{{range .R.Gained}}<li class="gain"><span>{{.Title}}</span><span class="p">{{if .Points}}+{{.Points}} pts{{else}}✓{{end}}</span></li>{{end}}</ul>{{else}}<div class="empty">Nothing scored yet. Read the README carefully, then start securing the system.</div>{{end}}
<h2>Penalties</h2>
{{if .R.Lost}}<ul>{{range .R.Lost}}<li class="loss"><span>{{.Title}}</span><span class="p">{{.Points}} pts</span></li>{{end}}</ul>{{else}}<div class="empty">No penalties. Keep required services, users and software intact.</div>{{end}}
{{with spark .R.History}}<h2>Score over time</h2><div class="chart">{{.}}</div>{{end}}
{{if .Debug}}
<h2>Debug: every check</h2><div class="scroll"><table><tr><th>Check</th><th>State</th><th>Pts</th><th>Worth</th><th>Evidence</th><th>Fix</th></tr>
{{range .R.Awards}}<tr><td>{{.ID}}<br><small>{{.Type}}</small><br>{{.Title}}</td><td class="{{state .State}}">{{state .State}}{{if .Locked}} (locked){{end}}{{if .Deduped}} (deduped){{end}}</td><td>{{.Points}}</td><td>{{.Value}}</td><td>{{.Evidence}}</td><td>{{.Fix}}</td></tr>{{end}}</table></div>
<h2>Debug: event log</h2><div class="scroll"><table><tr><th>#</th><th>Image time</th><th>Kind</th><th>Δ</th><th>Check</th><th>Evidence</th></tr>
{{range .R.Events}}<tr><td>{{.Seq}}</td><td>{{dur .Elapsed}}</td><td>{{.Kind}}</td><td>{{.Delta}}</td><td>{{.Check}}<br>{{.Title}}</td><td>{{.Evidence}}</td></tr>{{end}}</table></div>
<h2>Debug: flags</h2>{{range .R.Flags}}<p><b>{{.Kind}}</b> ×{{.Count}}: {{.Detail}}</p>{{else}}<p>none</p>{{end}}
{{end}}
<footer>Updated {{.R.Generated.Format "2006-01-02 15:04:05"}} · pass #{{.R.Seq}}.{{if .R.Board}} Scoreboard: {{.R.Board}}.{{end}}
{{if not .Debug}}This page refreshes every 30 seconds. To score right now{{if ne .R.TeamMode "off"}} or set your team ID{{end}}, open <a href="http://127.0.0.1:{{.R.Port}}/">http://127.0.0.1:{{.R.Port}}/</a>.
{{if not .R.TimeUp}}<br>Finished? <a href="http://127.0.0.1:{{.R.Port}}/review">End the round and see what you missed</a>. This stops scoring for good.{{end}}{{end}}
<br>Bluefire is a practice tool for student cyber-defense teams. It is not affiliated with any competition.</footer>
</main></body></html>
`))

// HTML renders the report. The debug view includes every check, its evidence
// and how to fix it; it must only be shown after the debug passphrase is given.
func (r *Report) HTML(debug bool) string {
	var b bytes.Buffer
	err := reportTmpl.Execute(&b, map[string]any{"R": r, "Debug": debug, "Score": r.Points + r.Penalties})
	if err != nil {
		return "<pre>report error: " + template.HTMLEscapeString(err.Error()) + "</pre>"
	}
	return b.String()
}
