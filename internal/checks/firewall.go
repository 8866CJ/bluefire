package checks

import (
	"bluefire/internal/check"
	"bluefire/internal/host"
)

const ufwConf = "/etc/ufw/ufw.conf"

func ufwOnly(p P, f *Facts) []string {
	if f.Firewall != "" && f.Firewall != "ufw" {
		return []string{"the scenario names " + f.Firewall + " as its firewall; UFW checks do not apply (use the checks for that firewall or set firewall: ufw)"}
	}
	return nil
}

// ufw runs the ufw tool; on hosts where it cannot manage the kernel (some
// containers) the config file is edited instead, which is what ufw reads at boot.
func ufwEnable(h host.Host, on bool) error {
	arg := []string{"disable"}
	val := "no"
	if on {
		arg, val = []string{"--force", "enable"}, "yes"
	}
	h.Run("ufw", arg...)
	if v, _ := styleEquals.get(host.ReadString(h, ufwConf), "ENABLED"); v != val {
		return setFile(h, styleEquals, ufwConf, "ENABLED", val)
	}
	return nil
}

func init() {
	check.Register(&check.Type{
		Name: "firewall.ufw_enabled", Category: "Kernel and network", OS: linux,
		Summary:  "UFW is turned off; scored when it is enabled.",
		Validate: ufwOnly,
		New:      func(p P, f *Facts) check.Module { return &ufwEnabled{} },
		Fixtures: []check.Fixture{{Name: "enable", Fix: func(h host.Host) error { return ufwEnable(h, true) }}},
	})
}

type ufwEnabled struct{}

func (m *ufwEnabled) Describe() Desc {
	return Desc{Title: "Firewall (UFW) enabled", Fix: "Run `sudo ufw enable`.",
		Changes: []string{"install ufw if missing", "disable ufw"}, Dedupe: "ufw:enabled"}
}

func (m *ufwEnabled) Inject(c *Ctx) error {
	if ok, _, _ := c.Host.Package("ufw"); !ok {
		c.Stash["installed"] = "ufw"
		if err := c.Host.PkgInstall("ufw"); err != nil {
			return err
		}
	}
	saveFile(c, "conf", ufwConf)
	return ufwEnable(c.Host, false)
}

func (m *ufwEnabled) Check(c *Ctx) (check.State, string) {
	if !host.Exists(c.Host, ufwConf) {
		return check.Fail, "ufw is not installed (" + ufwConf + " missing)"
	}
	v, _ := styleEquals.get(host.ReadString(c.Host, ufwConf), "ENABLED")
	if matches("yes", v) {
		return check.Pass, "ufw.conf has ENABLED=yes"
	}
	return check.Fail, ev("ufw.conf has ENABLED=%s", v)
}

func (m *ufwEnabled) Revert(c *Ctx) error {
	if c.Stash["installed"] != "" {
		return c.Host.PkgRemove("ufw")
	}
	orig, ok := c.Stash["conf"]
	if !ok {
		return nil
	}
	if v, _ := styleEquals.get(orig, "ENABLED"); matches("yes", v) {
		c.Host.Run("ufw", "--force", "enable")
	}
	return restoreFile(c, "conf", ufwConf)
}
