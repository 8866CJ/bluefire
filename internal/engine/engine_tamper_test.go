package engine

import (
	"os"
	"testing"
	"time"

	"bluefire/internal/scenario"
	"bluefire/internal/seal"
)

// bootedEngine is an image 40 s after its first boot on a new machine.
func bootedEngine(t *testing.T) (*Engine, *testClock) {
	b := &seal.Bundle{Checks: []scenario.CheckDef{flag("a", 5)}}
	b.Engine.StopPenalty = 3
	e, _, clk := newEngine(t, b)
	clk.boot, clk.id = 40*time.Second, "b1"
	return e, clk
}

// run lets d pass with a scoring pass every minute.
func run(e *Engine, clk *testClock, d time.Duration) {
	for ; d > 0; d -= time.Minute {
		clk.step(time.Minute)
		e.Tick()
	}
}

func wantFlags(t *testing.T, e *Engine, want string, what string) {
	t.Helper()
	if got := flags(e.Tick()); got != want {
		t.Fatalf("%s: flags %q, want %q", what, got, want)
	}
}

// Situation 1: the image built elsewhere boots for the first time; its clock is days off.
func TestFirstBootOnAnotherMachine(t *testing.T) {
	e, clk := bootedEngine(t)
	clk.wall = clk.wall.Add(-72 * time.Hour)
	wantFlags(t, e, "", "first pass")
	clk.step(time.Minute)
	wantFlags(t, e, "", "second pass")
}

// Situation 2: the clock is wrong at boot and time sync steps it a minute later (either way).
func TestTimeSyncStepAfterBoot(t *testing.T) {
	for _, step := range []time.Duration{-7 * time.Minute, 7 * time.Minute, 3 * time.Hour} {
		e, clk := bootedEngine(t)
		wantFlags(t, e, "", "first pass")
		clk.step(time.Minute)
		clk.wall = clk.wall.Add(step)
		wantFlags(t, e, "", "pass after time sync")
		clk.step(time.Minute)
		wantFlags(t, e, "", "pass after that")
	}
}

// Situation 3: suspend, and a VM pause whose wall clock catches up by a few minutes.
func TestPauseIsNotAJump(t *testing.T) {
	e, clk := bootedEngine(t)
	e.Tick()
	run(e, clk, time.Hour)
	e.state.Flags = nil
	clk.wall = clk.wall.Add(4 * time.Minute) // paused for 4 min, guest monotonic time did not move
	wantFlags(t, e, "", "short pause")
	clk.wall = clk.wall.Add(40 * time.Minute) // looks like a snapshot revert: still flagged
	wantFlags(t, e, "time-jump", "long jump")
}

// Situation 4: ordinary reboot, and a reboot whose RTC is behind until time sync corrects it.
func TestRebootWithWrongClockThenSync(t *testing.T) {
	e, clk := bootedEngine(t)
	clk.step(30 * time.Minute)
	e.state.Seq = 1 // pretend several passes
	e.state.LastWall, e.state.LastBoot, e.state.LastActive = clk.wall, int64(clk.boot/time.Second), int64(clk.boot/time.Second)
	e.state.BootID = "b1"
	clk.id, clk.boot, clk.slept, clk.wall = "b2", 30*time.Second, 0, clk.wall.Add(-10*time.Minute)
	wantFlags(t, e, "", "pass at boot with the clock behind")
	clk.step(time.Minute)
	clk.wall = clk.wall.Add(12 * time.Minute) // time sync
	wantFlags(t, e, "", "pass after time sync")
	if !e.backFrom.IsZero() {
		t.Fatal("pending rollback not cleared")
	}
}

func TestRebootClockStaysBehindIsFlagged(t *testing.T) {
	e, clk := bootedEngine(t)
	e.Tick()
	run(e, clk, 30*time.Minute)
	e.state.Flags = nil
	clk.id, clk.boot, clk.wall = "b2", 30*time.Second, clk.wall.Add(-2*time.Hour)
	wantFlags(t, e, "", "pass at boot")
	run(e, clk, 5*time.Minute)
	wantFlags(t, e, "", "still early")
	run(e, clk, 5*time.Minute)
	clk.step(time.Minute) // past the early window, clock never corrected
	wantFlags(t, e, "clock-rollback", "clock set back for good")
}

// Windows Fast Startup: the boot id and uptime counters do not tell a new boot, the engine restarts.
func TestFastStartupResume(t *testing.T) {
	e, clk := bootedEngine(t)
	e.Tick()
	run(e, clk, time.Hour)
	e.state.Flags, e.state.Fines = nil, nil
	// counters restart under the same id, 8 hours later
	clk.boot, clk.wall = 25*time.Second, clk.wall.Add(8*time.Hour)
	e2 := New(e.Paths, e.Bundle, e.secret, e.Host, clk)
	wantFlags(t, e2, "", "after resume with reset counters")
	// the uptime counter kept running but excludes the time off, wall clock ran ahead
	run(e, clk, time.Hour)
	clk.wall = clk.wall.Add(6 * time.Hour)
	e3 := New(e.Paths, e.Bundle, e.secret, e.Host, clk)
	wantFlags(t, e3, "", "restarted engine after hibernation")
}

// Situation 5: the disk is copied to another host while powered off; new boot, new clock.
func TestCopiedToAnotherHost(t *testing.T) {
	e, clk := bootedEngine(t)
	e.Tick()
	run(e, clk, 20*time.Minute)
	e.state.Flags = nil
	clk.id, clk.boot, clk.wall = "other-host-boot", 45*time.Second, clk.wall.Add(26*time.Hour)
	e2 := New(e.Paths, e.Bundle, e.secret, e.Host, clk)
	wantFlags(t, e2, "", "first boot on the other host")
}

// Real tampering that must still show.
func TestRealTamperStillFlagged(t *testing.T) {
	e, clk := bootedEngine(t)
	e.Tick()
	run(e, clk, 30*time.Minute)
	e.state.Flags, e.state.Fines = nil, nil
	clk.step(10 * time.Minute)
	if r := e.Tick(); flags(r) != "engine-stopped" || r.Penalties != -3 {
		t.Fatalf("stop: %q %+v", flags(r), r.Totals)
	}
	clk.wall, clk.boot = clk.wall.Add(-90*time.Minute), clk.boot+time.Minute
	wantFlags(t, e, "engine-stopped,clock-rollback", "rollback")
	clk.wall, clk.boot = clk.wall.Add(3*time.Hour), clk.boot+time.Minute
	wantFlags(t, e, "engine-stopped,clock-rollback,time-jump", "snapshot revert")
}

func TestIntegrityTolerance(t *testing.T) {
	e, clk := bootedEngine(t)
	os.WriteFile(e.Paths.Engine, []byte("orig"), 0o755)
	e.Bundle.EngineSHA = seal.SHA256Hex([]byte("orig"))
	wantFlags(t, e, "", "intact")
	// an unreadable binary (here: a directory) is a hiccup for two passes, then a flag
	os.Remove(e.Paths.Engine)
	os.Mkdir(e.Paths.Engine, 0o755)
	clk.step(time.Minute)
	wantFlags(t, e, "", "locked once")
	clk.step(time.Minute)
	wantFlags(t, e, "", "locked twice")
	clk.step(time.Minute)
	wantFlags(t, e, "integrity", "locked for good")
	// a missing or replaced binary is flagged at once
	os.Remove(e.Paths.Engine)
	e.state.Flags, e.integErr = nil, 0
	clk.step(time.Minute)
	wantFlags(t, e, "integrity", "missing")
}
