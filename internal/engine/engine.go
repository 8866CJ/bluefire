package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"bluefire/internal/check"
	"bluefire/internal/host"
	"bluefire/internal/scenario"
	"bluefire/internal/seal"
)

// Paths are the engine's files on an image.
type Paths struct {
	Dir    string // install directory
	Data   string // state directory
	Engine string
	Bundle string
	ID     string
	State  string
	Report string // ScoreReport.html
}

func DefaultPaths(goos string) Paths {
	dir, data, exe := "/opt/bluefire", "/var/lib/bluefire", "bluefire-engine"
	if goos == "windows" {
		dir, data, exe = `C:\Bluefire`, `C:\ProgramData\Bluefire`, "bluefire-engine.exe"
	}
	return PathsIn(dir, data, exe)
}

func PathsIn(dir, data, exe string) Paths {
	return Paths{Dir: dir, Data: data, Engine: filepath.Join(dir, exe), Bundle: filepath.Join(dir, "image.dat"),
		ID: filepath.Join(data, "id"), State: filepath.Join(data, "state.dat"), Report: filepath.Join(dir, "ScoreReport.html")}
}

// Clock abstracts time so tamper detection can be tested.
type Clock interface {
	Wall() time.Time
	SinceBoot() time.Duration // monotonic, includes suspend
	BootID() string
}

type Engine struct {
	Paths   Paths
	Bundle  *seal.Bundle
	Host    host.Host
	Clock   Clock
	Notify  func(title, body string, gain bool) // nil = no notifications
	Publish func(r *Report)                     // nil = no scoreboard

	mu     sync.Mutex
	secret []byte
	state  *State
	descs  map[string]check.Desc
	mods   map[string]check.Module
	last   *Report
}

// Open loads the sealed bundle and state from an installed image.
func Open(p Paths, h host.Host, c Clock) (*Engine, error) {
	secret, err := seal.LoadSecret(p.Engine, p.ID)
	if err != nil {
		return nil, err
	}
	blob, err := os.ReadFile(p.Bundle)
	if err != nil {
		return nil, err
	}
	b, err := seal.OpenBundle(secret, blob)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", p.Bundle, err)
	}
	return New(p, b, secret, h, c), nil
}

// New builds an engine around an already-opened bundle.
func New(p Paths, b *seal.Bundle, secret []byte, h host.Host, c Clock) *Engine {
	e := &Engine{Paths: p, Bundle: b, Host: h, Clock: c, secret: secret,
		descs: map[string]check.Desc{}, mods: map[string]check.Module{}}
	for i := range b.Checks {
		cd := &b.Checks[i]
		if m, _ := scenario.Module(cd, &b.Facts); m != nil {
			e.mods[cd.ID] = m
			e.descs[cd.ID] = m.Describe()
		}
	}
	var tampered bool
	e.state, tampered = loadState(p.State, seal.MACKey(secret, "state"))
	if tampered {
		e.state.flag("state-tamper", "the saved score state failed its integrity check and was reset; scores were recomputed from the live system", c.Wall())
	}
	return e
}

func (e *Engine) interval() time.Duration {
	if n := e.Bundle.Engine.Interval; n > 0 {
		return time.Duration(n) * time.Second
	}
	return 60 * time.Second
}

func runCheck(m check.Module, c *check.Ctx) (st check.State, evd string) {
	defer func() {
		if r := recover(); r != nil {
			st, evd = check.Unknown, fmt.Sprintf("check crashed: %v", r)
		}
	}()
	return m.Check(c)
}

// Tick runs one scoring pass.
func (e *Engine) Tick() *Report {
	e.mu.Lock()
	defer e.mu.Unlock()
	s, key := e.state, seal.MACKey(e.secret, "state")
	now := e.Clock.Wall()
	e.timeChecks(now)
	e.integrity(now)

	// 1. Evaluate every check; an Unknown result keeps the last known state.
	res := map[string]Result{}
	for i := range e.Bundle.Checks {
		c := &e.Bundle.Checks[i]
		m := e.mods[c.ID]
		if m == nil {
			res[c.ID] = Result{check.Unknown, "check type " + c.Type + " is not known to this engine"}
			continue
		}
		stash := e.Bundle.Stash[c.ID]
		if stash == nil {
			stash = map[string]string{}
		}
		st, evd := runCheck(m, &check.Ctx{Host: e.Host, Stash: stash})
		cs := s.Checks[c.ID]
		if cs == nil {
			cs = &checkState{}
			s.Checks[c.ID] = cs
		}
		if st == check.Unknown {
			st, evd = cs.Last, "could not evaluate ("+evd+"); keeping previous state"
		}
		res[c.ID] = Result{st, evd}
	}

	// 2. Score.
	awards := Score(e.Bundle.Checks, e.Bundle.Groups, e.descs, res)

	// 3. Transitions → events, ordering fines, notifications.
	defs := map[string]*scenario.CheckDef{}
	for i := range e.Bundle.Checks {
		defs[e.Bundle.Checks[i].ID] = &e.Bundle.Checks[i]
	}
	type note struct {
		title, body string
		gain        bool
	}
	var notes []note
	for _, a := range awards {
		cs := s.Checks[a.ID]
		if cs == nil {
			cs = &checkState{}
			s.Checks[a.ID] = cs
		}
		// Ordering hint: passing this before its `after` checks were ever passed costs a one-time fine.
		if d := defs[a.ID]; d != nil && a.State == check.Pass && !cs.EverPassed && d.EarlyPenalty > 0 {
			for _, dep := range d.After {
				if ds := s.Checks[dep]; ds == nil || (!ds.EverPassed && res[dep].State != check.Pass) {
					detail := fmt.Sprintf("%s was done before %q was answered", a.Title, dep)
					s.Fines = append(s.Fines, Fine{"ordering", a.ID, d.EarlyPenalty, detail, now})
					s.event(key, Event{Time: now, Elapsed: s.Elapsed, Check: a.ID, Kind: "ordering", Delta: -d.EarlyPenalty, Title: "Done out of order: " + a.Title, Evidence: detail})
					notes = append(notes, note{fmt.Sprintf("Penalty: -%d points", d.EarlyPenalty), "Something was changed before a forensics question that depended on it was answered.", false})
					break
				}
			}
		}
		if delta := a.Points - cs.Awarded; delta != 0 {
			kind := "gained"
			switch {
			case a.Penalty && delta < 0:
				kind = "penalty"
			case a.Penalty:
				kind = "penalty-cleared"
			case delta < 0:
				kind = "lost"
			}
			s.event(key, Event{Time: now, Elapsed: s.Elapsed, Check: a.ID, Kind: kind, Delta: delta, Title: a.Title, Evidence: a.Evidence})
			switch kind {
			case "gained":
				notes = append(notes, note{fmt.Sprintf("You gained %d points!", delta), a.Title, true})
			case "lost":
				notes = append(notes, note{fmt.Sprintf("You lost %d points", -delta), "A previously fixed issue is no longer fixed.", false})
			case "penalty":
				notes = append(notes, note{fmt.Sprintf("Penalty: %d points", delta), a.Title, false})
			case "penalty-cleared":
				notes = append(notes, note{fmt.Sprintf("Penalty removed: +%d points", delta), a.Title, true})
			}
		}
		cs.Awarded = a.Points
		if !a.IsGroup {
			cs.Last, cs.Evidence = a.State, a.Evidence
			cs.EverPassed = cs.EverPassed || a.State == check.Pass
		}
	}

	// 4. Persist and report.
	s.Seq++
	if s.Started.IsZero() {
		s.Started = now
	}
	tot := Summarize(awards, s.Fines)
	if n := len(s.History); n == 0 || s.History[n-1].Score != tot.Points+tot.Penalties || s.Elapsed-s.History[n-1].Elapsed >= 300 {
		s.History = append(s.History, Point{s.Elapsed, tot.Points + tot.Penalties})
		if len(s.History) > 2000 {
			s.History = s.History[len(s.History)-2000:]
		}
	}
	if err := s.save(e.Paths.State, key); err != nil {
		s.flag("state-write", "could not save score state: "+err.Error(), now)
	}
	r := e.report(awards, tot, now)
	e.last = r
	if err := os.WriteFile(e.Paths.Report, []byte(r.HTML(false)), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "bluefire-engine: writing report:", err)
	}
	if e.Notify != nil {
		for _, n := range notes {
			e.Notify(n.title, n.body, n.gain)
		}
	}
	if e.Publish != nil {
		e.Publish(r)
	}
	return r
}

// timeChecks advances the image clock from monotonic time and looks for a
// stopped engine, a rolled-back clock, or a time jump (live snapshot revert).
func (e *Engine) timeChecks(now time.Time) {
	s := e.state
	boot := int64(e.Clock.SinceBoot() / time.Second)
	bootID := e.Clock.BootID()
	defer func() { s.LastWall, s.LastBoot, s.BootID = now, boot, bootID }()
	if s.LastWall.IsZero() {
		return
	}
	dWall := int64(now.Sub(s.LastWall) / time.Second)
	key := seal.MACKey(e.secret, "state")
	if bootID == s.BootID && boot >= s.LastBoot {
		dMono := boot - s.LastBoot
		s.Elapsed += dMono
		limit := int64(3*e.interval()/time.Second) + 30
		if dMono > limit {
			detail := fmt.Sprintf("no scoring pass ran for %s while the system was up", time.Duration(dMono)*time.Second)
			s.flag("engine-stopped", detail, now)
			if p := e.Bundle.Engine.StopPenalty; p > 0 {
				s.Fines = append(s.Fines, Fine{"engine-stopped", "", p, detail, now})
				s.event(key, Event{Time: now, Elapsed: s.Elapsed, Kind: "engine-stopped", Delta: -p, Title: "The scoring engine was stopped", Evidence: detail})
			}
		}
		switch drift := dWall - dMono; {
		case dWall < -30:
			s.flag("clock-rollback", fmt.Sprintf("the system clock went back %s", time.Duration(-dWall)*time.Second), now)
		case drift > 120 || drift < -120:
			s.flag("time-jump", fmt.Sprintf("the system clock moved %s while only %s really passed (clock change or snapshot revert)", time.Duration(dWall)*time.Second, time.Duration(dMono)*time.Second), now)
		}
		return
	}
	// A different boot: count the uptime of the new boot, and make sure the
	// wall clock did not go backwards across the reboot.
	s.Elapsed += boot
	if dWall < -30 {
		s.flag("clock-rollback", fmt.Sprintf("after a reboot the system clock is %s earlier than before", time.Duration(-dWall)*time.Second), now)
	}
}

func (e *Engine) integrity(now time.Time) {
	if e.Bundle.EngineSHA == "" {
		return
	}
	sum, err := seal.FileSHA256(e.Paths.Engine)
	if err != nil || sum != e.Bundle.EngineSHA {
		e.state.flag("integrity", "the scoring engine binary does not match the one installed at build time", now)
	}
}

// SetTeam records the team identifier shown on the report and scoreboard.
func (e *Engine) SetTeam(team string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	team = strings.TrimSpace(team)
	if len(team) > 40 {
		team = team[:40]
	}
	e.state.Team = team
	e.state.save(e.Paths.State, seal.MACKey(e.secret, "state"))
}

// Last returns the most recent report (nil before the first tick).
func (e *Engine) Last() *Report {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.last
}

// Secret exposes the image secret to sibling packages (scoreboard signing).
func (e *Engine) Secret() []byte { return e.secret }

// Run scores forever. kick triggers an immediate pass.
func (e *Engine) Run(stop <-chan struct{}, kick <-chan struct{}) {
	t := time.NewTicker(e.interval())
	defer t.Stop()
	e.Tick()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
		case <-kick:
		}
		e.Tick()
	}
}

var _ = runtime.GOOS
