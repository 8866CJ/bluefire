// Package scoreboard is the optional LAN scoreboard: images post signed score
// updates; the board shows teams, images, a timeline and the round timer.
// Images score fully without it.
package scoreboard

import (
	"bytes"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

// Update is what an image sends after each scoring pass.
type Update struct {
	Team      string   `json:"team"`
	Instance  string   `json:"instance"` // random id of one installed image
	Scenario  string   `json:"scenario"`
	Image     string   `json:"image"`
	Seq       int      `json:"seq"`
	Elapsed   int64    `json:"elapsed"`
	Points    int      `json:"points"`
	Penalties int      `json:"penalties"`
	Found     int      `json:"found"`
	Scored    int      `json:"scored"`
	Max       int      `json:"max"`
	Flags     []string `json:"flags"`
}

// Reply is the server's answer.
type Reply struct {
	OK    bool     `json:"ok"`
	Error string   `json:"error,omitempty"`
	Flags []string `json:"flags,omitempty"` // flags raised by the server, e.g. snapshot-revert
}

func teamKey(roundKey, team string) []byte {
	k, _ := hkdf.Key(sha256.New, []byte(roundKey), nil, "bluefire/scoreboard/team:"+strings.ToLower(team), 32)
	return k
}

// Sign returns the signature of body for a team.
func Sign(roundKey, team string, body []byte) string {
	m := hmac.New(sha256.New, teamKey(roundKey, team))
	m.Write(body)
	return hex.EncodeToString(m.Sum(nil))
}

// Post sends one update. It never blocks scoring for long.
func Post(url, roundKey string, u Update) (*Reply, error) {
	body, _ := json.Marshal(u)
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(url, "/")+"/api/update", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Bluefire-Team", u.Team)
	req.Header.Set("X-Bluefire-Sig", Sign(roundKey, u.Team, body))
	resp, err := (&http.Client{Timeout: 4 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var r Reply
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&r); err != nil {
		return nil, fmt.Errorf("scoreboard answered %s", resp.Status)
	}
	if !r.OK {
		return &r, fmt.Errorf("scoreboard refused the update: %s", r.Error)
	}
	return &r, nil
}

// Sample is one point of an image's timeline.
type Sample struct {
	T     int64 `json:"t"` // seconds since the round started
	Score int   `json:"s"`
}

// Entry is one image on the board.
type Entry struct {
	Update
	Score    int       `json:"score"`
	MaxSeq   int       `json:"max_seq"`
	LastSeen time.Time `json:"last_seen"`
	Addr     string    `json:"addr"`
	Board    []string  `json:"board_flags"` // flags raised by the server
	Timeline []Sample  `json:"timeline"`
}

// Server holds the state of one round.
type Server struct {
	RoundKey string
	Minutes  int    // round length, 0 = open-ended
	File     string // persistence, "" = memory only
	Now      func() time.Time

	mu      sync.Mutex
	Started time.Time         `json:"started"`
	Entries map[string]*Entry `json:"entries"`
}

func New(roundKey string, minutes int, file string) *Server {
	s := &Server{RoundKey: roundKey, Minutes: minutes, File: file, Now: time.Now, Entries: map[string]*Entry{}}
	if file != "" {
		if b, err := os.ReadFile(file); err == nil {
			var saved struct {
				Started time.Time
				Entries map[string]*Entry
			}
			if json.Unmarshal(b, &saved) == nil && saved.Entries != nil {
				s.Started, s.Entries = saved.Started, saved.Entries
			}
		}
	}
	if s.Started.IsZero() {
		s.Started = s.Now()
	}
	return s
}

func (s *Server) save() {
	if s.File == "" {
		return
	}
	b, _ := json.Marshal(struct {
		Started time.Time
		Entries map[string]*Entry
	}{s.Started, s.Entries})
	tmp := s.File + ".tmp"
	if os.WriteFile(tmp, b, 0o600) == nil {
		os.Rename(tmp, s.File)
	}
}

func add(flags []string, f string) []string {
	for _, x := range flags {
		if x == f {
			return flags
		}
	}
	return append(flags, f)
}

// Accept verifies and records one update.
func (s *Server) Accept(body []byte, team, sig, addr string) Reply {
	var u Update
	if err := json.Unmarshal(body, &u); err != nil {
		return Reply{Error: "malformed update"}
	}
	u.Team = strings.TrimSpace(u.Team)
	if u.Team == "" || u.Team != team || len(u.Team) > 40 || u.Instance == "" || len(u.Instance) > 64 {
		return Reply{Error: "missing or inconsistent team / instance"}
	}
	if !hmac.Equal([]byte(sig), []byte(Sign(s.RoundKey, u.Team, body))) {
		return Reply{Error: "bad signature (is the round key the same on the image and the scoreboard?)"}
	}
	if u.Max < 0 || u.Points < 0 || u.Points > u.Max || u.Penalties > 0 || u.Found > u.Scored {
		return Reply{Error: "implausible numbers"}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.Now()
	if s.over(now) {
		return Reply{Error: "the round is over; scores are frozen"}
	}
	key := strings.ToLower(u.Team) + "\x00" + u.Instance
	e := s.Entries[key]
	if e == nil {
		e = &Entry{}
		s.Entries[key] = e
	}
	// An image whose pass counter or running time goes backwards was reverted
	// to an earlier state (snapshot) or had its score state replaced.
	if u.Seq < e.MaxSeq || u.Elapsed+120 < e.Elapsed {
		e.Board = add(e.Board, "snapshot-revert")
	}
	e.MaxSeq = max(e.MaxSeq, u.Seq)
	e.Update, e.Score, e.LastSeen, e.Addr = u, u.Points+u.Penalties, now, addr
	t := int64(now.Sub(s.Started) / time.Second)
	if n := len(e.Timeline); n == 0 || e.Timeline[n-1].Score != e.Score {
		e.Timeline = append(e.Timeline, Sample{t, e.Score})
		if len(e.Timeline) > 3000 {
			e.Timeline = e.Timeline[len(e.Timeline)-3000:]
		}
	}
	s.save()
	return Reply{OK: true, Flags: e.Board}
}

func (s *Server) over(now time.Time) bool {
	return s.Minutes > 0 && now.Sub(s.Started) > time.Duration(s.Minutes)*time.Minute
}

// Board is the data behind the page.
type Board struct {
	Now       time.Time `json:"now"`
	Started   time.Time `json:"started"`
	Minutes   int       `json:"minutes"`
	Remaining int64     `json:"remaining"` // seconds, -1 = open-ended
	Over      bool      `json:"over"`
	Rows      []Row     `json:"rows"`
}

type Row struct {
	Entry
	Rank      int      `json:"rank"`
	Stale     bool     `json:"stale"` // no update for 5 minutes
	AllFlags  []string `json:"all_flags"`
	TeamTotal int      `json:"team_total"`
}

func (s *Server) Snapshot() Board {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.Now()
	b := Board{Now: now, Started: s.Started, Minutes: s.Minutes, Remaining: -1, Over: s.over(now)}
	if s.Minutes > 0 {
		b.Remaining = max(0, int64(s.Started.Add(time.Duration(s.Minutes)*time.Minute).Sub(now)/time.Second))
	}
	totals := map[string]int{}
	for _, e := range s.Entries {
		totals[strings.ToLower(e.Team)] += e.Score
	}
	for _, e := range s.Entries {
		r := Row{Entry: *e, Stale: now.Sub(e.LastSeen) > 5*time.Minute && !b.Over, TeamTotal: totals[strings.ToLower(e.Team)]}
		r.AllFlags = append(append([]string{}, e.Flags...), e.Board...)
		b.Rows = append(b.Rows, r)
	}
	sort.Slice(b.Rows, func(i, j int) bool {
		a, c := b.Rows[i], b.Rows[j]
		if a.TeamTotal != c.TeamTotal {
			return a.TeamTotal > c.TeamTotal
		}
		if a.Team != c.Team {
			return a.Team < c.Team
		}
		return a.Image < c.Image
	})
	rank, prevTeam := 0, "\x00"
	for i := range b.Rows {
		if t := strings.ToLower(b.Rows[i].Team); t != prevTeam {
			rank, prevTeam = rank+1, t
		}
		b.Rows[i].Rank = rank
	}
	return b
}

var palette = []string{"#1f5eff", "#e4572e", "#0b7a4b", "#a23b72", "#b8860b", "#2aa198", "#6c4ab6", "#d1495b", "#3d7ea6", "#5a8f29"}

func chart(b Board) template.HTML {
	if len(b.Rows) == 0 {
		return ""
	}
	maxT, maxS, minS := int64(60), 10, 0
	end := int64(b.Now.Sub(b.Started) / time.Second)
	if b.Minutes > 0 {
		maxT = int64(b.Minutes) * 60
	} else {
		maxT = max(maxT, end)
	}
	for _, r := range b.Rows {
		for _, p := range r.Timeline {
			maxS, minS = max(maxS, p.Score), min(minS, p.Score)
		}
	}
	x := func(t int64) float64 { return 46 + 740*float64(min(t, maxT))/float64(maxT) }
	y := func(s int) float64 { return 250 - 232*float64(s-minS)/float64(maxS-minS) }
	var o strings.Builder
	fmt.Fprintf(&o, `<svg viewBox="0 0 800 280" role="img" aria-label="Score timeline"><g font-size="11" fill="currentColor">`)
	for i := 0; i <= 4; i++ {
		v := minS + (maxS-minS)*i/4
		fmt.Fprintf(&o, `<line x1="46" x2="786" y1="%.1f" y2="%.1f" stroke="currentColor" stroke-opacity=".15"/><text x="40" y="%.1f" text-anchor="end">%d</text>`, y(v), y(v), y(v)+4, v)
	}
	for i := 0; i <= 4; i++ {
		t := maxT * int64(i) / 4
		fmt.Fprintf(&o, `<text x="%.1f" y="270" text-anchor="middle">%d:%02d</text>`, x(t), t/3600, t%3600/60)
	}
	o.WriteString(`</g>`)
	for i, r := range b.Rows {
		if len(r.Timeline) == 0 {
			continue
		}
		var pts strings.Builder
		prev := r.Timeline[0].Score
		for j, p := range r.Timeline {
			if j > 0 {
				fmt.Fprintf(&pts, "%.1f,%.1f ", x(p.T), y(prev)) // step: a score holds until it changes
			}
			fmt.Fprintf(&pts, "%.1f,%.1f ", x(p.T), y(p.Score))
			prev = p.Score
		}
		fmt.Fprintf(&pts, "%.1f,%.1f", x(min(end, maxT)), y(prev))
		fmt.Fprintf(&o, `<polyline fill="none" stroke="%s" stroke-width="2" points="%s"><title>%s</title></polyline>`,
			palette[i%len(palette)], pts.String(), template.HTMLEscapeString(r.Team+" · "+r.Image))
	}
	o.WriteString(`</svg>`)
	return template.HTML(o.String())
}

var page = template.Must(template.New("b").Funcs(template.FuncMap{
	"dur":   func(s int64) string { return fmt.Sprintf("%d:%02d:%02d", s/3600, s%3600/60, s%60) },
	"color": func(i int) string { return palette[i%len(palette)] },
	"ago": func(now, t time.Time) string {
		d := now.Sub(t).Round(time.Second)
		if d < time.Minute {
			return fmt.Sprintf("%ds ago", int(d.Seconds()))
		}
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	},
	"chart": chart,
}).Parse(`<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta http-equiv="refresh" content="10"><title>Bluefire Scoreboard</title><style>
:root{--bg:#f4f6fb;--card:#fff;--ink:#14213d;--mute:#5b6781;--line:#dfe4ee;--accent:#1f5eff;--bad:#b3261e;--warn:#8a5a00;--warnbg:#fff4d6}
@media (prefers-color-scheme:dark){:root{--bg:#0d1424;--card:#151e33;--ink:#e8edf8;--mute:#9aa7c2;--line:#26324d;--accent:#7aa2ff;--bad:#ff8a80;--warn:#ffd27a;--warnbg:#3a2e10}}
*{box-sizing:border-box}body{margin:0;background:var(--bg);color:var(--ink);font:16px/1.45 system-ui,-apple-system,"Segoe UI",Roboto,Ubuntu,sans-serif}
main{max-width:1100px;margin:0 auto;padding:20px 16px 40px}
header{display:flex;justify-content:space-between;align-items:baseline;flex-wrap:wrap;gap:8px;border-bottom:3px solid var(--accent);padding-bottom:10px}
h1{margin:0;font-size:1.5rem}h1 span{color:var(--accent)}.timer{font-size:1.6rem;font-weight:700;font-variant-numeric:tabular-nums}.timer.over{color:var(--bad)}
.card{background:var(--card);border:1px solid var(--line);border-radius:10px;margin-top:16px;overflow-x:auto}
table{width:100%;border-collapse:collapse}th,td{padding:9px 12px;text-align:left;border-top:1px solid var(--line);white-space:nowrap}
th{font-size:.78rem;text-transform:uppercase;letter-spacing:.07em;color:var(--mute);border-top:0}td.n{text-align:right;font-variant-numeric:tabular-nums}
.score{font-weight:700;font-size:1.1rem}.dot{display:inline-block;width:10px;height:10px;border-radius:50%;margin-right:7px}
.flag{display:inline-block;background:var(--warnbg);color:var(--warn);border-radius:5px;padding:1px 7px;font-size:.8rem;margin-right:4px}
.stale{opacity:.55}.pen{color:var(--bad)}.chart{padding:10px;color:var(--mute)}.chart svg{width:100%;height:auto;display:block}
.empty{padding:22px;color:var(--mute)}footer{margin-top:18px;color:var(--mute);font-size:.85rem}
</style></head><body><main>
<header><h1><span>Bluefire</span> Scoreboard</h1>
<div class="timer{{if .Over}} over{{end}}">{{if .Over}}Round over{{else if ge .Remaining 0}}{{dur .Remaining}} left{{else}}Round open{{end}}</div></header>
<div class="card">{{if .Rows}}<table><tr><th>#</th><th>Team</th><th>Image</th><th>Score</th><th>Fixed</th><th>Penalties</th><th>Image time</th><th>Last update</th><th>Notices</th></tr>
{{$now := .Now}}{{range $i, $r := .Rows}}<tr class="{{if $r.Stale}}stale{{end}}"><td>{{$r.Rank}}</td><td><span class="dot" style="background:{{color $i}}"></span>{{$r.Team}}</td><td>{{$r.Image}}</td>
<td class="n score">{{$r.Score}} <small>/ {{$r.Max}}</small></td><td class="n">{{$r.Found}} / {{$r.Scored}}</td><td class="n{{if $r.Penalties}} pen{{end}}">{{$r.Penalties}}</td>
<td class="n">{{dur $r.Elapsed}}</td><td>{{ago $now $r.LastSeen}}{{if $r.Stale}} (silent){{end}}</td><td>{{range $r.AllFlags}}<span class="flag">{{.}}</span>{{end}}</td></tr>{{end}}</table>
{{else}}<div class="empty">No images have reported yet. Images post here once their team ID is set and the round key matches.</div>{{end}}</div>
{{with chart .}}<div class="card chart">{{.}}</div>{{end}}
<footer>Refreshes every 10 seconds. Notices are for the coach: they never change a score. Bluefire is a practice tool and is not affiliated with any competition.</footer>
</main></body></html>`))

// Handler serves the board and the update endpoint.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		page.Execute(w, s.Snapshot())
	})
	mux.HandleFunc("/api/board", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(s.Snapshot())
	})
	mux.HandleFunc("/api/update", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(Reply{Error: "POST only"})
			return
		}
		body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<16))
		host, _, _ := net.SplitHostPort(r.RemoteAddr)
		rep := s.Accept(body, r.Header.Get("X-Bluefire-Team"), r.Header.Get("X-Bluefire-Sig"), host)
		if !rep.OK {
			w.WriteHeader(http.StatusForbidden)
		}
		json.NewEncoder(w).Encode(rep)
	})
	return mux
}
