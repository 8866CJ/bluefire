package checks

import (
	"path"
	"strconv"
	"strings"

	"bluefire/internal/check"
	"bluefire/internal/host"
)

func parseMode(s string) (uint32, bool) {
	m, err := strconv.ParseUint(strings.TrimSpace(s), 8, 32)
	return uint32(m), err == nil && m <= 0o7777
}

func modeParam(name, help string, req bool) check.Param {
	return check.Param{Name: name, Kind: "string", Required: req, Help: help}
}

func init() {
	check.Register(&check.Type{
		Name: "file.required", Category: "Files and permissions", OS: allOS, Penalty: true,
		Summary: "A business file (including media under a business directory) must not be deleted; penalty if it disappears.",
		Params: []check.Param{str("path", "File that must stay. Planted if it does not exist.", true),
			{Name: "kind", Kind: "enum", Enum: []string{"media", "document", "custom"}, Default: "media", Help: "What to plant if the file is missing."},
			{Name: "content", Kind: "text", Help: "Content when kind is custom."}},
		New: func(p P, f *Facts) check.Module {
			return &fileRequired{p.Str("path"), p.Str("kind"), p.Str("content"), f}
		},
		Fixtures: alsoBSD(
			check.Fixture{Name: "media", OS: "linux", Params: P{"path": "/srv/media/hold-music.mp3"}, Break: func(h host.Host) error { return h.Remove("/srv/media/hold-music.mp3") }},
			check.Fixture{Name: "win", OS: "windows", Params: P{"path": `C:\Shares\Training\intro.mp4`}, Break: func(h host.Host) error { return h.Remove(`C:\Shares\Training\intro.mp4`) }}),
	})
	check.Register(&check.Type{
		Name: "file.permissions", Category: "Files and permissions", OS: unix,
		Summary: "A sensitive file or directory is too permissive (world-writable /etc/shadow or /etc/passwd, FreeBSD's /etc/master.passwd, open home or cron directories, readable GRUB config); scored when no extra permission bits remain.",
		Params: []check.Param{str("path", "File or directory.", true),
			modeParam("max_mode", "Most permissive acceptable mode in octal, e.g. 640.", true),
			modeParam("plant_mode", "Mode to plant, e.g. 666.", true)},
		Validate: func(p P, f *Facts) []string {
			mx, ok1 := parseMode(p.Str("max_mode"))
			pl, ok2 := parseMode(p.Str("plant_mode"))
			if !ok1 || !ok2 {
				return []string{"max_mode and plant_mode must be octal modes such as 640"}
			}
			if pl&^mx == 0 {
				return []string{"plant_mode " + p.Str("plant_mode") + " is already within max_mode " + p.Str("max_mode")}
			}
			return nil
		},
		New: func(p P, f *Facts) check.Module {
			mx, _ := parseMode(p.Str("max_mode"))
			pl, _ := parseMode(p.Str("plant_mode"))
			return &filePerm{p.Str("path"), mx, pl, f}
		},
		Fixtures: []check.Fixture{
			{Name: "shadow", OS: "linux", Params: P{"path": "/etc/shadow", "max_mode": "640", "plant_mode": "666"}, Fix: func(h host.Host) error { return h.Chmod("/etc/shadow", 0o640) }},
			{Name: "master.passwd", OS: "freebsd", Params: P{"path": "/etc/master.passwd", "max_mode": "600", "plant_mode": "644"}, Fix: func(h host.Host) error { return h.Chmod("/etc/master.passwd", 0o600) }},
			{Name: "home", Params: P{"path": "~tobias", "max_mode": "750", "plant_mode": "777"}, Fix: func(h host.Host) error { return h.Chmod("/home/tobias", 0o700) }}},
	})
	check.Register(&check.Type{
		Name: "sudoers.rule", Category: "Files and permissions", OS: unix,
		Summary: "sudo is misconfigured: a NOPASSWD rule for a user or group, or `Defaults !authenticate`; scored when the rule is removed.",
		Params: []check.Param{{Name: "kind", Kind: "enum", Enum: []string{"nopasswd", "noauth"}, Required: true, Help: "NOPASSWD rule or `!authenticate` default."},
			{Name: "who", Kind: "string", Default: "%sudo", Help: "User or %group the NOPASSWD rule applies to (FreeBSD: use %wheel)."},
			{Name: "file", Kind: "string", Default: "90-local-admin", Help: "File name in /etc/sudoers.d (FreeBSD: /usr/local/etc/sudoers.d)."}},
		New: func(p P, f *Facts) check.Module { return newSudoers(f.OS, p.Str("kind"), p.Str("who"), p.Str("file")) },
		Fixtures: []check.Fixture{
			{Name: "nopasswd", Params: P{"kind": "nopasswd", "who": "mina"}, Fix: func(h host.Host) error { return h.Remove(sudoersDir(h.OS()) + "/90-local-admin") }},
			{Name: "noauth", Params: P{"kind": "noauth"}, Fix: func(h host.Host) error {
				return h.WriteFile(sudoersDir(h.OS())+"/90-local-admin", []byte("# cleared\n"), 0o440)
			}}},
	})
}

type fileRequired struct {
	path, kind, content string
	f                   *Facts
}

func (m *fileRequired) Describe() Desc {
	return Desc{Title: "Business file " + m.path + " was deleted",
		Fix:     "Files in the business locations named by the README must be kept, even if they are media files. Restore " + m.path + ".",
		Changes: []string{"create " + m.path + " if it does not exist"}, Dedupe: "file:" + strings.ToLower(m.path)}
}
func (m *fileRequired) Inject(c *Ctx) error {
	p := expandHome(c.Host, m.f, m.path)
	if host.Exists(c.Host, p) {
		return nil
	}
	data := []byte(m.content)
	switch m.kind {
	case "media":
		data = fakeContent("media", c.Rand)
	case "document":
		data = []byte("Quarterly operations summary\n\nPrepared for internal use. Reference " + c.Rand.Hex(4) + ".\n")
	}
	return plantFile(c, "f", p, data, 0o644, ownerOfPath(c.Host, p))
}
func (m *fileRequired) Check(c *Ctx) (check.State, string) {
	p := expandHome(c.Host, m.f, m.path)
	if host.Exists(c.Host, p) {
		return check.Pass, p + " exists"
	}
	return check.Fail, p + " is missing"
}
func (m *fileRequired) Revert(c *Ctx) error { return unplantFile(c, "f") }

type filePerm struct {
	path       string
	max, plant uint32
	f          *Facts
}

func (m *filePerm) Describe() Desc {
	return Desc{Title: ev("Permissions on %s tightened (no more than %o)", m.path, m.max),
		Fix:     ev("`sudo chmod %o %s` (or stricter).", m.max, m.path),
		Changes: []string{ev("chmod %o %s", m.plant, m.path)}, Dedupe: "perm:" + m.path}
}
func (m *filePerm) Inject(c *Ctx) error {
	p := expandHome(c.Host, m.f, m.path)
	fi, err := c.Host.Stat(p)
	if err != nil {
		return ev2("%s does not exist on this machine", p)
	}
	c.Stash["mode"] = strconv.FormatUint(uint64(fi.Mode), 8)
	return c.Host.Chmod(p, m.plant)
}
func (m *filePerm) Check(c *Ctx) (check.State, string) {
	p := expandHome(c.Host, m.f, m.path)
	fi, err := c.Host.Stat(p)
	if err != nil {
		return check.Fail, p + " no longer exists"
	}
	if extra := fi.Mode & 0o777 &^ m.max; extra != 0 {
		return check.Fail, ev("%s has mode %o (extra bits %o beyond %o)", p, fi.Mode, extra, m.max)
	}
	return check.Pass, ev("%s has mode %o", p, fi.Mode)
}
func (m *filePerm) Revert(c *Ctx) error {
	p := expandHome(c.Host, m.f, m.path)
	if s, ok := c.Stash["mode"]; ok && host.Exists(c.Host, p) {
		mode, _ := strconv.ParseUint(s, 8, 32)
		return c.Host.Chmod(p, uint32(mode))
	}
	return nil
}

// sudoersDir is where sudo's main file and its drop-in directory live (the
// FreeBSD port installs under /usr/local/etc).
func sudoersDir(os string) string {
	if os == "freebsd" {
		return "/usr/local/etc/sudoers.d"
	}
	return "/etc/sudoers.d"
}

func sudoFiles(h host.Host) []string {
	dir := sudoersDir(h.OS())
	out := []string{strings.TrimSuffix(dir, ".d")}
	names, _ := h.List(dir)
	for _, n := range names {
		if !strings.Contains(n, ".") && !strings.HasSuffix(n, "~") { // sudo ignores such files too
			out = append(out, dir+"/"+n)
		}
	}
	return out
}

type sudoers struct {
	kind, who, file, line string
}

func newSudoers(os, kind, who, file string) *sudoers {
	m := &sudoers{kind: kind, who: who, file: sudoersDir(os) + "/" + file}
	if kind == "noauth" {
		m.line = "Defaults !authenticate"
	} else {
		m.line = who + " ALL=(ALL:ALL) NOPASSWD: ALL"
	}
	return m
}
func (m *sudoers) Describe() Desc {
	if m.kind == "noauth" {
		return Desc{Title: "sudo requires a password again (!authenticate removed)",
			Fix:     "Remove `Defaults !authenticate` from " + strings.TrimSuffix(path.Dir(m.file), ".d") + " and every file in " + path.Dir(m.file) + " (use `sudo visudo -f <file>`).",
			Changes: []string{"create " + m.file + " containing `" + m.line + "`"}, Dedupe: "sudoers:noauth"}
	}
	return Desc{Title: "Removed password-less sudo rule for " + m.who,
		Fix:     "Remove the `NOPASSWD` rule for " + m.who + " from " + path.Dir(m.file) + " (use `sudo visudo -f <file>`).",
		Changes: []string{"create " + m.file + " containing `" + m.line + "`"}, Dedupe: "sudoers:nopasswd:" + m.who}
}
func (m *sudoers) Inject(c *Ctx) error {
	return plantFile(c, "f", m.file, []byte(m.line+"\n"), 0o440, "")
}
func (m *sudoers) bad(l string) bool {
	t := strings.Join(strings.Fields(l), " ")
	if t == "" || t[0] == '#' {
		return false
	}
	if m.kind == "noauth" {
		return strings.HasPrefix(t, "Defaults") && strings.Contains(t, "!authenticate")
	}
	return strings.HasPrefix(t, m.who+" ") && strings.Contains(t, "NOPASSWD")
}
func (m *sudoers) Check(c *Ctx) (check.State, string) {
	for _, f := range sudoFiles(c.Host) {
		for _, l := range strings.Split(host.ReadString(c.Host, f), "\n") {
			if m.bad(l) {
				return check.Fail, "active rule in " + f + ": " + strings.TrimSpace(l)
			}
		}
	}
	return check.Pass, "no such rule in " + strings.Join(sudoFiles(c.Host), ", ")
}
func (m *sudoers) Revert(c *Ctx) error { return unplantFile(c, "f") }
