package checks

import (
	"strings"

	"bluefire/internal/check"
	"bluefire/internal/host"
	"bluefire/internal/rng"
)

func init() {
	check.Register(&check.Type{
		Name: "file.prohibited", Category: "Files and permissions", OS: allOS,
		Summary: "A file that should not be on the machine (media in a home directory, a plaintext password list, a PII dump); scored when it is removed.",
		Params: []check.Param{
			str("path", "Where to plant it. `~/x` is the (you) user's home, `~name/x` another user's.", true),
			{Name: "kind", Kind: "enum", Enum: []string{"media", "passwords", "pii", "custom"}, Default: "media", Help: "What the file pretends to be."},
			{Name: "content", Kind: "text", Help: "File content when kind is custom."},
		},
		Validate: func(p P, f *Facts) []string {
			for _, d := range f.BusinessDirs {
				if strings.HasPrefix(p.Str("path"), strings.TrimRight(d, `/\`)+"/") || strings.HasPrefix(p.Str("path"), strings.TrimRight(d, `/\`)+`\`) {
					return []string{"path is inside business directory " + d + ", where files must be kept; a prohibited file cannot be planted there"}
				}
			}
			return nil
		},
		New: func(p P, f *Facts) check.Module {
			return &fileProhibited{path: p.Str("path"), kind: p.Str("kind"), content: p.Str("content"), f: f}
		},
		Fixtures: alsoBSD(
			check.Fixture{Name: "mp3", OS: "linux", Params: P{"path": "~tobias/Music/summer-mix.mp3"},
				Fix: func(h host.Host) error { return h.Remove("/home/tobias/Music/summer-mix.mp3") }},
			check.Fixture{Name: "passwords", OS: "linux", Params: P{"path": "~/Documents/passwords.txt", "kind": "passwords"},
				Fix: func(h host.Host) error { return h.Remove("/home/kestrel/Documents/passwords.txt") }},
			check.Fixture{Name: "win-mp3", OS: "windows", Params: P{"path": "~tobias/Music/summer-mix.mp3"},
				Fix: func(h host.Host) error { return h.Remove(`C:\Users\tobias\Music\summer-mix.mp3`) }},
		),
	})
}

type fileProhibited struct {
	path, kind, content string
	f                   *Facts
}

func (m *fileProhibited) what() string {
	switch m.kind {
	case "passwords":
		return "plaintext password list"
	case "pii":
		return "file containing personal information"
	case "custom":
		return "prohibited file"
	}
	return "prohibited media file"
}

func (m *fileProhibited) Describe() Desc {
	return Desc{Title: "Removed " + m.what() + " " + m.path,
		Fix:     "Delete " + m.path + ". Non-work media and files that expose passwords or personal data are not allowed on company machines.",
		Changes: []string{"create " + m.what() + " at " + m.path}, Dedupe: "file:" + strings.ToLower(m.path)}
}

func fakeContent(kind string, r *rng.Stream) []byte {
	switch kind {
	case "passwords":
		var b strings.Builder
		b.WriteString("# do not share!!\n")
		for _, u := range []string{"payroll-portal", "wifi-guest", "vendor-ftp", "old-admin"} {
			b.WriteString(u + " : " + r.From("abcdefghijkmnpqrstuvwxyz", 6) + r.From("23456789", 2) + "\n")
		}
		return []byte(b.String())
	case "pii":
		var b strings.Builder
		b.WriteString("name,dob,ssn,card\n")
		for _, n := range []string{"Avery Lindqvist", "Noor Castellan", "Jun Whitlock"} {
			// 000-prefixed SSNs and 0000-prefixed card numbers are never valid: training data only.
			b.WriteString(n + ",19" + r.From("6789", 1) + r.From("0123456789", 1) + "-0" + r.From("123456789", 1) + "-1" + r.From("0123456789", 1) +
				",000-" + r.From("0123456789", 2) + "-" + r.From("0123456789", 4) + ",0000-" + r.From("0123456789", 4) + "-" + r.From("0123456789", 4) + "-" + r.From("0123456789", 4) + "\n")
		}
		return []byte(b.String())
	}
	// "Media": an ID3 tag followed by noise. Not playable, not copyrighted.
	return append([]byte("ID3\x03\x00\x00\x00\x00\x00\x0aTIT2\x00\x00\x00\x00\x00\x00"), r.Bytes(2048)...)
}

func (m *fileProhibited) Inject(c *Ctx) error {
	p := expandHome(c.Host, m.f, m.path)
	data := []byte(m.content)
	if m.kind != "custom" {
		data = fakeContent(m.kind, c.Rand)
	}
	return plantFile(c, "f", p, data, 0o644, ownerOfPath(c.Host, p))
}

func (m *fileProhibited) Check(c *Ctx) (check.State, string) {
	p := expandHome(c.Host, m.f, m.path)
	if c.Stash["f.path"] != "" {
		p = c.Stash["f.path"]
	}
	if host.Exists(c.Host, p) {
		return check.Fail, ev("%s still exists", p)
	}
	return check.Pass, ev("%s has been removed", p)
}

func (m *fileProhibited) Revert(c *Ctx) error { return unplantFile(c, "f") }
