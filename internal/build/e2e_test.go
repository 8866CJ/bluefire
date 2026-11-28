package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "bluefire/internal/checks"
	"bluefire/internal/engine"
	"bluefire/internal/host"
	"bluefire/internal/scenario"
)

type fakeClock struct {
	wall time.Time
	boot time.Duration
	id   string
}

func (c *fakeClock) Wall() time.Time          { return c.wall }
func (c *fakeClock) SinceBoot() time.Duration { return c.boot }
func (c *fakeClock) BootID() string           { return c.id }
func (c *fakeClock) advance(d time.Duration)  { c.wall, c.boot = c.wall.Add(d), c.boot+d }

func loadScenario(t *testing.T, name string, seed int64) *scenario.Resolved {
	t.Helper()
	path := filepath.Join("..", "..", "scenarios", name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	res, diags := scenario.Load(name, data, &seed)
	if res == nil {
		t.Fatalf("scenario invalid: %v", diags)
	}
	return res
}

// builtImage builds a scenario onto a fake machine and returns an engine for it.
func builtImage(t *testing.T, name string, seed int64) (*scenario.Resolved, *host.Fake, *engine.Engine, *fakeClock) {
	t.Helper()
	res := loadScenario(t, name, seed)
	var h *host.Fake
	if res.Facts.OS == "windows" {
		h = host.NewFakeWindows(strings.Contains(res.Scenario.Target.OS, "server"))
	} else {
		h = host.NewFakeLinux(res.Scenario.Target.OS, "22.04")
	}
	h.WriteFile(Marker(h.OS()), nil, 0o644)
	dir := t.TempDir()
	p := engine.PathsIn(filepath.Join(dir, "opt"), filepath.Join(dir, "var"), "bluefire-engine")
	os.MkdirAll(p.Dir, 0o755)
	out, err := Apply(res, h, Options{EngineBin: []byte("\x7fELF fake engine"), Paths: p, DebugPass: "coach"})
	if err != nil {
		t.Fatal(err)
	}
	// The fake wrote the engine into its own filesystem; mirror it so the integrity check has a file.
	bin, _ := h.ReadFile(p.Engine)
	os.WriteFile(p.Engine, bin, 0o755)
	clk := &fakeClock{wall: time.Date(2026, 1, 10, 9, 0, 0, 0, time.UTC), boot: 5 * time.Minute, id: "boot-1"}
	return res, h, engine.New(p, out.Bundle, out.Secret, h, clk), clk
}

func TestEndToEndUbuntuEasy(t *testing.T) {
	res, h, e, clk := builtImage(t, "ubuntu2204-easy.yaml", 1001)

	// 1. A freshly built image scores zero with no penalties and no flags.
	r := e.Tick()
	if r.Points != 0 || r.Penalties != 0 || r.Found != 0 || len(r.Flags) != 0 {
		t.Fatalf("clean image: %+v flags=%v", r.Totals, r.Flags)
	}
	if r.Max != res.MaxPoints() || r.Max != 52 {
		t.Fatalf("max = %d, want %d", r.Max, res.MaxPoints())
	}

	// 2. Nothing readable on the image gives the answers away.
	snap := h.Snapshot()
	for _, leak := range []string{"rm-intruder", "user.unauthorized", "ssh.setting", "PermitRootLogin to", res.Vars["intruder"] + "\" is", "journal.json"} {
		if strings.Contains(snap, leak) {
			t.Errorf("image leaks %q in plaintext", leak)
		}
	}

	// 3. Fix everything the way a competitor would.
	sshd := "/etc/ssh/sshd_config"
	fix := func(path, old, new string) {
		t.Helper()
		s := host.ReadString(h, path)
		if !strings.Contains(s, old) {
			t.Fatalf("%s does not contain %q:\n%s", path, old, s)
		}
		h.WriteFile(path, []byte(strings.Replace(s, old, new, 1)), 0o644)
	}
	h.UserDel(res.Vars["intruder"])
	h.GroupDelMember("sudo", "mina")
	fix(sshd, "PermitRootLogin yes", "PermitRootLogin no")
	fix(sshd, "PermitEmptyPasswords yes", "PermitEmptyPasswords no")
	fix("/etc/login.defs", "PASS_MAX_DAYS\t99999", "PASS_MAX_DAYS\t90")
	fix("/etc/sysctl.conf", "net.ipv4.tcp_syncookies = 0", "net.ipv4.tcp_syncookies = 1")
	h.PolicySet("sysctl", "net.ipv4.tcp_syncookies", "1")
	h.Run("ufw", "enable")
	h.PkgRemove("hydra")
	h.ServiceSet("vsftpd", host.Disabled, host.Bool(false))
	h.Remove("/home/tobias/Music/" + res.Vars["tune"])
	h.Remove("/home/kestrel/Documents/logins.txt")
	clk.advance(time.Minute)
	r = e.Tick()
	if r.Points != 52 || r.Penalties != 0 || r.Found != r.Scored {
		t.Fatalf("after fixing everything: %+v\n%s", r.Totals, dump(r))
	}
	if r.Elapsed != 60 {
		t.Errorf("elapsed = %d, want 60", r.Elapsed)
	}

	// 4. Break a required item: the critical service.
	h.ServiceSet("ssh", "", host.Bool(false))
	clk.advance(time.Minute)
	r = e.Tick()
	if r.Penalties != -5 || r.Points != 52 {
		t.Fatalf("after stopping ssh: %+v", r.Totals)
	}
	// 5. Undo a fix: points are lost again, and the event log records it all.
	h.Run("ufw", "disable")
	clk.advance(time.Minute)
	r = e.Tick()
	if r.Points != 46 {
		t.Fatalf("after disabling ufw: %+v", r.Totals)
	}
	kinds := map[string]int{}
	for _, ev := range r.Events {
		kinds[ev.Kind]++
		if ev.Evidence == "" {
			t.Errorf("event %d has no evidence", ev.Seq)
		}
	}
	if kinds["gained"] != 11 || kinds["penalty"] != 1 || kinds["lost"] != 1 {
		t.Errorf("events: %v", kinds)
	}
	// The competitor report must not reveal unscored items.
	page := r.HTML(false)
	if strings.Contains(page, "UFW") || strings.Contains(page, "evidence") {
		t.Error("competitor report reveals an unscored item or evidence")
	}
	if !strings.Contains(r.HTML(true), "ufw.conf has ENABLED=no") {
		t.Error("debug view lacks evidence")
	}

	// 6. Revert restores the machine.
	if errs := Revert(h, e.Paths, e.Bundle, nil); len(errs) > 0 {
		t.Fatal(errs)
	}
	if _, ok := host.FindUser(h, "pavel"); ok {
		t.Error("revert left a base account behind")
	}
}

func dump(r *engine.Report) string {
	var b strings.Builder
	for _, a := range r.Awards {
		b.WriteString(a.ID + " " + a.State.String() + " " + a.Evidence + "\n")
	}
	return b.String()
}
