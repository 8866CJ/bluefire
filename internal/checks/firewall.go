package checks

import (
	"strings"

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
	// put the live firewall, not just its config file, back as it was
	if v, _ := styleEquals.get(orig, "ENABLED"); matches("yes", v) {
		c.Host.Run("ufw", "--force", "enable")
	} else {
		c.Host.Run("ufw", "disable")
	}
	return restoreFile(c, "conf", ufwConf)
}

const ufwDefault = "/etc/default/ufw"
const ufwRules = "/etc/ufw/user.rules"

// ufwAllowed reports whether user.rules has an allow tuple for port/proto.
func ufwAllowed(h host.Host, port, proto string) bool {
	for _, l := range strings.Split(host.ReadString(h, ufwRules), "\n") {
		f := strings.Fields(l)
		// ### tuple ### allow tcp 22 0.0.0.0/0 any 0.0.0.0/0 in
		if len(f) >= 6 && f[0] == "###" && f[1] == "tuple" && (strings.HasPrefix(f[3], "allow") || strings.HasPrefix(f[3], "limit")) && f[5] == port && (f[4] == proto || f[4] == "any") {
			return true
		}
	}
	return false
}

// ufwRule adds or deletes an allow rule; if the tool cannot run (containers
// without netfilter access) the rules file is edited directly.
func ufwRule(h host.Host, add bool, port, proto string) error {
	spec := port + "/" + proto
	if add {
		h.Run("ufw", "allow", spec)
	} else {
		h.Run("ufw", "delete", "allow", spec)
	}
	if ufwAllowed(h, port, proto) == add {
		return nil
	}
	cur := host.ReadString(h, ufwRules)
	if add {
		rule := "### tuple ### allow " + proto + " " + port + " 0.0.0.0/0 any 0.0.0.0/0 in\n-A ufw-user-input -p " + proto + " --dport " + port + " -j ACCEPT\n\n"
		if i := strings.Index(cur, "### END RULES ###"); i >= 0 {
			cur = cur[:i] + rule + cur[i:]
		} else {
			cur += rule
		}
	} else {
		var keep []string
		lines := strings.Split(cur, "\n")
		for i := 0; i < len(lines); i++ {
			f := strings.Fields(lines[i])
			if len(f) >= 6 && f[1] == "tuple" && f[5] == port && f[4] == proto {
				for i+1 < len(lines) && strings.TrimSpace(lines[i+1]) != "" {
					i++
				}
				i++ // the blank line after the rule
				continue
			}
			keep = append(keep, lines[i])
		}
		cur = strings.Join(keep, "\n")
	}
	return writeKeep(h, ufwRules, cur, 0o640)
}

func init() {
	check.Register(&check.Type{
		Name: "firewall.ufw_default", Category: "Kernel and network", OS: linux,
		Summary:  "UFW's default policy for incoming traffic is allow; scored when it is deny or reject.",
		Validate: ufwOnly,
		New: func(p P, f *Facts) check.Module {
			return &confModule{what: "UFW", path: ufwDefault, style: styleEquals, key: "DEFAULT_INPUT_POLICY", expect: "DROP|REJECT", plant: `"ACCEPT"`,
				pkg: "ufw", dedupe: "ufw:default-in", fixHint: " The supported way is `sudo ufw default deny incoming`.",
				after: func(c *Ctx) { c.Host.Run("ufw", "reload") }}
		},
		Fixtures: []check.Fixture{{Name: "deny", Fix: func(h host.Host) error {
			if _, code, err := h.Run("ufw", "default", "deny", "incoming"); err != nil || code != 0 {
				return setFile(h, styleEquals, ufwDefault, "DEFAULT_INPUT_POLICY", `"DROP"`)
			}
			return nil
		}}},
	})
	ruleParams := []check.Param{{Name: "port", Kind: "int", Required: true, Help: "Port number."},
		{Name: "proto", Kind: "enum", Enum: []string{"tcp", "udp"}, Default: "tcp", Help: "Protocol."}}
	check.Register(&check.Type{
		Name: "firewall.ufw_extra_rule", Category: "Kernel and network", OS: linux,
		Summary: "UFW allows a port no required service uses (telnet, an old backdoor port); scored when the rule is deleted.",
		Params:  ruleParams, Validate: ufwOnly,
		New:      func(p P, f *Facts) check.Module { return &ufwRuleCheck{port: p.Str("port"), proto: p.Str("proto")} },
		Fixtures: []check.Fixture{{Name: "telnet", Params: P{"port": 23}, Fix: func(h host.Host) error { return ufwRule(h, false, "23", "tcp") }}},
	})
	check.Register(&check.Type{
		Name: "firewall.ufw_required_rule", Category: "Kernel and network", OS: linux, Penalty: true,
		Summary: "UFW must keep allowing the port of a critical service; penalty if the rule is removed.",
		Params:  ruleParams, Validate: ufwOnly,
		New: func(p P, f *Facts) check.Module {
			return &ufwRuleCheck{port: p.Str("port"), proto: p.Str("proto"), required: true}
		},
		Fixtures: []check.Fixture{{Name: "http", Params: P{"port": 80}, Break: func(h host.Host) error { return ufwRule(h, false, "80", "tcp") },
			Restore: func(h host.Host) error { return ufwRule(h, true, "80", "tcp") }}},
	})
}

type ufwRuleCheck struct {
	port, proto string
	required    bool
}

func (m *ufwRuleCheck) Describe() Desc {
	spec := m.port + "/" + m.proto
	if m.required {
		return Desc{Title: "Firewall no longer allows " + spec + ", which a critical service needs",
			Fix:     "`sudo ufw allow " + spec + "`. Required services must stay reachable.",
			Changes: []string{"ensure ufw allows " + spec}, Dedupe: "ufw:rule:" + spec}
	}
	return Desc{Title: "Removed unnecessary firewall rule allowing " + spec,
		Fix:     "`sudo ufw status numbered`, then `sudo ufw delete allow " + spec + "`. Only ports of required services should be open.",
		Changes: []string{"add ufw rule: allow " + spec}, Dedupe: "ufw:rule:" + spec}
}
func (m *ufwRuleCheck) Inject(c *Ctx) error {
	if !host.Exists(c.Host, ufwConf) {
		if err := c.Host.PkgInstall("ufw"); err != nil {
			return err
		}
		c.Stash["installed"] = "ufw"
	}
	if ufwAllowed(c.Host, m.port, m.proto) {
		if m.required {
			return nil
		}
		return ev2("ufw already allows %s/%s on the base image", m.port, m.proto)
	}
	c.Stash["added"] = "1"
	return ufwRule(c.Host, true, m.port, m.proto)
}
func (m *ufwRuleCheck) Check(c *Ctx) (check.State, string) {
	ok := ufwAllowed(c.Host, m.port, m.proto)
	e := ev("ufw allow rule for %s/%s present: %v", m.port, m.proto, ok)
	if ok == m.required {
		return check.Pass, e
	}
	return check.Fail, e
}
func (m *ufwRuleCheck) Revert(c *Ctx) error {
	if c.Stash["installed"] != "" {
		return c.Host.PkgRemove("ufw")
	}
	if c.Stash["added"] != "" && ufwAllowed(c.Host, m.port, m.proto) {
		return ufwRule(c.Host, false, m.port, m.proto)
	}
	return nil
}
