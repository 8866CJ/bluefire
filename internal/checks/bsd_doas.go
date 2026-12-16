package checks

import (
	"strings"

	"bluefire/internal/check"
	"bluefire/internal/host"
)

const doasConf = "/usr/local/etc/doas.conf"

// doasOptions are the doas.conf(5) words that may come between permit and the identity.
var doasOptions = map[string]bool{"nopass": true, "nolog": true, "persist": true, "keepenv": true}

// doasBad returns the first active `permit` rule in content that has option
// for identity who, or "".
func doasBad(content, option, who string) string {
	for _, l := range strings.Split(content, "\n") {
		if i := strings.Index(l, "#"); i >= 0 {
			l = l[:i]
		}
		t := strings.Fields(strings.NewReplacer("{", " { ", "}", " } ").Replace(l))
		if len(t) < 2 || t[0] != "permit" {
			continue
		}
		var opts []string
		i := 1
		for i < len(t) {
			if t[i] == "setenv" { // setenv { VAR … }
				for i < len(t) && t[i] != "}" {
					i++
				}
				i++
				continue
			}
			if !doasOptions[t[i]] {
				break
			}
			opts = append(opts, t[i])
			i++
		}
		if i < len(t) && t[i] == who && contains(opts, option) {
			return strings.TrimSpace(l)
		}
	}
	return ""
}

func init() {
	check.Register(&check.Type{
		Name: "bsd.doas_rule", Category: "Files and permissions", OS: freebsd,
		Summary: "doas is misconfigured: a `permit nopass` (no password) or `permit keepenv` rule for a user or group in /usr/local/etc/doas.conf; scored when the rule is removed.",
		Params: []check.Param{{Name: "kind", Kind: "enum", Enum: []string{"nopass", "keepenv"}, Default: "nopass", Help: "Option the planted rule carries."},
			{Name: "who", Kind: "string", Default: ":wheel", Help: "User, or :group, the rule applies to."}},
		New: func(p P, f *Facts) check.Module { return &doasRule{kind: p.Str("kind"), who: p.Str("who")} },
		Fixtures: []check.Fixture{
			{Name: "nopass", Params: P{"who": "mina"}, Fix: func(h host.Host) error {
				return writeKeep(h, doasConf, strings.ReplaceAll(host.ReadString(h, doasConf), "permit nopass mina\n", ""), 0o600)
			}},
			{Name: "keepenv-wheel", Params: P{"kind": "keepenv"}, Fix: func(h host.Host) error {
				return writeKeep(h, doasConf, strings.ReplaceAll(host.ReadString(h, doasConf), "permit keepenv :wheel", "permit :wheel"), 0o600)
			}, KeepsFix: true}},
	})
}

type doasRule struct{ kind, who string }

func (m *doasRule) line() string { return "permit " + m.kind + " " + m.who }
func (m *doasRule) Describe() Desc {
	return Desc{Title: "Removed doas rule `" + m.line() + "`",
		Fix:     "Edit " + doasConf + " (`sudo vi`, then `doas -C " + doasConf + "` checks the syntax) and remove `" + m.kind + "` from the rule for " + m.who + ", or the rule itself.",
		Changes: []string{"append `" + m.line() + "` to " + doasConf}, Dedupe: "doas:" + m.kind + ":" + m.who}
}
func (m *doasRule) Inject(c *Ctx) error {
	if doasBad(host.ReadString(c.Host, doasConf), m.kind, m.who) != "" {
		return ev2("%s already has a %s rule for %s", doasConf, m.kind, m.who)
	}
	return appendLine(c, "f", doasConf, m.line(), "", "", 0o600)
}
func (m *doasRule) Check(c *Ctx) (check.State, string) {
	if l := doasBad(host.ReadString(c.Host, doasConf), m.kind, m.who); l != "" {
		return check.Fail, "active rule in " + doasConf + ": " + l
	}
	return check.Pass, "no " + m.kind + " rule for " + m.who + " in " + doasConf
}
func (m *doasRule) Revert(c *Ctx) error { return removeLine(c, "f", doasConf) }
