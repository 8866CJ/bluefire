package checks

import (
	"strings"

	"bluefire/internal/check"
	"bluefire/internal/host"
)

func init() {
	check.Register(&check.Type{
		Name: "bsd.kld_module", Category: "Kernel and network", OS: freebsd,
		Summary: "A kernel module the machine does not need is loaded and set to load at boot (Linux ABI, a tap or bridge driver, DTrace…); scored when it is unloaded and no longer autoloaded from loader.conf or rc.conf's kld_list.",
		Params:  []check.Param{str("module", "Kernel module file name without .ko, e.g. linux64, if_tap, dtraceall.", true)},
		New:     func(p P, f *Facts) check.Module { return &kldModule{p.Str("module")} },
		Fixtures: []check.Fixture{{Name: "linux64", Params: P{"module": "linux64"}, Fix: func(h host.Host) error {
			h.PolicySet("kld", "linux64", "0")
			return setFile(h, shStyle{}, "/boot/loader.conf", "linux64_load", "NO")
		}}},
	})
	check.Register(&check.Type{
		Name: "bsd.chflags", Category: "Files and permissions", OS: freebsd,
		Summary: "A file was made immutable or append-only with chflags (schg, sappnd, uchg, uappnd) so that nobody can clean it up; scored when the flag is cleared or the file is deleted. Plant it on a file another check cares about only if that check comes first.",
		Params: []check.Param{str("path", "Existing file.", true),
			{Name: "flag", Kind: "enum", Enum: []string{"schg", "sappnd", "uchg", "uappnd"}, Default: "schg", Help: "Flag to set."}},
		New: func(p P, f *Facts) check.Module { return &chflagsCheck{p.Str("path"), p.Str("flag")} },
		Fixtures: []check.Fixture{
			{Name: "schg", Params: P{"path": "/etc/hosts"}, Fix: func(h host.Host) error { return h.PolicySet("flags", "/etc/hosts", "noschg") }},
			{Name: "uappnd", Params: P{"path": "/etc/profile", "flag": "uappnd"}, Fix: func(h host.Host) error { return h.PolicySet("flags", "/etc/profile", "nouappnd") }}},
	})
}

type kldModule struct{ mod string }

func (m *kldModule) Describe() Desc {
	return Desc{Title: "Kernel module " + m.mod + " unloaded and no longer loaded at boot",
		Fix:     "`sudo kldunload " + m.mod + "`, then remove `" + m.mod + "_load=\"YES\"` from /boot/loader.conf (and " + m.mod + " from kld_list in /etc/rc.conf).",
		Changes: []string{"kldload " + m.mod, "set " + m.mod + "_load=\"YES\" in /boot/loader.conf"}, Dedupe: "kld:" + m.mod}
}
func (m *kldModule) Inject(c *Ctx) error {
	if v, _ := c.Host.PolicyGet("kld", m.mod); v != "1" {
		if err := c.Host.PolicySet("kld", m.mod, "1"); err != nil {
			return err
		}
		c.Stash["loaded"] = "1"
	}
	return plantConf(c, shStyle{}, "/boot/loader.conf", m.mod+"_load", "YES")
}
func (m *kldModule) Check(c *Ctx) (check.State, string) {
	v, err := c.Host.PolicyGet("kld", m.mod)
	if err != nil {
		return check.Unknown, err.Error()
	}
	if v == "1" {
		return check.Fail, m.mod + " is loaded in the running kernel"
	}
	if l, ok := layered(m.mod+"_load", loaderConfFiles...)(c.Host); ok && matches("yes", l) {
		return check.Fail, "loader.conf loads " + m.mod + " at boot"
	}
	if l, _ := rcGet(c.Host, "kld_list"); contains(strings.Fields(l), m.mod) || contains(strings.Fields(l), m.mod+".ko") {
		return check.Fail, "rc.conf's kld_list loads " + m.mod + " at boot"
	}
	return check.Pass, m.mod + " is not loaded and not loaded at boot"
}
func (m *kldModule) Revert(c *Ctx) error {
	if err := revertConf(c, shStyle{}, "/boot/loader.conf", m.mod+"_load"); err != nil {
		return err
	}
	if c.Stash["loaded"] != "" {
		if v, _ := c.Host.PolicyGet("kld", m.mod); v == "1" {
			return c.Host.PolicySet("kld", m.mod, "0")
		}
	}
	return nil
}

type chflagsCheck struct{ path, flag string }

func (m *chflagsCheck) Describe() Desc {
	return Desc{Title: "Cleared the " + m.flag + " flag on " + m.path,
		Fix:     "`ls -lo " + m.path + "` shows file flags. `sudo chflags no" + m.flag + " " + m.path + "` clears it (system flags need securelevel 0 or lower), then fix or delete the file.",
		Changes: []string{"chflags " + m.flag + " " + m.path}, Dedupe: "flags:" + m.path}
}
func (m *chflagsCheck) has(c *Ctx) (bool, string, error) {
	v, err := c.Host.PolicyGet("flags", m.path)
	return err == nil && contains(strings.Split(v, ","), m.flag), v, err
}
func (m *chflagsCheck) Inject(c *Ctx) error {
	has, _, err := m.has(c)
	if err != nil {
		return ev2("%s: %v", m.path, err)
	}
	if has {
		return ev2("%s already has the %s flag on the base image", m.path, m.flag)
	}
	c.Stash["set"] = "1"
	return c.Host.PolicySet("flags", m.path, m.flag)
}
func (m *chflagsCheck) Check(c *Ctx) (check.State, string) {
	has, v, err := m.has(c)
	if err != nil {
		if !host.Exists(c.Host, m.path) {
			return check.Pass, m.path + " was deleted"
		}
		return check.Unknown, err.Error()
	}
	if has {
		return check.Fail, ev("%s still has flags %s", m.path, v)
	}
	return check.Pass, ev("%s has flags %q", m.path, v)
}
func (m *chflagsCheck) Revert(c *Ctx) error {
	if c.Stash["set"] == "" {
		return nil
	}
	if has, _, _ := m.has(c); has {
		return c.Host.PolicySet("flags", m.path, "no"+m.flag)
	}
	return nil
}
