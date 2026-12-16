package checks

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"bluefire/internal/check"
	"bluefire/internal/host"
)

// ---- APT::Periodic settings ----

type aptStyle struct{}

func (aptStyle) sepText() string { return " " }
func aptRe(key string) *regexp.Regexp {
	return regexp.MustCompile(`(?m)^[ \t]*APT::Periodic::` + regexp.QuoteMeta(key) + `[ \t]+"([^"]*)"[ \t]*;.*$`)
}
func (aptStyle) get(content, key string) (string, bool) {
	m := aptRe(key).FindAllStringSubmatch(content, -1)
	if len(m) == 0 {
		return "", false
	}
	return m[len(m)-1][1], true
}
func (aptStyle) set(content, key, value string) string {
	line := `APT::Periodic::` + key + ` "` + value + `";`
	if aptRe(key).MatchString(content) {
		return aptRe(key).ReplaceAllLiteralString(content, line)
	}
	if content != "" && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	return content + line + "\n"
}
func (aptStyle) unset(content, key string) string {
	return regexp.MustCompile(`(?m)^[ \t]*APT::Periodic::`+regexp.QuoteMeta(key)+`[ \t]+"[^"]*"[ \t]*;.*\n?`).ReplaceAllString(content, "")
}

const aptAuto = "/etc/apt/apt.conf.d/20auto-upgrades"

func aptPeriodic(h host.Host, key string) (string, bool) {
	names, _ := h.List("/etc/apt/apt.conf.d")
	val, found := "", false
	for _, n := range names {
		if v, ok := (aptStyle{}).get(host.ReadString(h, "/etc/apt/apt.conf.d/"+n), key); ok {
			val, found = v, true
		}
	}
	return val, found
}

func sourceFiles(h host.Host) (lists, deb822 []string) {
	lists = []string{"/etc/apt/sources.list"}
	names, _ := h.List("/etc/apt/sources.list.d")
	for _, n := range names {
		switch {
		case strings.HasSuffix(n, ".list"):
			lists = append(lists, "/etc/apt/sources.list.d/"+n)
		case strings.HasSuffix(n, ".sources"):
			deb822 = append(deb822, "/etc/apt/sources.list.d/"+n)
		}
	}
	return
}

func stanzaIsSecurity(st string) (security, enabled bool) {
	enabled = true
	for _, l := range strings.Split(st, "\n") {
		k, v, _ := strings.Cut(l, ":")
		switch strings.ToLower(strings.TrimSpace(k)) {
		case "suites", "uris":
			security = security || strings.Contains(v, "security")
		case "enabled":
			enabled = !strings.EqualFold(strings.TrimSpace(v), "no")
		}
	}
	return
}

func hasSecurityRepo(h host.Host) bool {
	lists, deb822 := sourceFiles(h)
	for _, f := range lists {
		for _, l := range strings.Split(host.ReadString(h, f), "\n") {
			if t := strings.TrimSpace(l); strings.HasPrefix(t, "deb ") && strings.Contains(t, "security") {
				return true
			}
		}
	}
	for _, f := range deb822 {
		for _, st := range strings.Split(host.ReadString(h, f), "\n\n") {
			if sec, en := stanzaIsSecurity(st); sec && en {
				return true
			}
		}
	}
	return false
}

func init() {
	check.Register(&check.Type{
		Name: "apt.periodic", Category: "Packages and malware", OS: linux,
		Summary: "Automatic update checks are switched off; scored when the APT::Periodic setting is turned back on.",
		Params: []check.Param{{Name: "key", Kind: "enum", Enum: []string{"Update-Package-Lists", "Unattended-Upgrade", "Download-Upgradeable-Packages", "AutocleanInterval"}, Default: "Update-Package-Lists", Help: "APT::Periodic setting."},
			{Name: "expect", Kind: "string", Default: ">=1", Help: "Expected value (1 = daily)."}, {Name: "plant", Kind: "string", Default: "0", Help: "Value to plant."}},
		New: func(p P, f *Facts) check.Module {
			k := p.Str("key")
			return &confModule{what: "Automatic updates", path: aptAuto, style: aptStyle{}, key: k, expect: p.Str("expect"), plant: p.Str("plant"),
				read: func(h host.Host) (string, bool) { return aptPeriodic(h, k) }, def: "0", dedupe: "apt:periodic:" + k,
				fixHint: " The full line is `APT::Periodic::" + k + " \"1\";`. In the desktop this is Software & Updates → Updates → check daily."}
		},
		Fixtures: []check.Fixture{{Name: "lists", Fix: func(h host.Host) error { return setFile(h, aptStyle{}, aptAuto, "Update-Package-Lists", "1") }}},
	})
	check.Register(&check.Type{
		Name: "apt.rogue_source", Category: "Packages and malware", OS: linux,
		Summary: "An untrusted third-party repository was added to APT (with signature checking off); scored when it is removed.",
		Params: []check.Param{{Name: "name", Kind: "string", Default: "partner-updates", Help: "File name in /etc/apt/sources.list.d (without .list)."},
			{Name: "url", Kind: "string", Default: "http://mirror.example.invalid/pkgs", Help: "Repository URL. Keep the .invalid domain so it can never resolve."}},
		New: func(p P, f *Facts) check.Module {
			url, file := p.Str("url"), "/etc/apt/sources.list.d/"+p.Str("name")+".list"
			return &lineDoor{path: func(host.Host) string { return file },
				scan: func(h host.Host) []string { l, _ := sourceFiles(h); return l }, line: "deb [trusted=yes] " + url + " stable main", needle: url,
				desc: Desc{Title: "Removed untrusted APT repository " + url,
					Fix:     "Delete " + file + " (or the line). Packages should only come from the distribution's own repositories unless the README says otherwise.",
					Changes: []string{"create " + file}, Dedupe: "apt:source:" + url,
					Inert: "The repository URL uses the reserved .invalid domain, which never resolves, so nothing can be downloaded from it."}}
		},
		Fixtures: []check.Fixture{{Name: "rogue", Fix: func(h host.Host) error { return h.Remove("/etc/apt/sources.list.d/partner-updates.list") }}},
	})
	check.Register(&check.Type{
		Name: "apt.security_repo", Category: "Packages and malware", OS: linux,
		Summary: "The distribution's security repository was disabled, so security updates never arrive; scored when it is enabled again.",
		New:     func(p P, f *Facts) check.Module { return &secRepo{} },
		Fixtures: []check.Fixture{{Name: "reenable", Fix: func(h host.Host) error {
			lists, deb822 := sourceFiles(h)
			for _, f := range lists {
				if cur := host.ReadString(h, f); strings.Contains(cur, "# deb") {
					var out []string
					for _, l := range strings.Split(cur, "\n") {
						if strings.HasPrefix(l, "# deb") && strings.Contains(l, "security") {
							l = l[2:]
						}
						out = append(out, l)
					}
					if err := writeKeep(h, f, strings.Join(out, "\n"), 0o644); err != nil {
						return err
					}
				}
			}
			for _, f := range deb822 {
				if cur := host.ReadString(h, f); strings.Contains(cur, "Enabled: no\n") {
					if err := writeKeep(h, f, strings.ReplaceAll(cur, "Enabled: no\n", ""), 0o644); err != nil {
						return err
					}
				}
			}
			return nil
		}}},
	})
	check.Register(&check.Type{
		Name: "package.must_install", Category: "Packages and malware", OS: unix,
		Summary: "README task: a package the company needs is missing; scored when it is installed.",
		Params: []check.Param{str("package", "Package to be installed by the competitor (`firefox` means firefox-esr on Debian).", true),
			str("why", "Reason given in the README (optional).", false)},
		New: func(p P, f *Facts) check.Module {
			return &mustInstall{pkgName(f.Distro, p.Str("package")), p.Str("why")}
		},
		Fixtures: []check.Fixture{{Name: "install", Params: P{"package": "tree"}, Fix: func(h host.Host) error { return h.PkgInstall("tree") }}},
	})
	check.Register(&check.Type{
		Name: "package.outdated", Category: "Packages and malware", OS: linux,
		Summary: "A package is held at an old version with known problems; scored when it is upgraded. Needs the old version in the deb cache or a reachable repository.",
		Params:  []check.Param{str("package", "Package name.", true), str("old_version", "Exact old version to install, as apt names it.", true)},
		New: func(p P, f *Facts) check.Module {
			return &outdated{pkgName(f.Distro, p.Str("package")), p.Str("old_version")}
		},
		Fixtures: []check.Fixture{{Name: "upgrade", FakeOnly: true, Params: P{"package": "openssl", "old_version": "3.0.2-0ubuntu1"},
			Setup: func(h host.Host) error { return h.PkgInstall("openssl") },
			Fix:   func(h host.Host) error { _, _, err := h.Run("apt-get", "install", "-y", "openssl=1.0"); return err }}},
	})
	check.Register(&check.Type{
		Name: "browser.policy", Category: "Desktop and system settings", OS: linux,
		Summary: "A browser security setting is off (pop-up blocking, Safe Browsing, password saving…) in the managed policy; scored when the policy has the expected value.",
		Params: []check.Param{{Name: "browser", Kind: "enum", Enum: []string{"firefox", "chromium"}, Required: true, Help: "Which browser's policy file."},
			str("key", "Policy name; dots address nested Firefox policies (`PopupBlocking.Default`).", true),
			str("expect", "Expected value (`true`, `false`, a number or text).", true), str("plant", "Value to plant.", true)},
		New: func(p P, f *Facts) check.Module {
			return &browserPolicy{p.Str("browser"), p.Str("key"), p.Str("expect"), p.Str("plant")}
		},
		Fixtures: []check.Fixture{
			{Name: "firefox-popups", Params: P{"browser": "firefox", "key": "PopupBlocking.Default", "expect": "true", "plant": "false"},
				Fix: func(h host.Host) error {
					return h.WriteFile(firefoxPolicies[0], []byte(`{"policies":{"PopupBlocking":{"Default":true}}}`), 0o644)
				}},
			{Name: "chromium-safebrowsing", Params: P{"browser": "chromium", "key": "SafeBrowsingProtectionLevel", "expect": ">=1", "plant": "0"},
				Fix: func(h host.Host) error {
					return h.WriteFile(chromiumPolicyDirs[0]+"/policies.json", []byte(`{"SafeBrowsingProtectionLevel": 1}`), 0o644)
				}}},
	})
	check.Register(&check.Type{
		Name: "browser.default", Category: "Desktop and system settings", OS: linux,
		Summary: "README task: a specific browser must be the default for the (you) user; scored when it is.",
		Params:  []check.Param{{Name: "browser", Kind: "enum", Enum: []string{"chromium", "firefox"}, Required: true, Help: "Browser that must be the default."}},
		New:     func(p P, f *Facts) check.Module { return &browserDefault{p.Str("browser"), f} },
		Fixtures: []check.Fixture{{Name: "chromium", Params: P{"browser": "chromium"}, Fix: func(h host.Host) error {
			return h.WriteFile("/home/kestrel/.config/mimeapps.list", []byte("[Default Applications]\nx-scheme-handler/http=chromium.desktop\nx-scheme-handler/https=chromium.desktop\n"), 0o644)
		}}},
	})
	check.Register(&check.Type{
		Name: "browser.not_snap", Category: "Desktop and system settings", OS: linux,
		Summary: "The README requires the browser to be a real .deb (for example from a PPA) instead of the snap; scored when the snap is gone and a non-snap package is installed. The base image must ship the snap.",
		Params:  []check.Param{{Name: "package", Kind: "string", Default: "firefox", Help: "Browser package."}},
		New:     func(p P, f *Facts) check.Module { return &notSnap{p.Str("package")} },
		Fixtures: []check.Fixture{{Name: "firefox", FakeOnly: true, KeepsFix: true,
			Setup: func(h host.Host) error { return h.WriteFile("/snap/bin/firefox", []byte("snap"), 0o755) },
			Fix: func(h host.Host) error {
				h.Remove("/snap/bin/firefox")
				h.Remove("/snap/bin")
				h.Remove("/snap")
				return h.PkgInstall("firefox")
			}}},
	})
}

type secRepo struct{}

func (m *secRepo) Describe() Desc {
	return Desc{Title: "Security updates repository enabled",
		Fix:     "Re-enable the `-security` entries in /etc/apt/sources.list (remove the `#`) or set `Enabled: yes` on the security stanza in /etc/apt/sources.list.d/*.sources, then `sudo apt update`.",
		Changes: []string{"comment out / disable every APT source that provides security updates"}, Dedupe: "apt:security"}
}
func (m *secRepo) Inject(c *Ctx) error {
	if !hasSecurityRepo(c.Host) {
		return ev2("no enabled security repository was found on this machine, so there is nothing to disable")
	}
	lists, deb822 := sourceFiles(c.Host)
	n := 0
	touch := func(f, next string) error {
		tag := "f" + strconv.Itoa(n)
		n++
		saveFile(c, tag, f)
		c.Stash[tag+".path"] = f
		return writeKeep(c.Host, f, next, 0o644)
	}
	for _, f := range lists {
		cur := host.ReadString(c.Host, f)
		lines := strings.Split(cur, "\n")
		for i, l := range lines {
			if t := strings.TrimSpace(l); strings.HasPrefix(t, "deb") && strings.Contains(t, "security") {
				lines[i] = "# " + l
			}
		}
		if next := strings.Join(lines, "\n"); next != cur {
			if err := touch(f, next); err != nil {
				return err
			}
		}
	}
	for _, f := range deb822 {
		cur := host.ReadString(c.Host, f)
		sts := strings.Split(cur, "\n\n")
		for i, st := range sts {
			if sec, en := stanzaIsSecurity(st); sec && en {
				sts[i] = "Enabled: no\n" + st
			}
		}
		if next := strings.Join(sts, "\n\n"); next != cur {
			if err := touch(f, next); err != nil {
				return err
			}
		}
	}
	c.Stash["n"] = strconv.Itoa(n)
	return nil
}
func (m *secRepo) Check(c *Ctx) (check.State, string) {
	if hasSecurityRepo(c.Host) {
		return check.Pass, "an enabled APT source provides security updates"
	}
	return check.Fail, "no enabled APT source provides security updates"
}
func (m *secRepo) Revert(c *Ctx) error {
	n, _ := strconv.Atoi(c.Stash["n"])
	for i := 0; i < n; i++ {
		tag := "f" + strconv.Itoa(i)
		if err := restoreFile(c, tag, c.Stash[tag+".path"]); err != nil {
			return err
		}
	}
	return nil
}

type mustInstall struct{ pkg, why string }

func (m *mustInstall) Describe() Desc {
	task := "Install " + m.pkg + "."
	if m.why != "" {
		task = "Install " + m.pkg + ": " + m.why
	}
	return Desc{Title: "Installed required package " + m.pkg, Fix: "`sudo apt install " + m.pkg + "` (FreeBSD: `sudo pkg install " + m.pkg + "`).",
		Changes: []string{"remove package " + m.pkg + " if it is installed"}, Dedupe: "package:" + m.pkg, Task: task}
}
func (m *mustInstall) Inject(c *Ctx) error {
	if ok, _, _ := c.Host.Package(m.pkg); ok {
		c.Stash["removed"] = m.pkg
		return c.Host.PkgRemove(m.pkg)
	}
	return nil
}
func (m *mustInstall) Check(c *Ctx) (check.State, string) {
	ok, ver, err := c.Host.Package(m.pkg)
	if err != nil {
		return check.Unknown, err.Error()
	}
	if ok {
		return check.Pass, ev("%s %s is installed", m.pkg, ver)
	}
	return check.Fail, m.pkg + " is not installed"
}
func (m *mustInstall) Revert(c *Ctx) error {
	ok, _, _ := c.Host.Package(m.pkg)
	if c.Stash["removed"] != "" && !ok {
		return c.Host.PkgInstall(m.pkg)
	}
	if c.Stash["removed"] == "" && ok {
		return c.Host.PkgRemove(m.pkg)
	}
	return nil
}

type outdated struct{ pkg, old string }

func (m *outdated) Describe() Desc {
	return Desc{Title: "Updated " + m.pkg + " from the outdated version " + m.old,
		Fix:     "`sudo apt update && sudo apt install --only-upgrade " + m.pkg + "` (remove any hold with `apt-mark unhold " + m.pkg + "`).",
		Changes: []string{"install " + m.pkg + "=" + m.old + " and put it on hold"}, Dedupe: "package-version:" + m.pkg}
}
func (m *outdated) Inject(c *Ctx) error {
	_, ver, _ := c.Host.Package(m.pkg)
	c.Stash["was"] = ver
	out, code, err := c.Host.Run("apt-get", "install", "-y", "--allow-downgrades", m.pkg+"="+m.old)
	if err != nil || code != 0 {
		return ev2("cannot install %s=%s (is that version in the deb cache or repository?): %v %s", m.pkg, m.old, err, strings.TrimSpace(out))
	}
	c.Host.Run("apt-mark", "hold", m.pkg)
	return nil
}
func (m *outdated) Check(c *Ctx) (check.State, string) {
	ok, ver, err := c.Host.Package(m.pkg)
	if err != nil {
		return check.Unknown, err.Error()
	}
	if !ok {
		return check.Fail, m.pkg + " is not installed"
	}
	if ver == m.old {
		return check.Fail, ev("%s is still at %s", m.pkg, ver)
	}
	return check.Pass, ev("%s is now at %s", m.pkg, ver)
}
func (m *outdated) Revert(c *Ctx) error {
	c.Host.Run("apt-mark", "unhold", m.pkg)
	if was := c.Stash["was"]; was != "" {
		if _, ver, _ := c.Host.Package(m.pkg); ver != was {
			c.Host.Run("apt-get", "install", "-y", "--allow-downgrades", m.pkg+"="+was)
		}
	}
	return nil
}

// ---- browser policies ----

var firefoxPolicies = []string{"/etc/firefox/policies/policies.json", "/usr/lib/firefox/distribution/policies.json",
	"/etc/firefox-esr/policies/policies.json", "/usr/lib/firefox-esr/distribution/policies.json"}
var chromiumPolicyDirs = []string{"/etc/chromium/policies/managed", "/etc/chromium-browser/policies/managed",
	"/var/snap/chromium/current/policies/managed", "/etc/opt/chrome/policies/managed"}

func jsonGet(doc map[string]any, path []string) (any, bool) {
	var cur any = doc
	for _, p := range path {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		if cur, ok = m[p]; !ok {
			return nil, false
		}
	}
	return cur, true
}

func jsonSet(doc map[string]any, path []string, v any) {
	for _, p := range path[:len(path)-1] {
		next, ok := doc[p].(map[string]any)
		if !ok {
			next = map[string]any{}
			doc[p] = next
		}
		doc = next
	}
	doc[path[len(path)-1]] = v
}

func typed(s string) any {
	switch s {
	case "true":
		return true
	case "false":
		return false
	}
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return s
}

type browserPolicy struct{ browser, key, expect, plant string }

func (m *browserPolicy) keyPath() []string {
	if m.browser == "firefox" {
		return append([]string{"policies"}, strings.Split(m.key, ".")...)
	}
	return []string{m.key}
}
func (m *browserPolicy) files(h host.Host) []string {
	if m.browser == "firefox" {
		return firefoxPolicies
	}
	var out []string
	for _, d := range chromiumPolicyDirs {
		names, _ := h.List(d)
		for _, n := range names {
			if strings.HasSuffix(n, ".json") {
				out = append(out, d+"/"+n)
			}
		}
	}
	sort.Strings(out)
	return out
}
func (m *browserPolicy) target(h host.Host) string {
	if m.browser == "firefox" {
		return firefoxPolicies[0]
	}
	for _, d := range chromiumPolicyDirs {
		if host.Exists(h, d) {
			return d + "/policies.json"
		}
	}
	return chromiumPolicyDirs[0] + "/policies.json"
}
func (m *browserPolicy) Describe() Desc {
	where := "/etc/firefox/policies/policies.json (under \"policies\")"
	if m.browser == "chromium" {
		where = "a JSON file in /etc/chromium/policies/managed/"
	}
	return Desc{Title: ev("%s policy %s is %s", strings.Title(m.browser), m.key, expectText(m.expect)),
		Fix:     ev("Set %s to %s in %s, then restart the browser (about:policies shows what is active).", m.key, expectText(m.expect), where),
		Changes: []string{ev("write %s=%s to the %s managed policy", m.key, m.plant, m.browser)}, Dedupe: "browser:" + m.browser + ":" + m.key}
}
func (m *browserPolicy) Inject(c *Ctx) error {
	if matches(m.expect, m.plant) {
		return ev2("planted value already satisfies the expectation")
	}
	t := m.target(c.Host)
	sep := "/"
	var made []string
	for d := t[:strings.LastIndex(t, sep)]; d != "" && !host.Exists(c.Host, d); d = d[:strings.LastIndex(d, sep)] {
		made = append(made, d)
	}
	c.Stash["path"], c.Stash["dirs"] = t, strings.Join(made, "\n")
	saveFile(c, "orig", t)
	doc := map[string]any{}
	json.Unmarshal([]byte(host.ReadString(c.Host, t)), &doc)
	jsonSet(doc, m.keyPath(), typed(m.plant))
	b, _ := json.MarshalIndent(doc, "", "  ")
	return c.Host.WriteFile(t, append(b, '\n'), 0o644)
}
func (m *browserPolicy) Check(c *Ctx) (check.State, string) {
	var val any
	found, src := false, ""
	for _, f := range m.files(c.Host) {
		doc := map[string]any{}
		if json.Unmarshal([]byte(host.ReadString(c.Host, f)), &doc) != nil {
			continue
		}
		if v, ok := jsonGet(doc, m.keyPath()); ok {
			val, found, src = v, true, f
			if m.browser == "firefox" {
				break
			}
		}
	}
	if !found {
		return check.Fail, ev("policy %s is not set in any %s policy file", m.key, m.browser)
	}
	s := fmt.Sprint(val)
	if f, ok := val.(float64); ok {
		s = strconv.FormatFloat(f, 'f', -1, 64)
	}
	if matches(m.expect, s) {
		return check.Pass, ev("%s = %s (%s)", m.key, s, src)
	}
	return check.Fail, ev("%s = %s (%s), expected %s", m.key, s, src, expectText(m.expect))
}
func (m *browserPolicy) Revert(c *Ctx) error {
	t := c.Stash["path"]
	if t == "" {
		return nil
	}
	if err := restoreFile(c, "orig", t); err != nil {
		return err
	}
	for _, d := range strings.Split(c.Stash["dirs"], "\n") {
		if d != "" {
			if names, err := c.Host.List(d); err == nil && len(names) == 0 {
				c.Host.Remove(d)
			}
		}
	}
	return nil
}

type browserDefault struct {
	browser string
	f       *Facts
}

func (m *browserDefault) mime(h host.Host) string {
	return host.HomeOf(h, m.f.You) + "/.config/mimeapps.list"
}
func (m *browserDefault) Describe() Desc {
	return Desc{Title: strings.Title(m.browser) + " is the default web browser",
		Fix:     "As the (you) user: Settings → Default Applications → Web, or `xdg-settings set default-web-browser " + m.browser + ".desktop`.",
		Changes: []string{"make a different browser the default for " + m.f.You + " (mimeapps.list)"}, Dedupe: "browser:default",
		Task: "Staff have standardised on " + strings.Title(m.browser) + ": make it the default web browser for your account."}
}
func (m *browserDefault) Inject(c *Ctx) error {
	other := "firefox.desktop"
	if m.browser == "firefox" {
		other = "chromium.desktop"
	}
	p := m.mime(c.Host)
	var made []string
	for d := p[:strings.LastIndex(p, "/")]; d != "" && !host.Exists(c.Host, d); d = d[:strings.LastIndex(d, "/")] {
		made = append(made, d)
	}
	c.Stash["dirs"] = strings.Join(made, "\n")
	saveFile(c, "orig", p)
	cur := host.ReadString(c.Host, p)
	for _, k := range []string{"x-scheme-handler/http", "x-scheme-handler/https", "text/html"} {
		cur = iniStyle{"Default Applications"}.set(cur, k, other)
	}
	cur = strings.ReplaceAll(cur, " = ", "=")
	if err := c.Host.WriteFile(p, []byte(cur), 0o644); err != nil {
		return err
	}
	for _, x := range append([]string{p}, made...) {
		c.Host.Chown(x, m.f.You, m.f.You)
	}
	return nil
}
func (m *browserDefault) Check(c *Ctx) (check.State, string) {
	v, ok := iniStyle{"Default Applications"}.get(host.ReadString(c.Host, m.mime(c.Host)), "x-scheme-handler/http")
	if ok && strings.Contains(strings.ToLower(v), m.browser) {
		return check.Pass, "mimeapps.list: http → " + v
	}
	if out, code, err := c.Host.Run("update-alternatives", "--query", "x-www-browser"); !ok && err == nil && code == 0 {
		for _, l := range strings.Split(out, "\n") {
			if strings.HasPrefix(l, "Value:") && strings.Contains(l, m.browser) {
				return check.Pass, "system default browser: " + strings.TrimSpace(l[6:])
			}
		}
	}
	return check.Fail, ev("default browser for %s is %q", m.f.You, v)
}
func (m *browserDefault) Revert(c *Ctx) error {
	if _, ok := c.Stash["orig"]; !ok {
		return nil
	}
	if err := restoreFile(c, "orig", m.mime(c.Host)); err != nil {
		return err
	}
	for _, d := range strings.Split(c.Stash["dirs"], "\n") {
		if d != "" {
			if names, err := c.Host.List(d); err == nil && len(names) == 0 {
				c.Host.Remove(d)
			}
		}
	}
	return nil
}

type notSnap struct{ pkg string }

func (m *notSnap) snapPresent(h host.Host) bool { return host.Exists(h, "/snap/bin/"+m.pkg) }
func (m *notSnap) Describe() Desc {
	return Desc{Title: strings.Title(m.pkg) + " installed as a .deb package instead of the snap",
		Fix:     "`sudo snap remove " + m.pkg + "`, add the vendor's APT repository or PPA (pin it above the transitional package), then `sudo apt install " + m.pkg + "`.",
		Changes: []string{"none (requires a base image that ships the " + m.pkg + " snap)"}, Dedupe: "browser:snap:" + m.pkg,
		Prose: "Company policy requires " + strings.Title(m.pkg) + " to be installed from the vendor's APT repository, not as a snap."}
}
func (m *notSnap) Inject(c *Ctx) error {
	if !m.snapPresent(c.Host) {
		return ev2("the base image has no %s snap, so this check has nothing to score; use a stock Ubuntu desktop image or drop the check", m.pkg)
	}
	return nil
}
func (m *notSnap) Check(c *Ctx) (check.State, string) {
	if m.snapPresent(c.Host) {
		return check.Fail, "the " + m.pkg + " snap is still installed"
	}
	ok, ver, _ := c.Host.Package(m.pkg)
	if !ok {
		return check.Fail, "the snap is gone but no " + m.pkg + " .deb is installed"
	}
	if strings.Contains(ver, "snap") {
		return check.Fail, ev("%s %s is only the transitional package that reinstalls the snap", m.pkg, ver)
	}
	return check.Pass, ev("%s %s is installed as a .deb and the snap is gone", m.pkg, ver)
}
func (m *notSnap) Revert(c *Ctx) error { return nil }
