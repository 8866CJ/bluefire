// Package invariants holds black-box tests that look at every check of every
// shipped scenario. They use only exported APIs and the in-memory fake hosts.
// Requirements: tests/TEST-PLAN.md (BF-C*, BF-S*).
package invariants

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"bluefire/internal/build"
	"bluefire/internal/check"
	_ "bluefire/internal/checks"
	"bluefire/internal/engine"
	"bluefire/internal/host"
	"bluefire/internal/scenario"
)

var seeds = []int64{1, 2, 3}

func scenarioFiles(t testing.TB) []string {
	t.Helper()
	fs, err := filepath.Glob(filepath.Join("..", "..", "scenarios", "*.yaml"))
	if err != nil || len(fs) == 0 {
		t.Fatalf("no scenarios found: %v", err)
	}
	sort.Strings(fs)
	return fs
}

func load(t testing.TB, file string, seed int64) *scenario.Resolved {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	res, diags := scenario.Load(filepath.Base(file), data, &seed)
	if res == nil {
		t.Fatalf("%s seed %d invalid: %v", file, seed, diags)
	}
	return res
}

// stock returns a fresh fake machine of the scenario's OS: what the lab clones before building.
func stock(res *scenario.Resolved) *host.Fake {
	var h *host.Fake
	switch res.Facts.OS {
	case "windows":
		h = host.NewFakeWindows(strings.Contains(res.Scenario.Target.OS, "server"))
		if res.Facts.Domain != "" {
			for _, g := range []string{"Domain Admins", "Enterprise Admins"} {
				h.GroupAdd(g)
			}
			for _, sv := range []string{"NTDS", "DNS", "Kdc", "Netlogon"} {
				h.AddService(sv, host.Auto, true)
			}
		}
	case "freebsd":
		h = host.NewFakeFreeBSD()
	default:
		h = host.NewFakeLinux(res.Scenario.Target.OS, "22.04")
	}
	h.WriteFile(build.Marker(h.OS()), nil, 0o644)
	return h
}

// built is a scenario applied to a stock fake machine.
type built struct {
	Res   *scenario.Resolved
	H     *host.Fake
	Stock string // snapshot before the build
	Out   *build.Result
	Paths engine.Paths
}

func buildImage(t testing.TB, file string, seed int64) *built {
	t.Helper()
	res := load(t, file, seed)
	h := stock(res)
	snap := h.Snapshot()
	p := enginePaths(h.OS())
	out, err := build.Apply(res, h, build.Options{EngineBin: []byte("\x7fELF fake engine"), Paths: p, KeepTools: true})
	if err != nil {
		t.Fatalf("%s seed %d: build failed: %v", filepath.Base(file), seed, err)
	}
	return &built{Res: res, H: h, Stock: snap, Out: out, Paths: p}
}

func (b *built) ctx(id string) *check.Ctx {
	return &check.Ctx{Host: b.H, Stash: b.Out.Bundle.Stash[id]}
}

// module rebuilds a check's module the way the engine does: from sealed parameters.
func (b *built) module(c scenario.CheckDef) (check.Module, *check.Type) {
	t := check.Lookup(c.Type)
	p := t.WithDefaults(c.Params)
	if t.Seal != nil {
		p = t.Seal(p)
	}
	return t.New(p, &b.Res.Facts), t
}

func name(file string) string { return strings.TrimSuffix(filepath.Base(file), ".yaml") }

func scenarioModule(b *built, c scenario.CheckDef) (check.Module, *check.Type) {
	return scenario.Module(&c, &b.Res.Facts)
}

type fclock struct {
	wall time.Time
	boot time.Duration
}

func (c *fclock) Wall() time.Time          { return c.wall }
func (c *fclock) SinceBoot() time.Duration { return c.boot }
func (c *fclock) BootID() string           { return "boot-1" }
func (c *fclock) Active() time.Duration    { return c.boot }
func (c *fclock) advance(d time.Duration)  { c.wall, c.boot = c.wall.Add(d), c.boot+d }

// engineFor builds the scenario with the real engine around it, like a freshly booted image.
func engineFor(t testing.TB, b *built) (*engine.Engine, *fclock) {
	t.Helper()
	dir := t.TempDir()
	p := engine.PathsIn(filepath.Join(dir, "opt"), filepath.Join(dir, "var"), "bluefire-engine")
	os.MkdirAll(p.Dir, 0o755)
	bin, _ := b.H.ReadFile(b.Paths.Engine)
	os.WriteFile(p.Engine, bin, 0o755)
	clk := &fclock{wall: time.Date(2026, 1, 10, 9, 0, 0, 0, time.UTC), boot: 5 * time.Minute}
	return engine.New(p, b.Out.Bundle, b.Out.Secret, b.H, clk), clk
}

// strict turns reported-but-unproven findings into failures (BF_STRICT=1).
func strict() bool { return os.Getenv("BF_STRICT") == "1" }

// enginePaths are the engine's install paths on the target OS, spelled with
// that OS's separator (engine.DefaultPaths uses the test machine's).
func enginePaths(goos string) engine.Paths {
	if goos == "windows" {
		d, v := `C:\Bluefire`, `C:\ProgramData\Bluefire`
		return engine.Paths{Dir: d, Data: v, Engine: d + `\bluefire-engine.exe`, Bundle: d + `\image.dat`, ID: v + `\id`, State: v + `\state.dat`, Anchor: d + `\image.idx`, Report: d + `\ScoreReport.html`}
	}
	d, v := "/opt/bluefire", "/var/lib/bluefire"
	return engine.Paths{Dir: d, Data: v, Engine: d + "/bluefire-engine", Bundle: d + "/image.dat", ID: v + "/id", State: v + "/state.dat", Anchor: d + "/image.idx", Report: d + "/ScoreReport.html"}
}

// known marks a test body that currently fails because the code is wrong. The
// body returns its problems; with problems the test is skipped and names the
// finding, and when the problems disappear the test fails so the mark is removed.
func known(t *testing.T, finding, why string, problems []string) {
	t.Helper()
	switch {
	case len(problems) == 0 && !strict():
		t.Errorf("%s no longer reproduces: remove the xfail", finding)
	case len(problems) > 0 && !strict():
		t.Skipf("KNOWN %s: %s\n%s", finding, why, strings.Join(problems, "\n"))
	case len(problems) > 0:
		t.Errorf("%s: %s\n%s", finding, why, strings.Join(problems, "\n"))
	}
}

// oracleSeeds: two seeds normally, one under -short (the mutation runs use -short).
func oracleSeeds() []int64 {
	if testing.Short() {
		return []int64{1}
	}
	return []int64{1, 2}
}
