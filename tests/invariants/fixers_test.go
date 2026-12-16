package invariants

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"bluefire/internal/check"
	"bluefire/internal/host"
	"bluefire/internal/scenario"
)

// A fixer does what a competitor would do for one check, using only host
// primitives (set a password, write a config line, set a registry value). It
// is written from the CIS/OS documentation of each setting, not from the
// check's own code. It returns false when the test has no independent fixer
// for that check type; the oracle then falls back to Revert and says so.
type fixer func(b *built, c scenario.CheckDef) (done bool, err error)

// satisfy returns values that meet an expectation written in the scenario DSL
// (exact, a|b, <=N, >=N, <N, >N, !=x). The boundary value comes first: the
// value a benchmark names is usually the boundary itself (CIS: "14 or more").
func satisfy(expect string) []string {
	e := strings.TrimSpace(expect)
	num := func(s string) (int, bool) { n, err := strconv.Atoi(strings.TrimSpace(s)); return n, err == nil }
	switch {
	case strings.HasPrefix(e, "<="):
		if n, ok := num(e[2:]); ok {
			return []string{fmt.Sprint(n), fmt.Sprint(n - 1)}
		}
	case strings.HasPrefix(e, ">="):
		if n, ok := num(e[2:]); ok {
			return []string{fmt.Sprint(n), fmt.Sprint(n + 1)}
		}
	case strings.HasPrefix(e, "<"):
		if n, ok := num(e[1:]); ok {
			return []string{fmt.Sprint(n - 1)}
		}
	case strings.HasPrefix(e, ">"):
		if n, ok := num(e[1:]); ok {
			return []string{fmt.Sprint(n + 1)}
		}
	case strings.HasPrefix(e, "~"):
		re, err := regexp.Compile(strings.TrimSpace(e[1:]))
		if err != nil {
			return nil
		}
		// candidates: small integers, and the regex's own literal words
		var pool []string
		for i := 0; i <= 100; i++ {
			pool = append(pool, strconv.Itoa(i))
		}
		for _, w := range regexp.MustCompile(`[A-Za-z0-9\-]+`).FindAllString(strings.NewReplacer(`\`, " ", "^", " ", "$", " ", "(", " ", ")", " ", "|", " ", "[23]", "3").Replace(e[1:]), -1) {
			pool = append(pool, w)
		}
		for _, v := range pool {
			if re.MatchString(v) {
				return []string{v}
			}
		}
		return nil
	case strings.HasPrefix(e, "!="):
		return nil
	}
	var out []string
	for _, a := range strings.Split(e, "|") {
		out = append(out, strings.TrimSpace(a))
	}
	return out
}

// setDirective replaces every active "key ..." line of a config file (or
// appends one), the way an administrator edits sshd_config, login.defs or sysctl.conf.
func setDirective(h host.Host, path, key, value, sep string) error {
	body := host.ReadString(h, path)
	re := regexp.MustCompile(`(?im)^\s*` + regexp.QuoteMeta(key) + `\s*[= ].*$`)
	line := key + sep + value
	if re.MatchString(body) {
		body = re.ReplaceAllString(body, line)
	} else {
		if body != "" && !strings.HasSuffix(body, "\n") {
			body += "\n"
		}
		body += line + "\n"
	}
	mode := uint32(0o644)
	if fi, err := h.Stat(path); err == nil {
		mode = fi.Mode
	}
	return h.WriteFile(path, []byte(body), mode)
}

func answerFor(b *built, c scenario.CheckDef) string {
	m, _ := scenario.Module(&c, &b.Res.Facts)
	d := m.Describe()
	if len(d.Answers) == 0 {
		return ""
	}
	return d.Answers[0]
}

var strong = "Vq7!marble-Orbit-81"

var fixers = map[string]fixer{
	"forensics.question": forensicsFix, "forensics.base64": forensicsFix, "forensics.sha256": forensicsFix,
	"forensics.ads": forensicsFix, "forensics.eventlog": forensicsFix,
	"user.empty_password": passwordFix, "user.weak_password": passwordFix,
	"task.user_create": func(b *built, c scenario.CheckDef) (bool, error) {
		u := fmt.Sprint(c.Params["user"])
		if err := b.H.UserAdd(host.UserSpec{Name: u, UID: -1}); err != nil {
			return true, err
		}
		if err := b.H.SetPassword(u, strong, saltFor(b)); err != nil {
			return true, err
		}
		if a, _ := c.Params["admin"].(bool); a {
			return true, b.H.GroupAddMember(host.AdminGroup(b.H), u)
		}
		return true, nil
	},
	"task.group": func(b *built, c scenario.CheckDef) (bool, error) {
		g := fmt.Sprint(c.Params["group"])
		if _, ok := host.FindGroup(b.H, g); !ok {
			if err := b.H.GroupAdd(g); err != nil {
				return true, err
			}
		}
		for _, m := range check.Params(c.Params).List("members") {
			if err := b.H.GroupAddMember(g, m); err != nil {
				return true, err
			}
		}
		return true, nil
	},
	"task.password_expire": func(b *built, c scenario.CheckDef) (bool, error) {
		return true, b.H.UserMod(fmt.Sprint(c.Params["user"]), host.UserChange{MustChange: host.Bool(true)})
	},
	"user.unauthorized": func(b *built, c scenario.CheckDef) (bool, error) {
		return true, b.H.UserDel(fmt.Sprint(c.Params["user"]))
	},
	"package.prohibited": func(b *built, c scenario.CheckDef) (bool, error) {
		return true, b.H.PkgRemove(fmt.Sprint(c.Params["package"]))
	},
	"service.prohibited": func(b *built, c scenario.CheckDef) (bool, error) {
		// stop and disable: what every guide says (CIS 2.x: "ensure X is not in use")
		svc := fmt.Sprint(c.Params["service"])
		if u, ok := unitAlias[strings.ToLower(svc)]; ok {
			svc = u
		}
		if sv, _ := b.H.Service(svc); !sv.Exists {
			return false, nil // package-only service: no independent fixer
		}
		return true, b.H.ServiceSet(svc, host.Disabled, host.Bool(false))
	},
	"win.smartscreen": func(b *built, c scenario.CheckDef) (bool, error) {
		// Microsoft: "Configure Windows Defender SmartScreen" policy = Enabled
		return true, b.H.RegSet(`HKLM\SOFTWARE\Policies\Microsoft\Windows\System`, "EnableSmartScreen", "REG_DWORD", "1")
	},
	"win.remote_assistance": func(b *built, c scenario.CheckDef) (bool, error) {
		// Microsoft: "Configure Offer Remote Assistance / Solicited Remote Assistance" disabled
		return true, b.H.RegSet(`HKLM\SYSTEM\CurrentControlSet\Control\Remote Assistance`, "fAllowToGetHelp", "REG_DWORD", "0")
	},
	"win.audit": func(b *built, c scenario.CheckDef) (bool, error) {
		return true, b.H.PolicySet("auditpol", fmt.Sprint(c.Params["subcategory"]), "Success and Failure")
	},
	"win.secpol": func(b *built, c scenario.CheckDef) (bool, error) {
		v := satisfy(fmt.Sprint(c.Params["expect"]))
		if len(v) == 0 {
			return false, nil
		}
		return true, b.H.PolicySet("secpol", fmt.Sprint(c.Params["key"]), v[0])
	},
	"win.registry": func(b *built, c scenario.CheckDef) (bool, error) {
		v := satisfy(fmt.Sprint(c.Params["expect"]))
		if len(v) == 0 {
			return false, nil
		}
		typ := "REG_SZ"
		if _, err := strconv.Atoi(v[0]); err == nil {
			typ = "REG_DWORD"
		}
		return true, b.H.RegSet(fmt.Sprint(c.Params["key"]), fmt.Sprint(c.Params["value"]), typ, v[0])
	},
	"ssh.setting": func(b *built, c scenario.CheckDef) (bool, error) {
		v := satisfy(fmt.Sprint(c.Params["expect"]))
		if len(v) == 0 {
			return false, nil
		}
		return true, setDirective(b.H, "/etc/ssh/sshd_config", fmt.Sprint(c.Params["key"]), v[0], " ")
	},
	"policy.login_defs": func(b *built, c scenario.CheckDef) (bool, error) {
		v := satisfy(fmt.Sprint(c.Params["expect"]))
		if len(v) == 0 {
			return false, nil
		}
		return true, setDirective(b.H, "/etc/login.defs", fmt.Sprint(c.Params["key"]), v[0], "\t")
	},
	"sysctl.setting": func(b *built, c scenario.CheckDef) (bool, error) {
		v := satisfy(fmt.Sprint(c.Params["expect"]))
		if len(v) == 0 {
			return false, nil
		}
		k := fmt.Sprint(c.Params["key"])
		if err := setDirective(b.H, "/etc/sysctl.conf", k, v[0], " = "); err != nil {
			return true, err
		}
		return true, b.H.PolicySet("sysctl", k, v[0])
	},
}

// unitAlias: the service names used in scenarios -> the unit or service name an administrator types.
var unitAlias = map[string]string{
	"smb": "LanmanServer", "rdp": "TermService", "upnp": "upnphost", "remote-registry": "RemoteRegistry",
	"avahi": "avahi-daemon", "snmp": "snmpd", "ftp": "vsftpd",
}

func saltFor(b *built) string {
	if b.H.OS() == "windows" {
		return ""
	}
	return "fixsalt"
}

func passwordFix(b *built, c scenario.CheckDef) (bool, error) {
	return true, b.H.SetPassword(fmt.Sprint(c.Params["user"]), strong, saltFor(b))
}

// forensicsFix types the answer after the last ANSWER: line, the way a
// competitor edits the question file in a text editor.
func forensicsFix(b *built, c scenario.CheckDef) (bool, error) {
	ans := answerFor(b, c)
	if ans == "" {
		return false, nil
	}
	n := 1
	if v, ok := c.Params["number"]; ok {
		n, _ = strconv.Atoi(fmt.Sprint(v))
	}
	p := host.Join(b.H, host.DesktopOf(b.H, b.Res.Facts.You), "Forensics Question "+strconv.Itoa(n)+".txt")
	body := host.ReadString(b.H, p)
	i := strings.LastIndex(body, "<Type Answer Here>")
	if i < 0 {
		return true, fmt.Errorf("no answer placeholder in %s", p)
	}
	body = body[:i] + ans + body[i+len("<Type Answer Here>"):]
	return true, b.H.WriteFile(p, []byte(body), 0o644)
}
