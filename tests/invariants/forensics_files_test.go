package invariants

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"

	"bluefire/internal/check"
	"bluefire/internal/host"
	"bluefire/internal/scenario"
)

// BF-P4. A competitor edits the question file in whatever editor the image
// has. Whatever they do that CyberPatriot's own instructions allow, the right
// answer counts and a wrong or blank one does not. The editing styles below
// come from the instructions block that ships in every real question file.

type edit struct {
	name string
	// body gets the planted file text and the answer; it returns the new file bytes.
	body func(orig, ans, nl string) []byte
}

func replacePlaceholder(orig, ans string) string {
	i := strings.LastIndex(orig, "<Type Answer Here>")
	return orig[:i] + ans + orig[i+len("<Type Answer Here>"):]
}

func utf16le(s string, bom bool) []byte {
	var out []byte
	if bom {
		out = append(out, 0xFF, 0xFE)
	}
	for _, u := range utf16.Encode([]rune(s)) {
		out = append(out, byte(u), byte(u>>8))
	}
	return out
}

var goodEdits = []edit{
	{"replace-placeholder", func(o, a, nl string) []byte { return []byte(replacePlaceholder(o, a)) }},
	{"no-space-after-colon", func(o, a, nl string) []byte {
		return []byte(strings.Replace(replacePlaceholder(o, a), "ANSWER: "+a, "ANSWER:"+a, 1))
	}},
	{"lowercase-label", func(o, a, nl string) []byte {
		s := replacePlaceholder(o, a)
		i := strings.LastIndex(s, "ANSWER:")
		return []byte(s[:i] + "answer:" + s[i+7:])
	}},
	{"trailing-spaces-and-period", func(o, a, nl string) []byte { return []byte(replacePlaceholder(o, a+".   ")) }},
	{"leading-tab-and-spaces", func(o, a, nl string) []byte { return []byte(replacePlaceholder(o, "\t  "+a)) }},
	{"answer-in-capitals", func(o, a, nl string) []byte { return []byte(replacePlaceholder(o, strings.ToUpper(a))) }},
	{"answer-in-lowercase", func(o, a, nl string) []byte { return []byte(replacePlaceholder(o, strings.ToLower(a))) }},
	{"doubled-spaces-inside", func(o, a, nl string) []byte {
		return []byte(replacePlaceholder(o, strings.ReplaceAll(a, " ", "  ")))
	}},
	{"new-line-added-and-placeholder-left", func(o, a, nl string) []byte { return []byte(o + "ANSWER: " + a + nl) }},
	{"no-final-newline", func(o, a, nl string) []byte { return []byte(strings.TrimRight(replacePlaceholder(o, a), "\r\n")) }},
	{"unix-line-endings", func(o, a, nl string) []byte {
		return []byte(strings.ReplaceAll(replacePlaceholder(o, a), "\r\n", "\n"))
	}},
	{"windows-line-endings", func(o, a, nl string) []byte {
		return []byte(strings.ReplaceAll(strings.ReplaceAll(replacePlaceholder(o, a), "\r\n", "\n"), "\n", "\r\n"))
	}},
	{"utf8-bom", func(o, a, nl string) []byte { return append([]byte("\xEF\xBB\xBF"), replacePlaceholder(o, a)...) }},
	{"example-block-deleted", func(o, a, nl string) []byte {
		i := strings.Index(o, strings.Repeat("=", 79))
		return []byte(replacePlaceholder(o[i:], a))
	}},
	{"ruler-deleted", func(o, a, nl string) []byte {
		s := replacePlaceholder(o, a)
		return []byte(strings.Replace(s, strings.Repeat("=", 79)+nl, "", 1))
	}},
}

// edits a Windows user can make with Notepad's "Save as ... Unicode"; the
// check should still read them.
var notepadEdits = []edit{
	{"utf16le-with-bom", func(o, a, nl string) []byte { return utf16le(replacePlaceholder(o, a), true) }},
}

var badEdits = []edit{
	{"untouched", func(o, a, nl string) []byte { return []byte(o) }},
	{"wrong-answer", func(o, a, nl string) []byte { return []byte(replacePlaceholder(o, a+" and more")) }},
	{"empty-answer", func(o, a, nl string) []byte { return []byte(replacePlaceholder(o, "")) }},
	{"answer-only-in-the-example-block", func(o, a, nl string) []byte {
		return []byte(strings.Replace(o, "ANSWER: Silver", "ANSWER: "+a, 1))
	}},
	{"answer-inside-a-longer-sentence", func(o, a, nl string) []byte {
		return []byte(replacePlaceholder(o, "I think it is "+a+" but I am not sure"))
	}},
	{"every-candidate-listed", func(o, a, nl string) []byte {
		return []byte(replacePlaceholder(o, "wrong one"+nl+"ANSWER: "+a+nl+"ANSWER: another wrong one"))
	}},
}

func forensicTarget(t *testing.T, scen string) (*built, scenario.CheckDef, string, string) {
	t.Helper()
	b := buildImage(t, filepath.Join("..", "..", "scenarios", scen+".yaml"), 1)
	for _, c := range b.Res.Checks {
		if strings.HasPrefix(c.Type, "forensics.") {
			ans := answerFor(b, c)
			if ans == "" {
				continue
			}
			n := 1
			if v, ok := c.Params["number"]; ok {
				fmt.Sscan(fmt.Sprint(v), &n)
			}
			p := host.Join(b.H, host.DesktopOf(b.H, b.Res.Facts.You), fmt.Sprintf("Forensics Question %d.txt", n))
			return b, c, ans, p
		}
	}
	t.Fatalf("%s has no forensics check", scen)
	return nil, scenario.CheckDef{}, "", ""
}

func TestForensicsAnswerFileEdits(t *testing.T) {
	for _, scen := range []string{"ubuntu2204-easy", "winserver2022-medium"} {
		for _, group := range []struct {
			edits  []edit
			want   check.State
			xfail  bool
			osOnly string
		}{{goodEdits, check.Pass, false, ""}, {badEdits, check.Fail, false, ""}} {
			for _, ed := range group.edits {
				scen, ed, group := scen, ed, group
				t.Run(scen+"/"+ed.name, func(t *testing.T) {
					b, c, ans, p := forensicTarget(t, scen)
					orig := host.ReadString(b.H, p)
					nl := "\n"
					if strings.Contains(orig, "\r\n") {
						nl = "\r\n"
					}
					if err := b.H.WriteFile(p, ed.body(orig, ans, nl), 0o644); err != nil {
						t.Fatal(err)
					}
					m, _ := b.module(c)
					if st, ev := m.Check(b.ctx(c.ID)); st != group.want {
						t.Errorf("%s: want %v got %v (%s)", ed.name, group.want, st, ev)
					}
				})
			}
		}
	}
}

// Notepad's "Unicode" encoding writes UTF-16. Not part of CyberPatriot's
// instructions, but the default Save As choice on older Windows; reported, not required.
func TestForensicsAnswerFileUTF16(t *testing.T) {
	var problems []string
	for _, ed := range notepadEdits {
		b, c, ans, p := forensicTarget(t, "winserver2022-medium")
		orig := host.ReadString(b.H, p)
		b.H.WriteFile(p, ed.body(orig, ans, "\r\n"), 0o644)
		m, _ := b.module(c)
		if st, ev := m.Check(b.ctx(c.ID)); st != check.Pass {
			problems = append(problems, fmt.Sprintf("%s: %v (%s)", ed.name, st, ev))
		}
	}
	known(t, "F-FQ-UTF16", "an answer saved by Notepad as UTF-16 is not read", problems)
}
