package checks

import (
	"regexp"
	"strings"

	"bluefire/internal/check"
	"bluefire/internal/host"
)

const (
	pamPassword  = "/etc/pam.d/common-password"
	pamAuth      = "/etc/pam.d/common-auth"
	pwqualityCnf = "/etc/security/pwquality.conf"
	faillockCnf  = "/etc/security/faillock.conf"
)

// pamLine returns the first active line in a PAM file that loads module.
func pamLine(content, module string) (string, bool) {
	for _, l := range strings.Split(content, "\n") {
		t := strings.TrimSpace(l)
		if t != "" && t[0] != '#' && strings.Contains(t, module) {
			return l, true
		}
	}
	return "", false
}

// pamOpt reads key=value (or a bare flag) from a PAM line.
func pamOpt(line, key string) (string, bool) {
	for _, f := range strings.Fields(line) {
		if f == key {
			return "", true
		}
		if strings.HasPrefix(f, key+"=") {
			return f[len(key)+1:], true
		}
	}
	return "", false
}

// pamSetOpt sets, replaces or (value == absent) removes an option on the line
// that loads module. The line must exist.
func pamSetOpt(content, module, key, value string) string {
	lines := strings.Split(content, "\n")
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if t == "" || t[0] == '#' || !strings.Contains(t, module) {
			continue
		}
		var out []string
		for _, f := range strings.Fields(l) {
			if f == key || strings.HasPrefix(f, key+"=") {
				continue
			}
			out = append(out, f)
		}
		if value != absent {
			if value == "" {
				out = append(out, key)
			} else {
				out = append(out, key+"="+value)
			}
		}
		// keep the conventional tab layout: type, control, module + options
		if len(out) >= 3 {
			ctl := 2
			if strings.HasPrefix(out[1], "[") {
				for ctl < len(out) && !strings.HasSuffix(out[ctl-1], "]") {
					ctl++
				}
			}
			lines[i] = out[0] + "\t" + strings.Join(out[1:ctl], " ") + "\t" + strings.Join(out[ctl:], " ")
		} else {
			lines[i] = strings.Join(out, " ")
		}
		break
	}
	return strings.Join(lines, "\n")
}

func init() {
	check.Register(&check.Type{
		Name: "policy.pam_pwquality", Category: "Password policy", OS: linux,
		Summary: "A password-quality rule (pam_pwquality) is weak; scored when it meets the expectation.",
		Params: []check.Param{
			{Name: "key", Kind: "enum", Enum: []string{"minlen", "dcredit", "ucredit", "lcredit", "ocredit", "minclass", "difok", "maxrepeat", "dictcheck", "enforce_for_root"}, Required: true, Help: "pwquality option."},
			str("expect", "Expected value, e.g. `>=10` for minlen or `<=-1` for a credit.", true),
			str("plant", "Weak value to plant, e.g. `4`.", true),
		},
		New: func(p P, f *Facts) check.Module {
			return &pwquality{p.Str("key"), p.Str("expect"), p.Str("plant")}
		},
		Fixtures: []check.Fixture{
			{Name: "minlen-conf", Params: P{"key": "minlen", "expect": ">=10", "plant": "4"},
				Fix: func(h host.Host) error { return setFile(h, styleSysctl, pwqualityCnf, "minlen", "12") }},
			{Name: "dcredit-pam", Params: P{"key": "dcredit", "expect": "<=-1", "plant": "0"},
				Fix: func(h host.Host) error {
					return writeKeep(h, pamPassword, pamSetOpt(host.ReadString(h, pamPassword), "pam_pwquality.so", "dcredit", "-1"), 0o644)
				}}},
	})
	check.Register(&check.Type{
		Name: "policy.pam_remember", Category: "Password policy", OS: linux,
		Summary: "Password history is not enforced; scored when pam_unix or pam_pwhistory remembers enough old passwords.",
		Params:  []check.Param{{Name: "expect", Kind: "string", Default: ">=5", Help: "Expected `remember=` value."}},
		New:     func(p P, f *Facts) check.Module { return &pamRemember{p.Str("expect")} },
		Fixtures: []check.Fixture{{Name: "remember", Fix: func(h host.Host) error {
			return writeKeep(h, pamPassword, pamSetOpt(host.ReadString(h, pamPassword), "pam_unix.so", "remember", "5"), 0o644)
		}}},
	})
	check.Register(&check.Type{
		Name: "policy.pam_nullok", Category: "Password policy", OS: linux,
		Summary: "PAM accepts empty passwords (`nullok`); scored when the option is removed from common-auth.",
		New:     func(p P, f *Facts) check.Module { return &pamNullok{} },
		Fixtures: []check.Fixture{{Name: "nullok", Fix: func(h host.Host) error {
			return writeKeep(h, pamAuth, strings.ReplaceAll(host.ReadString(h, pamAuth), " nullok", ""), 0o644)
		}}},
	})
	check.Register(&check.Type{
		Name: "policy.pam_faillock", Category: "Password policy", OS: linux,
		Summary: "No account lockout: scored when pam_faillock is active in common-auth and the setting meets the expectation.",
		Params: []check.Param{
			{Name: "key", Kind: "enum", Enum: []string{"deny", "unlock_time", "fail_interval"}, Default: "deny", Help: "faillock option."},
			{Name: "expect", Kind: "string", Default: "<=5", Help: "Expected value (deny: `<=5`; unlock_time: `>=600`)."},
		},
		New: func(p P, f *Facts) check.Module { return &faillock{p.Str("key"), p.Str("expect")} },
		Fixtures: []check.Fixture{{Name: "deny", Fix: func(h host.Host) error {
			auth := "auth\trequired\t\t\tpam_faillock.so preauth\n" + host.ReadString(h, pamAuth) + "auth\t[default=die]\t\t\tpam_faillock.so authfail\n"
			if err := writeKeep(h, pamAuth, auth, 0o644); err != nil {
				return err
			}
			return setFile(h, styleSysctl, faillockCnf, "deny", "4")
		}}},
	})
}

type pwquality struct{ key, expect, plant string }

func (m *pwquality) Describe() Desc {
	return Desc{Title: ev("Password quality: %s is %s", m.key, expectText(m.expect)),
		Fix:     ev("Set `%s = <value>` (%s) in %s, or as an option on the pam_pwquality.so line in %s. libpam-pwquality must be installed.", m.key, expectText(m.expect), pwqualityCnf, pamPassword),
		Changes: []string{ev("set %s = %s in %s and remove the option from the PAM line", m.key, m.plant, pwqualityCnf)}, Dedupe: "pwquality:" + m.key}
}

func (m *pwquality) Inject(c *Ctx) error {
	if matches(m.expect, m.plant) {
		return ev2("planted value %q already satisfies the expectation", m.plant)
	}
	saveFile(c, "pam", pamPassword)
	saveFile(c, "conf", pwqualityCnf)
	pam := host.ReadString(c.Host, pamPassword)
	if _, ok := pamLine(pam, "pam_pwquality.so"); ok {
		if err := writeKeep(c.Host, pamPassword, pamSetOpt(pam, "pam_pwquality.so", m.key, absent), 0o644); err != nil {
			return err
		}
	}
	return setFile(c.Host, styleSysctl, pwqualityCnf, m.key, m.plant)
}

func (m *pwquality) Check(c *Ctx) (check.State, string) {
	line, ok := pamLine(host.ReadString(c.Host, pamPassword), "pam_pwquality.so")
	if !ok {
		return check.Fail, "pam_pwquality.so is not enabled in " + pamPassword
	}
	v, src := "", ""
	if o, ok := pamOpt(line, m.key); ok {
		v, src = o, pamPassword
	} else if o, ok := styleSysctl.get(host.ReadString(c.Host, pwqualityCnf), m.key); ok {
		v, src = o, pwqualityCnf
	} else {
		return check.Fail, ev("%s is not set (the default applies)", m.key)
	}
	if matches(m.expect, v) {
		return check.Pass, ev("%s = %s (from %s)", m.key, v, src)
	}
	return check.Fail, ev("%s = %s (from %s), expected %s", m.key, v, src, expectText(m.expect))
}

func (m *pwquality) Revert(c *Ctx) error {
	if err := restoreFile(c, "pam", pamPassword); err != nil {
		return err
	}
	return restoreFile(c, "conf", pwqualityCnf)
}

type pamRemember struct{ expect string }

func (m *pamRemember) Describe() Desc {
	return Desc{Title: "Password history enforced (remember " + expectText(m.expect) + ")",
		Fix:     "Add `remember=5` to the pam_unix.so line in " + pamPassword + " (or use pam_pwhistory.so with remember=5).",
		Changes: []string{"remove any remember= option from " + pamPassword}, Dedupe: "pam:remember"}
}
func (m *pamRemember) Inject(c *Ctx) error {
	saveFile(c, "pam", pamPassword)
	cur := host.ReadString(c.Host, pamPassword)
	for _, mod := range []string{"pam_unix.so", "pam_pwhistory.so"} {
		cur = pamSetOpt(cur, mod, "remember", absent)
	}
	return writeKeep(c.Host, pamPassword, cur, 0o644)
}
func (m *pamRemember) Check(c *Ctx) (check.State, string) {
	cur := host.ReadString(c.Host, pamPassword)
	for _, mod := range []string{"pam_pwhistory.so", "pam_unix.so"} {
		if l, ok := pamLine(cur, mod); ok {
			if v, ok := pamOpt(l, "remember"); ok {
				if matches(m.expect, v) {
					return check.Pass, ev("%s has remember=%s", mod, v)
				}
				return check.Fail, ev("%s has remember=%s, expected %s", mod, v, expectText(m.expect))
			}
		}
	}
	return check.Fail, "no remember= option in " + pamPassword
}
func (m *pamRemember) Revert(c *Ctx) error { return restoreFile(c, "pam", pamPassword) }

type pamNullok struct{}

var nullokRe = regexp.MustCompile(`\bnullok(_secure)?\b`)

func (m *pamNullok) Describe() Desc {
	return Desc{Title: "Empty passwords are no longer accepted by PAM (nullok removed)",
		Fix:     "Delete the `nullok` option from the pam_unix.so line in " + pamAuth + ".",
		Changes: []string{"add nullok to the pam_unix.so line in " + pamAuth}, Dedupe: "pam:nullok"}
}
func (m *pamNullok) Inject(c *Ctx) error {
	saveFile(c, "pam", pamAuth)
	cur := host.ReadString(c.Host, pamAuth)
	if _, ok := pamLine(cur, "pam_unix.so"); !ok {
		return ev2("%s has no pam_unix.so line", pamAuth)
	}
	return writeKeep(c.Host, pamAuth, pamSetOpt(cur, "pam_unix.so", "nullok", ""), 0o644)
}
func (m *pamNullok) Check(c *Ctx) (check.State, string) {
	for _, l := range strings.Split(host.ReadString(c.Host, pamAuth), "\n") {
		if t := strings.TrimSpace(l); t != "" && t[0] != '#' && nullokRe.MatchString(t) {
			return check.Fail, "nullok is present in " + pamAuth
		}
	}
	return check.Pass, "no nullok option in " + pamAuth
}
func (m *pamNullok) Revert(c *Ctx) error { return restoreFile(c, "pam", pamAuth) }

type faillock struct{ key, expect string }

func (m *faillock) Describe() Desc {
	return Desc{Title: ev("Account lockout configured (%s %s)", m.key, expectText(m.expect)),
		Fix:     ev("Enable pam_faillock in %s (preauth and authfail lines around pam_unix.so) and set `%s = <value>` (%s) in %s.", pamAuth, m.key, expectText(m.expect), faillockCnf),
		Changes: []string{"remove pam_faillock from " + pamAuth, "comment out " + m.key + " in " + faillockCnf}, Dedupe: "faillock:" + m.key}
}
func (m *faillock) Inject(c *Ctx) error {
	saveFile(c, "pam", pamAuth)
	saveFile(c, "conf", faillockCnf)
	var keep []string
	for _, l := range strings.Split(host.ReadString(c.Host, pamAuth), "\n") {
		if t := strings.TrimSpace(l); t != "" && t[0] != '#' && strings.Contains(t, "pam_faillock.so") {
			continue
		}
		keep = append(keep, l)
	}
	if err := writeKeep(c.Host, pamAuth, strings.Join(keep, "\n"), 0o644); err != nil {
		return err
	}
	if host.Exists(c.Host, faillockCnf) {
		return writeKeep(c.Host, faillockCnf, styleSysctl.unset(host.ReadString(c.Host, faillockCnf), m.key), 0o644)
	}
	return nil
}
func (m *faillock) Check(c *Ctx) (check.State, string) {
	line, ok := pamLine(host.ReadString(c.Host, pamAuth), "pam_faillock.so")
	if !ok {
		return check.Fail, "pam_faillock.so is not enabled in " + pamAuth
	}
	v, found := pamOpt(line, m.key)
	if !found {
		v, found = styleSysctl.get(host.ReadString(c.Host, faillockCnf), m.key)
	}
	if !found {
		// pam_faillock's built-in defaults apply
		v = map[string]string{"deny": "3", "unlock_time": "600", "fail_interval": "900"}[m.key]
	}
	if matches(m.expect, v) {
		return check.Pass, ev("pam_faillock enabled with %s = %s", m.key, v)
	}
	return check.Fail, ev("%s = %s, expected %s", m.key, v, expectText(m.expect))
}
func (m *faillock) Revert(c *Ctx) error {
	if err := restoreFile(c, "pam", pamAuth); err != nil {
		return err
	}
	return restoreFile(c, "conf", faillockCnf)
}
