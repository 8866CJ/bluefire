package invariants

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"bluefire/internal/check"
	"bluefire/internal/host"
	"bluefire/internal/scenario"
)

// BF-C4. The check must accept every spelling of a fix a real administrator
// would use, not only the one the author coded. The alternates come from the
// OS documentation: sshd_config(5) (keyword case, '=' separator, drop-in
// files), sysctl.conf(5), login.defs(5), CIS benchmark values at their boundary.

type alt struct {
	name  string
	apply func(b *built, c scenario.CheckDef) error
}

func firstOf(b *built, typ string) (scenario.CheckDef, bool) {
	for _, c := range b.Res.Checks {
		if c.Type == typ {
			return c, true
		}
	}
	return scenario.CheckDef{}, false
}

func runAlternates(t *testing.T, scen, typ string, alts []alt, xfail map[string]string) {
	t.Helper()
	file := filepath.Join("..", "..", "scenarios", scen+".yaml")
	for _, a := range alts {
		a := a
		t.Run(typ+"/"+a.name, func(t *testing.T) {
			b := buildImage(t, file, 1)
			c, ok := firstOf(b, typ)
			if !ok {
				t.Skipf("%s has no %s check", scen, typ)
			}
			m, _ := b.module(c)
			if st, _ := m.Check(b.ctx(c.ID)); st != check.Fail {
				t.Fatalf("precondition: want fail after build, got %v", st)
			}
			if err := a.apply(b, c); err != nil {
				t.Fatalf("applying the alternate: %v", err)
			}
			st, ev := m.Check(b.ctx(c.ID))
			if why, bad := xfail[a.name]; bad {
				var problems []string
				if st != check.Pass {
					problems = []string{fmt.Sprintf("%s: %v (%s)", a.name, st, ev)}
				}
				known(t, why[:strings.Index(why, " ")], why, problems)
				return
			}
			if st != check.Pass {
				t.Errorf("a plausible fix is not accepted: %v (%s)\nsshd_config now:\n%s", st, ev, host.ReadString(b.H, "/etc/ssh/sshd_config"))
			}
		})
	}
}

func param(c scenario.CheckDef, k string) string { return fmt.Sprint(c.Params[k]) }

func TestAlternateFixesSSH(t *testing.T) {
	set := func(line string) func(*built, scenario.CheckDef) error {
		return func(b *built, c scenario.CheckDef) error {
			k := param(c, "key")
			body := host.ReadString(b.H, "/etc/ssh/sshd_config")
			var out []string
			for _, l := range strings.Split(body, "\n") {
				f := strings.Fields(l)
				if len(f) > 0 && strings.EqualFold(strings.TrimRight(strings.SplitN(f[0], "=", 2)[0], " "), k) && !strings.HasPrefix(f[0], "#") {
					continue // drop the old active line
				}
				out = append(out, l)
			}
			return b.H.WriteFile("/etc/ssh/sshd_config", []byte(strings.Join(out, "\n")+"\n"+strings.ReplaceAll(line, "KEY", k)+"\n"), 0o644)
		}
	}
	good := satisfyFirst
	runAlternates(t, "ubuntu2204-easy", "ssh.setting", []alt{
		{"canonical", func(b *built, c scenario.CheckDef) error { return set("KEY "+good(c))(b, c) }},
		{"lowercase-keyword", func(b *built, c scenario.CheckDef) error {
			return set(strings.ToLower(param(c, "key"))+" "+good(c))(b, c)
		}},
		{"uppercase-value", func(b *built, c scenario.CheckDef) error { return set("KEY "+strings.ToUpper(good(c)))(b, c) }},
		{"equals-separator", func(b *built, c scenario.CheckDef) error { return set("KEY="+good(c))(b, c) }},
		{"extra-spaces-and-tabs", func(b *built, c scenario.CheckDef) error { return set("KEY \t  "+good(c)+"   ")(b, c) }},
		{"quoted-value", func(b *built, c scenario.CheckDef) error { return set("KEY \""+good(c)+"\"")(b, c) }},
		{"crlf-file", func(b *built, c scenario.CheckDef) error {
			if err := set("KEY "+good(c))(b, c); err != nil {
				return err
			}
			body := host.ReadString(b.H, "/etc/ssh/sshd_config")
			return b.H.WriteFile("/etc/ssh/sshd_config", []byte(strings.ReplaceAll(body, "\n", "\r\n")), 0o644)
		}},
	}, map[string]string{})
}

func satisfyFirst(c scenario.CheckDef) string {
	v := satisfy(param(c, "expect"))
	if len(v) == 0 {
		return "?"
	}
	return v[0]
}

func TestAlternateFixesLoginDefs(t *testing.T) {
	put := func(sep string, off int) func(*built, scenario.CheckDef) error {
		return func(b *built, c scenario.CheckDef) error {
			v := satisfy(param(c, "expect"))
			n := v[0]
			if off != 0 { // a stricter value than the boundary
				if x, err := fmt.Sscanf(v[len(v)-1], "%s", &n); x == 0 || err != nil {
					n = v[0]
				}
				n = v[len(v)-1]
			}
			return setDirective(b.H, "/etc/login.defs", param(c, "key"), n, sep)
		}
	}
	runAlternates(t, "ubuntu2204-easy", "policy.login_defs", []alt{
		{"boundary-value-tab", func(b *built, c scenario.CheckDef) error { return put("\t", 0)(b, c) }},
		{"boundary-value-space", func(b *built, c scenario.CheckDef) error { return put(" ", 0)(b, c) }},
		{"stricter-value", func(b *built, c scenario.CheckDef) error { return put(" ", 1)(b, c) }},
	}, nil)
}

func TestAlternateFixesSysctl(t *testing.T) {
	runAlternates(t, "ubuntu2204-easy", "sysctl.setting", []alt{
		{"file-and-live", func(b *built, c scenario.CheckDef) error {
			v := satisfyFirst(c)
			if err := setDirective(b.H, "/etc/sysctl.conf", param(c, "key"), v, " = "); err != nil {
				return err
			}
			return b.H.PolicySet("sysctl", param(c, "key"), v)
		}},
		{"drop-in-file-and-line-removed-and-live", func(b *built, c scenario.CheckDef) error {
			// sysctl --system reads /etc/sysctl.conf last, so a drop-in only counts once the weak line is gone.
			v := satisfyFirst(c)
			body := host.ReadString(b.H, "/etc/sysctl.conf")
			var keep []string
			for _, l := range strings.Split(body, "\n") {
				if !strings.Contains(l, param(c, "key")) {
					keep = append(keep, l)
				}
			}
			b.H.WriteFile("/etc/sysctl.conf", []byte(strings.Join(keep, "\n")), 0o644)
			if err := b.H.WriteFile("/etc/sysctl.d/99-hardening.conf", []byte(param(c, "key")+" = "+v+"\n"), 0o644); err != nil {
				return err
			}
			return b.H.PolicySet("sysctl", param(c, "key"), v)
		}},
	}, map[string]string{})
}

func TestAlternateFixesWindowsPolicyBoundaries(t *testing.T) {
	// CIS gives boundary values ("14 or more"): the boundary itself must count.
	runAlternates(t, "windows11-easy", "win.secpol", []alt{
		{"cis-boundary", func(b *built, c scenario.CheckDef) error {
			return b.H.PolicySet("secpol", param(c, "key"), satisfyFirst(c))
		}},
		{"stricter", func(b *built, c scenario.CheckDef) error {
			v := satisfy(param(c, "expect"))
			return b.H.PolicySet("secpol", param(c, "key"), v[len(v)-1])
		}},
	}, nil)
	runAlternates(t, "windows11-easy", "win.audit", []alt{
		{"success-and-failure", func(b *built, c scenario.CheckDef) error {
			return b.H.PolicySet("auditpol", param(c, "subcategory"), "Success and Failure")
		}},
	}, nil)
}

func TestAlternateFixesAccounts(t *testing.T) {
	runAlternates(t, "ubuntu2204-easy", "user.unauthorized", []alt{
		{"userdel", func(b *built, c scenario.CheckDef) error { return b.H.UserDel(param(c, "user")) }},
	}, nil)
	runAlternates(t, "ubuntu2204-easy", "user.empty_password", []alt{
		{"long-passphrase", func(b *built, c scenario.CheckDef) error {
			return b.H.SetPassword(param(c, "user"), "correct horse battery staple 7", "s")
		}},
		{"short-but-nonempty", func(b *built, c scenario.CheckDef) error { return b.H.SetPassword(param(c, "user"), "x7!Qz", "s") }},
	}, nil)
	runAlternates(t, "ubuntu2204-easy", "admin.unauthorized", []alt{
		{"gpasswd-d-sudo", func(b *built, c scenario.CheckDef) error {
			return b.H.GroupDelMember(host.AdminGroup(b.H), param(c, "user"))
		}},
		{"deluser-from-every-admin-group", func(b *built, c scenario.CheckDef) error {
			for _, g := range host.AdminGroups(b.H) {
				b.H.GroupDelMember(g, param(c, "user"))
			}
			return nil
		}},
	}, nil)
}

var _ = check.Pass
