package checks

import (
	"regexp"
	"strings"

	"bluefire/internal/check"
	"bluefire/internal/host"
)

// Service weaknesses a competitor fixes without deleting the service: an
// unquoted path with spaces, and a service DACL that lets ordinary users
// reconfigure it. Both plant their own (inert) service so they never touch a
// Windows one.

const svcRoot = `HKLM\SYSTEM\CurrentControlSet\Services\`

// plantedService creates a demand-start service whose binary is the inert
// noop executable at exe; binPath is written to ImagePath exactly as given.
func plantedService(c *Ctx, name, display, exe, binPath string) error {
	if s, _ := c.Host.Service(name); s.Exists {
		return ev2("service %s already exists on the base image", name)
	}
	if err := plantFile(c, "x", exe, noopEXE, 0o755, ""); err != nil {
		return err
	}
	c.Stash["planted"] = "1"
	out, code, err := c.Host.Run("sc.exe", "create", name, "binPath=", binPath, "start=", "demand", "DisplayName=", display)
	if err != nil || code != 0 {
		return ev2("sc.exe create %s failed (exit %d): %s", name, code, strings.TrimSpace(out))
	}
	return c.Host.RegSet(svcRoot+name, "ImagePath", "REG_SZ", binPath)
}

func removePlantedService(c *Ctx, name string) error {
	if c.Stash["planted"] == "" {
		return nil
	}
	if s, _ := c.Host.Service(name); s.Exists {
		if out, code, err := c.Host.Run("sc.exe", "delete", name); err != nil || code != 0 {
			return ev2("sc.exe delete %s failed (exit %d): %s", name, code, strings.TrimSpace(out))
		}
	}
	c.Host.RegDel(svcRoot+name, "") // sc.exe delete already removes it on Windows; a busy key is not an error
	return unplantFile(c, "x")
}

// unquotedPath: ImagePath C:\Program Files\<dir>\<exe> without quotes, so
// Windows tries C:\Program.exe, C:\Program Files\<first word>.exe ... first.
type unquotedPath struct{ name, display, dir, exe string }

func (m *unquotedPath) path() string { return `C:\Program Files\` + m.dir + `\` + m.exe }
func (m *unquotedPath) Describe() Desc {
	return Desc{Title: "Quoted the path of service " + m.name,
		Fix: "The service's path has spaces and no quotes, so Windows would run C:\\Program.exe or C:\\Program Files\\" + strings.Fields(m.dir)[0] +
			".exe first. Put quotes around it: `sc.exe config " + m.name + " binPath= \"\\\"" + m.path() + "\\\"\"` (or edit ImagePath under " + svcRoot + m.name + ").",
		Changes: []string{"create " + m.path(), "create demand-start service " + m.name + " with the unquoted path " + m.path()},
		Dedupe:  "svc-unquoted:" + strings.ToLower(m.name),
		Inert:   "The service binary only calls ExitProcess(0) and the service is not started."}
}
func (m *unquotedPath) Inject(c *Ctx) error {
	return plantedService(c, m.name, m.display, m.path(), m.path())
}
func (m *unquotedPath) Check(c *Ctx) (check.State, string) {
	s, err := c.Host.Service(m.name)
	if err != nil {
		return check.Unknown, err.Error()
	}
	if !s.Exists {
		return check.Fail, "service " + m.name + " was deleted; it is needed, only its path was wrong"
	}
	v, _, _ := c.Host.RegGet(svcRoot+m.name, "ImagePath")
	if p := strings.TrimSpace(v); strings.HasPrefix(p, `"`) || !strings.Contains(strings.SplitN(strings.ToLower(p), ".exe", 2)[0], " ") {
		return check.Pass, "ImagePath = " + v
	}
	return check.Fail, "ImagePath is unquoted: " + v
}
func (m *unquotedPath) Revert(c *Ctx) error { return removePlantedService(c, m.name) }

// weakServiceACL: Everyone (or another broad group) may reconfigure the
// service, so any user can point its binary at their own program and get SYSTEM.
type weakServiceACL struct{ name, display, dir, exe, who string }

// default DACL sc.exe gives a new service, plus the planted ACE
const svcDefaultSD = "D:(A;;CCLCSWRPWPDTLOCRRC;;;SY)(A;;CCDCLCSWRPWPDTLOCRSDRCWDWO;;;BA)(A;;CCLCSWLOCRRC;;;IU)(A;;CCLCSWLOCRRC;;;SU)"

var broadSIDs = map[string]string{"WD": "Everyone", "AU": "Authenticated Users", "BU": "Users", "IU": "Interactive", "AN": "Anonymous"}
var aceRe = regexp.MustCompile(`\(A;[^;]*;([A-Z]+|0x[0-9a-fA-F]+);[^;]*;[^;]*;([^)]+)\)`)

// weakACEs lists the broad principals that may change, take over or delete the service.
func weakACEs(sddl string) []string {
	dacl := sddl
	if i := strings.Index(dacl, "S:"); i >= 0 {
		dacl = dacl[:i]
	}
	var bad []string
	for _, m := range aceRe.FindAllStringSubmatch(dacl, -1) {
		who, ok := broadSIDs[strings.ToUpper(m[2])]
		if !ok {
			if m[2] == "S-1-1-0" {
				who, ok = "Everyone", true
			} else if m[2] == "S-1-5-11" {
				who, ok = "Authenticated Users", true
			} else if m[2] == "S-1-5-32-545" {
				who, ok = "Users", true
			}
		}
		if !ok {
			continue
		}
		r := m[1]
		if strings.HasPrefix(r, "0x") {
			bad = append(bad, who+" ("+r+")")
			continue
		}
		for i := 0; i+1 < len(r); i += 2 {
			switch r[i : i+2] {
			case "DC", "WD", "WO", "GA", "GW", "SD":
				bad = append(bad, who+" ("+r+")")
				i = len(r)
			}
		}
	}
	return bad
}

func (m *weakServiceACL) path() string { return `C:\Program Files\` + m.dir + `\` + m.exe }
func (m *weakServiceACL) Describe() Desc {
	return Desc{Title: "Removed " + broadSIDs[m.who] + "'s right to reconfigure service " + m.name,
		Fix:     "`sc.exe sdshow " + m.name + "` shows an ACE for " + m.who + " (" + broadSIDs[m.who] + ") with change-config rights (DC/WD/WO). Remove it: `sc.exe sdset " + m.name + " \"" + svcDefaultSD + "\"`.",
		Changes: []string{"create " + m.path(), "create demand-start service " + m.name, "grant " + broadSIDs[m.who] + " full control of service " + m.name},
		Dedupe:  "svc-acl:" + strings.ToLower(m.name),
		Inert:   "The service binary only calls ExitProcess(0) and the service is not started."}
}
func (m *weakServiceACL) Inject(c *Ctx) error {
	if err := plantedService(c, m.name, m.display, m.path(), `"`+m.path()+`"`); err != nil {
		return err
	}
	sd := svcDefaultSD + "(A;;CCDCLCSWRPWPDTLOCRSDRCWDWO;;;" + m.who + ")"
	out, code, err := c.Host.Run("sc.exe", "sdset", m.name, sd)
	if err != nil || code != 0 {
		return ev2("sc.exe sdset %s failed (exit %d): %s", m.name, code, strings.TrimSpace(out))
	}
	return nil
}
func (m *weakServiceACL) Check(c *Ctx) (check.State, string) {
	s, err := c.Host.Service(m.name)
	if err != nil {
		return check.Unknown, err.Error()
	}
	if !s.Exists {
		return check.Fail, "service " + m.name + " was deleted; it is needed, only its permissions were wrong"
	}
	out, code, err := c.Host.Run("sc.exe", "sdshow", m.name)
	if err != nil || code != 0 {
		return check.Unknown, "sc.exe sdshow failed: " + strings.TrimSpace(out)
	}
	if bad := weakACEs(strings.TrimSpace(out)); len(bad) > 0 {
		return check.Fail, "broad groups can reconfigure " + m.name + ": " + strings.Join(bad, ", ")
	}
	return check.Pass, "no broad group can reconfigure " + m.name
}
func (m *weakServiceACL) Revert(c *Ctx) error { return removePlantedService(c, m.name) }

func init() {
	svcParams := []check.Param{
		{Name: "name", Kind: "string", Required: true, Help: "Service name (no spaces)."},
		{Name: "display", Kind: "string", Required: true, Help: "Display name."},
		{Name: "dir", Kind: "string", Required: true, Help: `Folder under C:\Program Files (should contain a space, e.g. "Kestrel Relay\Agent").`},
		{Name: "exe", Kind: "string", Default: "agent.exe", Help: "Executable name."},
	}
	validSvc := func(p P, f *Facts) []string {
		if n := p.Str("name"); n == "" || strings.ContainsAny(n, " \t\"/"+`\`) {
			return []string{"name must be a non-empty service name without spaces, quotes or slashes"}
		}
		if strings.TrimSpace(p.Str("dir")) == "" || strings.ContainsAny(p.Str("dir"), `":`) {
			return []string{"dir must be a folder name under C:\\Program Files"}
		}
		return nil
	}
	check.Register(&check.Type{
		Name: "win.unquoted_service_path", Category: "Packages and malware", OS: windows,
		Summary: "A third-party service's path contains spaces and has no quotes (a classic privilege-escalation hole); scored when the path is quoted and the service still exists.",
		Params:  svcParams, Validate: func(p P, f *Facts) []string {
			errs := validSvc(p, f)
			if !strings.Contains(p.Str("dir"), " ") {
				errs = append(errs, "dir must contain a space, or the unquoted path is harmless")
			}
			return errs
		},
		New: func(p P, f *Facts) check.Module {
			return &unquotedPath{p.Str("name"), p.Str("display"), p.Str("dir"), p.Str("exe")}
		},
		Fixtures: []check.Fixture{{Name: "quote", Params: P{"name": "RelayAgent", "display": "Relay Agent", "dir": `Kestrel Relay\Agent`},
			Fix: func(h host.Host) error {
				return h.RegSet(svcRoot+"RelayAgent", "ImagePath", "REG_SZ", `"C:\Program Files\Kestrel Relay\Agent\agent.exe"`)
			}}},
	})
	check.Register(&check.Type{
		Name: "win.service_permissions", Category: "Packages and malware", OS: windows,
		Summary: "A third-party service's permissions let Everyone (or Users) reconfigure it, so any user can make it run their own program as SYSTEM; scored when no broad group holds change rights and the service still exists.",
		Params: append(append([]check.Param{}, svcParams...), check.Param{Name: "who", Kind: "enum", Enum: []string{"WD", "AU", "BU", "IU"}, Default: "WD",
			Help: "Who gets full control: WD Everyone, AU Authenticated Users, BU Users, IU Interactive."}),
		Validate: validSvc,
		New: func(p P, f *Facts) check.Module {
			return &weakServiceACL{p.Str("name"), p.Str("display"), p.Str("dir"), p.Str("exe"), p.Str("who")}
		},
		Fixtures: []check.Fixture{{Name: "sdset", Params: P{"name": "LoadQueue", "display": "Load Queue", "dir": "Kestrel Queue"},
			Fix: func(h host.Host) error {
				_, _, err := h.Run("sc.exe", "sdset", "LoadQueue", svcDefaultSD)
				return err
			}}},
	})
}
