package coverage

import (
	"strings"
	"testing"

	"bluefire/internal/build"
	_ "bluefire/internal/checks"
	"bluefire/internal/engine"
	"bluefire/internal/host"
	"bluefire/internal/scenario"
	"bluefire/scenarios"
)

func TestCoverage(t *testing.T) {
	src, _ := scenarios.FS.ReadFile("ubuntu2204-easy.yaml")
	res, ds := scenario.Load("s", src, nil)
	if res == nil {
		t.Fatal(ds)
	}
	h := host.NewFakeLinux("ubuntu", "22.04")
	h.WriteFile(build.Marker("linux"), nil, 0o644)
	out, err := build.Apply(res, h, build.Options{EngineBin: []byte("engine"), Paths: engine.DefaultPaths("linux"), KeepTools: true})
	if err != nil {
		t.Fatal(err)
	}
	// A "hardening script" that fixes two things, misses the rest, and breaks SSH.
	script := func() (int, error) {
		h.Run("ufw", "enable")
		h.PkgRemove("hydra")
		h.ServiceSet("ssh", host.Disabled, host.Bool(false))
		return 0, nil
	}
	r, err := Run(out.Bundle, h, "harden.sh", script)
	if err != nil {
		t.Fatal(err)
	}
	if r.Fixed != 2 || r.Broke != 1 || r.Scorable != 14 || r.Missed != 12 || r.ScoreBefore != 0 || r.ScoreAfter != 6+5-5 {
		t.Fatalf("%+v", r)
	}
	if r.Rows[0].Outcome != "broke" || !strings.Contains(r.Rows[0].Title, "ssh") {
		t.Fatalf("broken items must be listed first: %+v", r.Rows[0])
	}
	txt := r.Text()
	for _, want := range []string{"fixed 2 of 14 scored checks (14%)", "BROKE", "MISSED", "fix: "} {
		if !strings.Contains(txt, want) {
			t.Errorf("text report lacks %q:\n%s", want, txt)
		}
	}
	if !strings.Contains(r.HTML(), `class="broke"`) {
		t.Error("html report lacks the broken row")
	}
}
