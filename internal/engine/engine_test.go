package engine

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bluefire/internal/check"
	"bluefire/internal/host"
	"bluefire/internal/scenario"
	"bluefire/internal/seal"
)

// A tiny check type whose state the test controls through a file.
func init() {
	check.Register(&check.Type{
		Name: "test.flag", Category: "Test", Summary: "passes when a file exists", OS: []string{"linux"},
		Params: []check.Param{{Name: "name", Kind: "string", Required: true, Help: "flag name"}, {Name: "key", Kind: "string", Help: "dedupe key"}},
		New:    func(p check.Params, f *check.Facts) check.Module { return flagMod{p.Str("name"), p.Str("key")} },
		Fixtures: []check.Fixture{{Name: "x", Params: check.Params{"name": "x"},
			Fix: func(h host.Host) error { return h.WriteFile("/flags/x", nil, 0o644) }}},
	})
	check.Register(&check.Type{
		Name: "test.keep", Category: "Test", Summary: "fails when a file exists", OS: []string{"linux"}, Penalty: true,
		Params: []check.Param{{Name: "name", Kind: "string", Required: true, Help: "flag name"}},
		New:    func(p check.Params, f *check.Facts) check.Module { return keepMod{p.Str("name")} },
		Fixtures: []check.Fixture{{Name: "x", Params: check.Params{"name": "x"},
			Break: func(h host.Host) error { return h.WriteFile("/broken/x", nil, 0o644) }}},
	})
}

type flagMod struct{ name, key string }

func (m flagMod) Describe() check.Desc {
	k := m.key
	if k == "" {
		k = "flag:" + m.name
	}
	return check.Desc{Title: "Flag " + m.name, Fix: "create it", Changes: []string{"none"}, Dedupe: k}
}
func (m flagMod) Inject(*check.Ctx) error { return nil }
func (m flagMod) Revert(*check.Ctx) error { return nil }
func (m flagMod) Check(c *check.Ctx) (check.State, string) {
	if host.Exists(c.Host, "/unknown/"+m.name) {
		return check.Unknown, "cannot tell"
	}
	if host.Exists(c.Host, "/flags/"+m.name) {
		return check.Pass, "flag " + m.name + " present"
	}
	return check.Fail, "flag " + m.name + " absent"
}

type keepMod struct{ name string }

func (m keepMod) Describe() check.Desc {
	return check.Desc{Title: "Kept " + m.name, Fix: "do not break it", Changes: []string{"none"}, Dedupe: "keep:" + m.name}
}
func (m keepMod) Inject(*check.Ctx) error { return nil }
func (m keepMod) Revert(*check.Ctx) error { return nil }
func (m keepMod) Check(c *check.Ctx) (check.State, string) {
	if host.Exists(c.Host, "/broken/"+m.name) {
		return check.Fail, m.name + " is broken"
	}
	return check.Pass, m.name + " is intact"
}

type testClock struct {
	wall  time.Time
	boot  time.Duration
	slept time.Duration // total time spent suspended
	id    string
}

func (c *testClock) Wall() time.Time          { return c.wall }
func (c *testClock) SinceBoot() time.Duration { return c.boot }
func (c *testClock) BootID() string           { return c.id }
func (c *testClock) Active() time.Duration    { return c.boot - c.slept }
func (c *testClock) step(d time.Duration)     { c.wall, c.boot = c.wall.Add(d), c.boot+d }

func flag(id string, pts int, mod ...func(*scenario.CheckDef)) scenario.CheckDef {
	c := scenario.CheckDef{ID: id, Type: "test.flag", Points: pts, Params: map[string]any{"name": id}}
	for _, m := range mod {
		m(&c)
	}
	return c
}

func newEngine(t *testing.T, b *seal.Bundle) (*Engine, *host.Fake, *testClock) {
	t.Helper()
	dir := t.TempDir()
	p := PathsIn(dir, dir, "engine")
	h := host.NewFakeLinux("ubuntu", "22.04")
	clk := &testClock{wall: time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC), boot: time.Hour, id: "b1"}
	b.Engine.Interval = 60
	return New(p, b, []byte("0123456789abcdef0123456789abcdef"), h, clk), h, clk
}

func set(h *host.Fake, names ...string) {
	for _, n := range names {
		h.WriteFile("/flags/"+n, nil, 0o644)
	}
}

func TestRequiresGroupsDedupe(t *testing.T) {
	b := &seal.Bundle{
		Checks: []scenario.CheckDef{
			flag("a", 5),
			flag("b", 7, func(c *scenario.CheckDef) { c.Requires = []string{"a"} }),
			flag("g1", 0, func(c *scenario.CheckDef) { c.Group = "g" }),
			flag("g2", 0, func(c *scenario.CheckDef) { c.Group = "g" }),
			flag("g3", 0, func(c *scenario.CheckDef) { c.Group = "g" }),
			flag("h1", 0, func(c *scenario.CheckDef) { c.Group = "h" }),
			flag("h2", 0, func(c *scenario.CheckDef) { c.Group = "h" }),
			flag("d1", 4, func(c *scenario.CheckDef) { c.Params["key"] = "same" }),
			flag("d2", 6, func(c *scenario.CheckDef) { c.Params["key"] = "same" }),
		},
		Groups: []scenario.Group{{ID: "g", Points: 10, Mode: "proportional"}, {ID: "h", Points: 8, Mode: "all_or_nothing"}},
	}
	e, h, clk := newEngine(t, b)
	want := func(step string, pts, found int) {
		t.Helper()
		clk.step(time.Minute)
		if r := e.Tick(); r.Points != pts || r.Found != found {
			t.Fatalf("%s: got %d pts / %d found, want %d / %d", step, r.Points, r.Found, pts, found)
		}
	}
	want("clean", 0, 0)
	if e.Last().Max != 5+7+10+8+4+6 || e.Last().Scored != 9 {
		t.Fatalf("max/scored: %+v", e.Last().Totals)
	}
	set(h, "b")
	want("b alone is locked behind a", 0, 0)
	set(h, "a")
	want("a unlocks b", 12, 2)
	set(h, "g1")
	want("1/3 of a proportional group", 12+3, 3)
	set(h, "g2", "g3", "h1")
	want("full proportional group, half of all-or-nothing", 12+10, 6)
	set(h, "h2")
	want("all-or-nothing complete", 12+10+8, 7)
	set(h, "d1")
	want("first of two checks on the same fact", 30+4, 8)
	set(h, "d2")
	want("second check on the same fact replaces, never adds", 30+6, 8)
	h.Remove("/flags/a")
	want("losing a re-locks b", 36-12, 6)
}

func TestPenaltyUnknownAndOrdering(t *testing.T) {
	b := &seal.Bundle{Checks: []scenario.CheckDef{
		flag("q", 6),
		flag("evidence", 4, func(c *scenario.CheckDef) { c.After, c.EarlyPenalty = []string{"q"}, 3 }),
		{ID: "svc", Type: "test.keep", Points: -5, Params: map[string]any{"name": "svc"}},
	}}
	e, h, clk := newEngine(t, b)
	var notes []string
	e.Notify = func(title, body string, gain bool) { notes = append(notes, title) }
	e.Tick()
	set(h, "evidence") // done before the forensics question it depends on
	clk.step(time.Minute)
	r := e.Tick()
	if r.Points != 4 || r.Penalties != -3 {
		t.Fatalf("ordering fine: %+v", r.Totals)
	}
	set(h, "q")
	h.WriteFile("/broken/svc", nil, 0o644)
	clk.step(time.Minute)
	r = e.Tick()
	if r.Points != 10 || r.Penalties != -8 {
		t.Fatalf("penalty: %+v", r.Totals)
	}
	// An Unknown result keeps the last known state: no points move.
	h.WriteFile("/unknown/q", nil, 0o644)
	clk.step(time.Minute)
	if r = e.Tick(); r.Points != 10 {
		t.Fatalf("unknown changed the score: %+v", r.Totals)
	}
	h.Remove("/broken/svc")
	clk.step(time.Minute)
	if r = e.Tick(); r.Penalties != -3 {
		t.Fatalf("penalty did not clear (the ordering fine must stay): %+v", r.Totals)
	}
	got := strings.Join(notes, " | ")
	for _, w := range []string{"You gained 4 points!", "Penalty: -3 points", "Penalty: -5 points", "Penalty removed: +5 points"} {
		if !strings.Contains(got, w) {
			t.Errorf("missing notification %q in %s", w, got)
		}
	}
}

func flags(r *Report) string {
	var k []string
	for _, f := range r.Flags {
		k = append(k, f.Kind)
	}
	return strings.Join(k, ",")
}

func TestTamperDetection(t *testing.T) {
	b := &seal.Bundle{Checks: []scenario.CheckDef{flag("a", 5)}}
	b.Engine.StopPenalty = 2
	e, h, clk := newEngine(t, b)
	set(h, "a")
	e.Tick()
	clk.step(time.Minute)
	if r := e.Tick(); flags(r) != "" || r.Elapsed != 60 {
		t.Fatalf("normal operation raised flags %q, elapsed %d", flags(r), r.Elapsed)
	}
	// Engine stopped for ten minutes within the same boot.
	clk.step(10 * time.Minute)
	r := e.Tick()
	if flags(r) != "engine-stopped" || r.Penalties != -2 {
		t.Fatalf("engine stop: flags=%q totals=%+v", flags(r), r.Totals)
	}
	// Clock set back two hours; monotonic time keeps going.
	clk.wall, clk.boot = clk.wall.Add(-2*time.Hour), clk.boot+time.Minute
	if r = e.Tick(); !strings.Contains(flags(r), "clock-rollback") {
		t.Fatalf("clock rollback not flagged: %q", flags(r))
	}
	// Wall clock jumps forward while almost no real time passes (live snapshot revert + resync).
	clk.wall, clk.boot = clk.wall.Add(5*time.Hour), clk.boot+time.Minute
	if r = e.Tick(); !strings.Contains(flags(r), "time-jump") {
		t.Fatalf("time jump not flagged: %q", flags(r))
	}
	elapsed := r.Elapsed
	if elapsed != 60+600+60+60 {
		t.Errorf("elapsed follows monotonic time only: got %d", elapsed)
	}
	// Reboot: uptime restarts, the image clock keeps counting.
	clk.id, clk.boot, clk.wall = "b2", 40*time.Second, clk.wall.Add(3*time.Minute)
	if r = e.Tick(); r.Elapsed != elapsed+40 {
		t.Errorf("after reboot elapsed = %d, want %d", r.Elapsed, elapsed+40)
	}

	// The state file is unreadable without the key and tampering is noticed.
	raw, _ := os.ReadFile(e.Paths.State)
	if strings.Contains(string(raw), "flag a") || strings.Contains(string(raw), `"a"`) {
		t.Error("state file is readable")
	}
	raw[len(raw)-3] ^= 0xff
	os.WriteFile(e.Paths.State, raw, 0o600)
	e2 := New(e.Paths, b, e.secret, h, clk)
	if r = e2.Tick(); !strings.Contains(flags(r), "state-tamper") || r.Points != 5 {
		t.Fatalf("state tamper: flags=%q totals=%+v", flags(r), r.Totals)
	}
	// A swapped engine binary is noticed.
	os.WriteFile(e.Paths.Engine, []byte("original"), 0o755)
	b.EngineSHA = seal.SHA256Hex([]byte("original"))
	e3 := New(e.Paths, b, e.secret, h, clk)
	if r = e3.Tick(); strings.Contains(flags(r), "integrity") {
		t.Fatal("false integrity alarm")
	}
	os.WriteFile(e.Paths.Engine, []byte("patched!"), 0o755)
	if r = e3.Tick(); !strings.Contains(flags(r), "integrity") {
		t.Fatal("modified engine not flagged")
	}
	if _, err := os.Stat(filepath.Join(e.Paths.Dir, "ScoreReport.html")); err != nil {
		t.Error("report file not written")
	}
}

func TestStateDeletionAndSuspend(t *testing.T) {
	b := &seal.Bundle{Checks: []scenario.CheckDef{flag("a", 5)}}
	b.Engine.StopPenalty = 4
	e, h, clk := newEngine(t, b)
	e.Tick()
	inst := e.Last().Instance
	// Laptop lid closed for an hour: boot-relative time advances, running time does not.
	clk.wall, clk.boot, clk.slept = clk.wall.Add(time.Hour), clk.boot+time.Hour, time.Hour-time.Minute
	r := e.Tick()
	if flags(r) != "" || r.Penalties != 0 || r.Elapsed != 60 {
		t.Fatalf("suspend was treated as tampering: flags=%q %+v elapsed=%d", flags(r), r.Totals, r.Elapsed)
	}
	// Deleting the state file to shed fines or flags is itself flagged, and the image keeps its identity.
	os.Remove(e.Paths.State)
	e2 := New(e.Paths, b, e.secret, h, clk)
	clk.step(time.Minute)
	r = e2.Tick()
	if !strings.Contains(flags(r), "state-tamper") || r.Instance != inst {
		t.Fatalf("deleted state: flags=%q instance %s vs %s", flags(r), r.Instance, inst)
	}
}

func TestOneActionNeverPaysTwice(t *testing.T) {
	// two scored checks and two penalties that share a secondary identity
	also := func(id string, pts int, typ string) scenario.CheckDef {
		return scenario.CheckDef{ID: id, Type: typ, Points: pts, Params: map[string]any{"name": id, "key": "shared"}}
	}
	b := &seal.Bundle{Checks: []scenario.CheckDef{also("s1", 4, "test.flag"), also("s2", 6, "test.flag")}}
	e, h, clk := newEngine(t, b)
	set(h, "s1", "s2")
	clk.step(time.Minute)
	if r := e.Tick(); r.Points != 6 || r.Found != 1 {
		t.Fatalf("%+v", r.Totals)
	}
}

func TestSealRoundTrip(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	blob := seal.Seal(secret, []byte(`{"answer":"hunter2"}`))
	if strings.Contains(string(blob), "hunter2") {
		t.Fatal("plaintext visible")
	}
	if got, err := seal.Open(secret, blob); err != nil || string(got) != `{"answer":"hunter2"}` {
		t.Fatal(err, string(got))
	}
	blob[20] ^= 1
	if _, err := seal.Open(secret, blob); err == nil {
		t.Fatal("tampered blob opened")
	}
	if string(seal.Seal(secret, []byte("x"))) != string(seal.Seal(secret, []byte("x"))) {
		t.Fatal("sealing is not reproducible")
	}
	h := seal.HashAnswer("  Port 31337. ", "salt")
	if !seal.AnswerMatches(h, "port   31337") || seal.AnswerMatches(h, "31338") {
		t.Fatal("answer matching")
	}
}

// The control page reads Last() while a scoring pass holds mu; on Windows a pass can
// take the whole interval, so Last() must never wait for it.
func TestLastDoesNotWaitForScoringPass(t *testing.T) {
	e := &Engine{}
	r := &Report{}
	e.last.Store(r)
	e.mu.Lock()
	defer e.mu.Unlock()
	got := make(chan *Report, 1)
	go func() { got <- e.Last() }()
	select {
	case g := <-got:
		if g != r {
			t.Fatal("Last returned the wrong report")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Last blocked while a scoring pass held the lock")
	}
}

// slowMod is a check whose evaluation takes d of clock time (Windows checks each start PowerShell).
type slowMod struct {
	clk *testClock
	d   time.Duration
}

func (m slowMod) Describe() check.Desc    { return check.Desc{Title: "slow"} }
func (m slowMod) Inject(*check.Ctx) error { return nil }
func (m slowMod) Revert(*check.Ctx) error { return nil }
func (m slowMod) Check(*check.Ctx) (check.State, string) {
	m.clk.step(m.d)
	return check.Pass, "slow"
}

// A pass longer than the stop limit (3 intervals + 30 s) is the engine working, not stopped.
func TestSlowPassIsNotAStoppedEngine(t *testing.T) {
	b := &seal.Bundle{Checks: []scenario.CheckDef{flag("a", 5)}}
	b.Engine.StopPenalty = 8
	e, _, clk := newEngine(t, b)
	e.mods["a"] = slowMod{clk, 4 * time.Minute}
	e.Tick()
	for i := 0; i < 3; i++ {
		clk.step(time.Minute)
		if r := e.Tick(); flags(r) != "" || r.Penalties != 0 {
			t.Fatalf("pass %d: slow passes raised %q, penalties %d", i+2, flags(r), r.Penalties)
		}
	}
	if r := e.Last(); r.Elapsed != 4*(4*60)+3*60 {
		t.Errorf("elapsed %d: pass time must count as running time", r.Elapsed)
	}
	clk.step(10 * time.Minute) // a real stop still counts
	if r := e.Tick(); flags(r) != "engine-stopped" || r.Penalties != -8 {
		t.Fatalf("real stop: flags=%q penalties=%d", flags(r), r.Penalties)
	}
}

// start_button: the round clock stands still until Start round, then counts from the press.
func TestStartButtonHoldsTheClock(t *testing.T) {
	b := &seal.Bundle{Checks: []scenario.CheckDef{flag("a", 5)}}
	b.Engine.StartButton = true
	e, h, clk := newEngine(t, b)
	if r := e.Tick(); !r.Waiting || e.RoundStarted() {
		t.Fatal("the round must wait for Start round")
	}
	clk.step(10 * time.Minute)
	if r := e.Tick(); r.Elapsed != 0 || !r.Waiting {
		t.Fatalf("clock ran before Start: elapsed %d", r.Elapsed)
	}
	clk.step(time.Minute) // not counted: before the press
	e.StartRound()
	if !e.RoundStarted() {
		t.Fatal("StartRound must show at once, without waiting for a pass")
	}
	clk.step(2 * time.Minute)
	if r := e.Tick(); r.Waiting || r.Elapsed != 120 {
		t.Fatalf("after Start: waiting=%v elapsed=%d, want false/120", r.Waiting, r.Elapsed)
	}
	clk.step(time.Minute)
	if r := e.Tick(); r.Elapsed != 180 {
		t.Fatalf("elapsed %d, want 180", r.Elapsed)
	}
	// An engine restart keeps the round running.
	if e2 := New(e.Paths, b, []byte("0123456789abcdef0123456789abcdef"), h, clk); !e2.RoundStarted() {
		t.Fatal("the started round was lost across an engine restart")
	}
	_ = h
}

const testSecret = "0123456789abcdef0123456789abcdef"

func TestTimeLimitFreezesScore(t *testing.T) {
	b := &seal.Bundle{Checks: []scenario.CheckDef{
		flag("a", 5), flag("b", 3), flag("c", 2),
		{ID: "svc", Type: "test.keep", Points: -4, Params: map[string]any{"name": "svc"}},
	}}
	b.Engine.TimeLimit = 40 // minutes
	e, h, clk := newEngine(t, b)
	var notes []string
	e.Notify = func(title, body string, gain bool) { notes = append(notes, title) }
	set(h, "a")
	e.Tick()
	clk.step(9 * time.Minute) // 31 min left: no warning yet
	set(h, "b")
	if r := e.Tick(); r.Points != 8 || r.TimeUp || len(notes) != 2 { // two gains
		t.Fatalf("before the limit: %+v up=%v notes=%v", r.Totals, r.TimeUp, notes)
	}
	notes = nil
	clk.step(2 * time.Minute) // 29 min left
	e.Tick()
	clk.step(time.Minute)
	e.Tick()                   // still 28 left: no repeat
	clk.step(23 * time.Minute) // 5 min left
	e.Tick()
	clk.step(time.Minute)
	e.Tick()
	if got := strings.Join(notes, "|"); got != "30 minutes left|5 minutes left" {
		t.Fatalf("warnings: %q", got)
	}
	notes = nil
	// After a restart the warnings are not sent again.
	e = New(e.Paths, b, []byte(testSecret), h, clk)
	e.Notify = func(title, body string, gain bool) { notes = append(notes, title) }
	clk.step(time.Minute)
	e.Tick()
	if len(notes) != 0 {
		t.Fatalf("repeated after restart: %v", notes)
	}
	// Past the limit: a fix adds nothing, a break subtracts nothing.
	clk.step(10 * time.Minute)
	set(h, "c")
	h.WriteFile("/broken/svc", nil, 0o644)
	r := e.Tick()
	if !r.TimeUp || r.Points != 8 || r.Penalties != 0 || r.Found != 2 {
		t.Fatalf("score must freeze at 8: %+v up=%v", r.Totals, r.TimeUp)
	}
	if got := strings.Join(notes, "|"); got != "Time is up" {
		t.Fatalf("time-up notification: %q", got)
	}
	if !strings.Contains(r.HTML(false), "Time is up") {
		t.Fatal("report does not say time is up")
	}
	clk.step(5 * time.Minute)
	if r = e.Tick(); r.Points != 8 || r.Penalties != 0 || len(notes) != 1 {
		t.Fatalf("still frozen: %+v notes=%v", r.Totals, notes)
	}
	// The freeze survives a restart.
	e2 := New(e.Paths, b, []byte(testSecret), h, clk)
	clk.step(time.Minute)
	if r = e2.Tick(); !r.TimeUp || r.Points != 8 || r.Penalties != 0 {
		t.Fatalf("freeze lost on restart: %+v", r.Totals)
	}
}

func TestTimeLimitCountsFromStart(t *testing.T) {
	b := &seal.Bundle{Checks: []scenario.CheckDef{flag("a", 5)}}
	b.Engine.StartButton, b.Engine.TimeLimit = true, 10
	e, h, clk := newEngine(t, b)
	e.Tick()
	clk.step(time.Hour) // waiting: nothing counts
	if r := e.Tick(); r.TimeUp {
		t.Fatal("time ran out before Start round")
	}
	e.StartRound()
	clk.step(5 * time.Minute)
	set(h, "a")
	if r := e.Tick(); r.TimeUp || r.Points != 5 {
		t.Fatalf("5 min into the round: %+v up=%v", r.Totals, r.TimeUp)
	}
	clk.step(6 * time.Minute)
	if r := e.Tick(); !r.TimeUp || r.Points != 5 {
		t.Fatalf("11 min into the round: %+v up=%v", r.Totals, r.TimeUp)
	}
}

func postStart(h http.Handler, team string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/start", strings.NewReader(url.Values{"team": {team}}.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	h.ServeHTTP(w, r)
	return w
}

func getPage(h http.Handler, path string) string {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	return w.Body.String()
}

func TestTeamIDModes(t *testing.T) {
	kick := make(chan struct{}, 1)
	mk := func(mode string, sb bool) (*Engine, http.Handler) {
		b := &seal.Bundle{Checks: []scenario.CheckDef{flag("a", 5)}}
		b.Engine.StartButton, b.Engine.TeamID = true, mode
		if sb {
			b.Engine.Scoreboard = &scenario.Scoreboard{URL: "http://x", RoundKey: "k"}
		}
		e, _, _ := newEngine(t, b)
		e.Tick()
		return e, e.Handler(kick)
	}
	// off (default): no team field anywhere, Start works.
	e, h := mk("", false)
	if strings.Contains(getPage(h, "/start"), `name="team"`) || strings.Contains(getPage(h, "/"), "Team ID") {
		t.Fatal("off mode shows a team box")
	}
	if w := postStart(h, ""); w.Code != 200 || !e.RoundStarted() {
		t.Fatalf("off: start refused (%d)", w.Code)
	}
	// A scoreboard with no team_id means optional: the control page has the box.
	if _, h = mk("", true); !strings.Contains(getPage(h, "/"), "Team ID") {
		t.Fatal("scoreboard should imply an optional team box")
	}
	// optional: box on the control page, none required to start.
	e, h = mk("optional", false)
	if strings.Contains(getPage(h, "/start"), `name="team"`) || !strings.Contains(getPage(h, "/"), "Team ID") {
		t.Fatal("optional: wrong boxes")
	}
	if postStart(h, "").Code != 200 || !e.RoundStarted() {
		t.Fatal("optional: start refused")
	}
	// required.
	e, h = mk("required", false)
	if !strings.Contains(getPage(h, "/start"), `name="team"`) {
		t.Fatal("required: /start has no team field")
	}
	for _, bad := range []string{"", "abc", "1-2", "12-34567"} {
		if w := postStart(h, bad); w.Code != 400 || e.RoundStarted() {
			t.Fatalf("required: %q was accepted (%d)", bad, w.Code)
		}
	}
	if w := postStart(h, " 12-3456 "); w.Code != 200 || !e.RoundStarted() {
		t.Fatalf("required: valid team refused (%d)", w.Code)
	}
	if r := e.Tick(); r.Team != "12-3456" {
		t.Fatalf("team not saved: %q", r.Team)
	}
	if e2 := New(e.Paths, e.Bundle, []byte(testSecret), e.Host, e.Clock); e2.state.Team != "12-3456" {
		t.Fatal("team not persisted")
	}
}

// actMod is the student acting while a pass is running: reading it answers "q", then does "evidence".
type actMod struct{}

func (actMod) Describe() check.Desc {
	return check.Desc{Title: "Act", Fix: "none", Changes: []string{"none"}, Dedupe: "act"}
}
func (actMod) Inject(*check.Ctx) error { return nil }
func (actMod) Revert(*check.Ctx) error { return nil }
func (actMod) Check(c *check.Ctx) (check.State, string) {
	if h, ok := c.Host.(*host.Fake); ok && !host.Exists(h, "/flags/q") {
		set(h, "q", "evidence")
	}
	return check.Pass, "acted"
}

func TestAnswerGivenDuringAPassIsNotOutOfOrder(t *testing.T) {
	check.Register(&check.Type{
		Name: "test.act", Category: "Test", Summary: "answers q, then does evidence, while being read", OS: []string{"linux"},
		New:      func(p check.Params, f *check.Facts) check.Module { return actMod{} },
		Fixtures: []check.Fixture{{Name: "x", Params: check.Params{}, Fix: func(host.Host) error { return nil }}},
	})
	// The question comes first in the scenario, as forensics questions do; the answer and the change land mid-pass.
	b := &seal.Bundle{Checks: []scenario.CheckDef{
		flag("q", 6),
		{ID: "act", Type: "test.act", Points: 1},
		flag("evidence", 4, func(c *scenario.CheckDef) { c.After, c.EarlyPenalty = []string{"q"}, 3 }),
	}}
	e, _, _ := newEngine(t, b)
	if r := e.Tick(); r.Penalties != 0 || r.Points != 11 {
		t.Fatalf("answered before the change, inside one pass: %+v", r.Totals)
	}
}
