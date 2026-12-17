package engine

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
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
	Anchor string // small sealed file next to the engine: proves a state file once existed
	Report string // ScoreReport.html
	Status string // status.json: answer-free progress for a lab monitor (status.go)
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
		ID: filepath.Join(data, "id"), State: filepath.Join(data, "state.dat"), Anchor: filepath.Join(dir, "image.idx"), Report: filepath.Join(dir, "ScoreReport.html"),
		Status: filepath.Join(data, StatusName)}
}

// Clock abstracts time so tamper detection can be tested.
type Clock interface {
	Wall() time.Time
	SinceBoot() time.Duration // monotonic, includes suspend
	Active() time.Duration    // monotonic, excludes suspend (time the machine was really running)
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
	board  string // scoreboard status line
	secret []byte
	state  *State
	descs  map[string]check.Desc
	mods   map[string]check.Module
	last   atomic.Pointer[Report] // read without mu: a scoring pass holds mu for its whole run

	// start_button images, also read without mu: Clock.Active() seconds when Start round was
	// pressed (0 = not yet), and whether the saved state already says the round runs.
	startAt     atomic.Int64
	roundOn     atomic.Bool
	readyNoted  bool                   // the "image is ready" notification was shown (once per engine start)
	pendingTeam atomic.Pointer[string] // team entered on /start, applied by the next pass (the handler must not wait for mu)
	anchorEnded bool                   // the anchor file already records that the round was ended
	ended       atomic.Bool            // State.Ended, readable without mu by the control page

	// tamper bookkeeping that only needs to live as long as the process (see D38)
	seen     bool      // a scoring pass already ran in this process
	backFrom time.Time // clock was behind the last pass right after a reboot; waiting for time sync
	integErr int       // consecutive unreadable-engine-binary passes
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
	e.roundOn.Store(e.state.RoundStarted)
	// The anchor records that this image has scored before and which instance
	// it is. A state file that fails to authenticate, or that has vanished
	// while the anchor says it existed, was tampered with.
	var anchor anchorData
	if b, err := os.ReadFile(p.Anchor); err == nil {
		if j, err := seal.Open(seal.MACKey(secret, "anchor"), b); err == nil && json.Unmarshal(j, &anchor) == nil && anchor.Instance != "" {
			if e.state.Seq == 0 && !tampered {
				tampered = true
			}
			if e.state.Instance == "" {
				e.state.Instance = anchor.Instance
			}
			if anchor.Ended && !e.state.Ended { // a reset state must not reopen a round whose answers were seen
				e.state.endRound(anchor.EndedAt, anchor.EndedElapsed)
			}
		}
	}
	e.ended.Store(e.state.Ended)
	if tampered {
		e.state.flag("state-tamper", "the saved score state was deleted or failed its integrity check and was reset; fines, flags and running time before the reset are lost, scores were recomputed from the live system", c.Wall())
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

// evalOrder lists the checks in the order a pass reads them: every check that some check's `after` names
// (the forensics questions) last. A pass reads one check after another and can take over a minute on a slow
// machine, and the whole pass is stamped with its start time. Read first, a question answered a moment before a
// change that the same pass then saw counted as answered after it (an ordering fine for doing it right). Read
// last, an answer given before the change is always seen; a change made while the question is unanswered still
// fines, because the question is read after the change was.
func (e *Engine) evalOrder() []int {
	dep := map[string]bool{}
	for _, c := range e.Bundle.Checks {
		for _, a := range c.After {
			dep[a] = true
		}
	}
	order := make([]int, 0, len(e.Bundle.Checks))
	for i, c := range e.Bundle.Checks {
		if !dep[c.ID] {
			order = append(order, i)
		}
	}
	for i, c := range e.Bundle.Checks {
		if dep[c.ID] {
			order = append(order, i)
		}
	}
	return order
}

// Tick runs one scoring pass.
func (e *Engine) Tick() *Report {
	e.mu.Lock()
	defer e.mu.Unlock()
	s, key := e.state, seal.MACKey(e.secret, "state")
	now := e.Clock.Wall()
	if p, ok := e.Host.(interface{ BeginPass() }); ok {
		p.BeginPass() // one answer per system query per pass (Windows: one PowerShell start each)
	}
	e.timeChecks(now, true)
	e.integrity(now)
	frozen := e.limitReached(now)

	// 1. Evaluate every check; an Unknown result keeps the last known state.
	res := map[string]Result{}
	for _, i := range e.evalOrder() {
		c := &e.Bundle.Checks[i]
		m := e.mods[c.ID]
		if frozen { // time is up: keep every state as it was at the limit
			if cs := s.Checks[c.ID]; cs != nil {
				res[c.ID] = Result{cs.Last, cs.Evidence}
			} else {
				res[c.ID] = Result{check.Unknown, ""}
			}
			continue
		}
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
	transitions := awards
	if frozen { // no events, fines or notifications after the limit
		transitions = nil
	}
	for _, a := range transitions {
		cs := s.Checks[a.ID]
		if cs == nil {
			cs = &checkState{}
			s.Checks[a.ID] = cs
		}
		// Ordering hint: passing this before its `after` checks were ever passed costs a one-time fine.
		if d := defs[a.ID]; d != nil && a.State == check.Pass && !a.Locked && !a.Deduped && !cs.EverPassed && d.EarlyPenalty > 0 {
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
			cs.EverPassed = cs.EverPassed || (a.State == check.Pass && !a.Locked)
		}
	}

	// 4. Persist and report.
	s.Seq++
	if s.Started.IsZero() {
		s.Started = now
	}
	if s.Instance == "" {
		b := make([]byte, 8)
		rand.Read(b)
		s.Instance = hex.EncodeToString(b)
	}
	tot := Summarize(awards, s.finesNow())
	if n := len(s.History); !frozen && (n == 0 || s.History[n-1].Score != tot.Points+tot.Penalties || s.Elapsed-s.History[n-1].Elapsed >= 300) {
		s.History = append(s.History, Point{s.Elapsed, tot.Points + tot.Penalties})
		if len(s.History) > 2000 {
			s.History = s.History[len(s.History)-2000:]
		}
	}
	// Count the pass itself as running time and restart the stop timer from its end: on Windows a
	// pass can take minutes, and that must not look like a stopped engine at the next tick.
	e.timeChecks(e.Clock.Wall(), false)
	if err := s.save(e.Paths.State, key); err != nil {
		s.flag("state-write", "could not save score state: "+err.Error(), now)
	} else {
		e.writeAnchor() // after the state: power loss in between must not look like a deleted state file
	}
	r := e.report(awards, tot, now)
	e.last.Store(r)
	if err := writeAtomic(e.Paths.Report, []byte(r.HTML(false)), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "bluefire-engine: writing report:", err)
	}
	if e.Paths.Status != "" {
		writeAtomic(e.Paths.Status, r.StatusJSON(), 0o644) // best effort: only the lab dashboard reads it
	}
	if e.Notify != nil {
		for _, n := range e.limitNotes(tot) {
			e.Notify(n.title, n.body, false)
		}
		for _, n := range notes {
			e.Notify(n.title, n.body, n.gain)
		}
		if r.Waiting && !e.readyNoted {
			e.readyNoted = true
			e.Notify("Your image is ready", "Press Start round on the Bluefire screen to begin. The clock starts when you press it.", true)
		}
	}
	if e.Publish != nil {
		e.Publish(r)
	}
	return r
}

const (
	earlyBoot  = 10 * 60 // s of uptime: a wall-clock step this soon after boot is time sync (VMware Tools, w32time), not tampering
	pauseSlack = 5 * 60  // s: wall time running ahead of monotonic time by less than this is a VM pause or resume catch-up
)

// timeChecks advances the image clock from monotonic time and, when detect is set, looks for a
// stopped engine, a rolled-back clock, or a time jump (live snapshot revert). See D38 for what is
// deliberately tolerated.
func (e *Engine) timeChecks(now time.Time, detect bool) {
	s := e.state
	boot := int64(e.Clock.SinceBoot() / time.Second)
	active := int64(e.Clock.Active() / time.Second)
	bootID := e.Clock.BootID()
	first := !e.seen
	defer func() {
		s.LastWall, s.LastBoot, s.LastActive, s.BootID = now, boot, active, bootID
		e.seen = e.seen || detect
	}()
	if detect && !e.backFrom.IsZero() {
		switch {
		case !now.Before(e.backFrom.Add(-30 * time.Second)): // time sync fixed the clock
			e.backFrom = time.Time{}
		case boot > earlyBoot:
			s.flag("clock-rollback", fmt.Sprintf("after a reboot the system clock is still %s earlier than before", e.backFrom.Sub(now).Round(time.Second)), now)
			e.backFrom = time.Time{}
		}
	}
	if s.LastWall.IsZero() {
		return // first pass ever: nothing from the build machine to compare against
	}
	dWall := int64(now.Sub(s.LastWall) / time.Second)
	key := seal.MACKey(e.secret, "state")
	// Same boot: the id matches and neither counter went backwards. (The Windows id is constant, so
	// there the counters alone tell a reboot, a Fast Startup resume or a snapshot restore apart.)
	if bootID == s.BootID && boot >= s.LastBoot && active >= s.LastActive {
		dMono := boot - s.LastBoot
		// Time the machine spent suspended is neither image time nor an engine stop.
		dRun := dMono
		if d := active - s.LastActive; d < dMono {
			dRun = d
		}
		s.Elapsed += e.roundTime(dRun, active)
		if !detect {
			return
		}
		limit := int64(3*e.interval()/time.Second) + 30
		if dRun > limit {
			detail := fmt.Sprintf("no scoring pass ran for %s while the system was up", time.Duration(dRun)*time.Second)
			s.flag("engine-stopped", detail, now)
			if p := e.Bundle.Engine.StopPenalty; p > 0 {
				s.Fines = append(s.Fines, Fine{"engine-stopped", "", p, detail, now})
				s.event(key, Event{Time: now, Elapsed: s.Elapsed, Kind: "engine-stopped", Delta: -p, Title: "The scoring engine was stopped", Evidence: detail})
			}
		}
		if boot <= earlyBoot {
			return
		}
		switch drift := dWall - dMono; {
		case dWall < -30:
			s.flag("clock-rollback", fmt.Sprintf("the system clock went back %s", time.Duration(-dWall)*time.Second), now)
		case (drift > pauseSlack && !first) || drift < -120:
			// !first: a restarted engine (Fast Startup resume) may have been off while the wall clock ran.
			s.flag("time-jump", fmt.Sprintf("the system clock moved %s while only %s really passed (clock change or snapshot revert)", time.Duration(dWall)*time.Second, time.Duration(dMono)*time.Second), now)
		}
		return
	}
	// A different boot: count the running time of the new boot. The wall clock must not be earlier
	// than before the reboot; but a VM that was copied to another host often starts with a wrong
	// clock that time sync fixes a minute later, so judge that again after the first minutes.
	s.Elapsed += e.roundTime(active, active)
	if detect && dWall < -30 {
		if boot <= earlyBoot {
			if e.backFrom.IsZero() {
				e.backFrom = s.LastWall
			}
		} else {
			s.flag("clock-rollback", fmt.Sprintf("after a reboot the system clock is %s earlier than before", time.Duration(-dWall)*time.Second), now)
		}
	}
}

// roundTime is how much of d (seconds that just ran) counts as round time. Without a start
// button, all of it. With one, none until Start round is pressed; then only what ran after the press.
func (e *Engine) roundTime(d, active int64) int64 {
	if !e.Bundle.Engine.StartButton || e.state.RoundStarted {
		return d
	}
	p := e.startAt.Load()
	if p == 0 {
		return 0
	}
	e.state.RoundStarted = true
	e.roundOn.Store(true)
	return min(d, max(0, active-p))
}

// StartRound records that the competitor pressed Start round. It returns at once (a scoring pass
// may hold mu for minutes); the next clock update starts the round from this moment.
func (e *Engine) StartRound() {
	if e.Bundle.Engine.StartButton && e.startAt.Load() == 0 {
		e.startAt.Store(max(1, int64(e.Clock.Active()/time.Second)))
	}
}

// RoundStarted reports whether the round clock runs (always true without a start button).
func (e *Engine) RoundStarted() bool {
	return !e.Bundle.Engine.StartButton || e.roundOn.Load() || e.startAt.Load() > 0
}

func (e *Engine) integrity(now time.Time) {
	if e.Bundle.EngineSHA == "" {
		return
	}
	sum, err := seal.FileSHA256(e.Paths.Engine)
	if err != nil && !os.IsNotExist(err) {
		// A scanner or backup may hold the file for a moment: only a persistent failure counts.
		if e.integErr++; e.integErr < 3 {
			return
		}
	} else {
		e.integErr = 0
	}
	if err != nil || sum != e.Bundle.EngineSHA {
		e.state.flag("integrity", "the scoring engine binary does not match the one installed at build time", now)
	}
}

// anchorData is the small sealed file that outlives the state file: which instance this image is,
// and whether its round was ended to see the answers.
type anchorData struct {
	Instance     string
	Ended        bool      `json:",omitempty"`
	EndedAt      time.Time `json:",omitempty"`
	EndedElapsed int64     `json:",omitempty"`
}

// writeAnchor records that this image has scored, once, and again when the round is ended.
func (e *Engine) writeAnchor() {
	if _, err := os.Stat(e.Paths.Anchor); err != nil || (e.state.Ended && !e.anchorEnded) {
		s := e.state
		j, _ := json.Marshal(anchorData{s.Instance, s.Ended, s.EndedAt, s.EndedElapsed})
		if writeAtomic(e.Paths.Anchor, seal.Seal(seal.MACKey(e.secret, "anchor"), j), 0o600) == nil {
			e.anchorEnded = s.Ended
		}
	}
}

// writeAtomic replaces a file without ever exposing a half-written version.
func writeAtomic(path string, data []byte, mode os.FileMode) error {
	os.MkdirAll(filepath.Dir(path), 0o755)
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	f.Close()
	if err != nil {
		os.Remove(tmp)
		return err
	}
	os.Chmod(tmp, mode)
	return os.Rename(tmp, path)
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
func (e *Engine) Last() *Report { return e.last.Load() }

// SetBoard records the scoreboard connection status shown on the next report.
func (e *Engine) SetBoard(status string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.board = status
}

// AddFlag records a tamper flag raised from outside a tick (the scoreboard).
func (e *Engine) AddFlag(kind, detail string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, f := range e.state.Flags {
		if f.Kind == kind {
			return
		}
	}
	e.state.flag(kind, detail, e.Clock.Wall())
	e.state.save(e.Paths.State, seal.MACKey(e.secret, "state"))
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
