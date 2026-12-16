package checks

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strconv"
	"strings"

	"bluefire/internal/check"
	"bluefire/internal/host"
	"bluefire/internal/seal"
)

// Forensics questions are text files on the (you) user's desktop. The answer
// is typed after "ANSWER:" and compared, normalized, against salted hashes;
// once sealed, a question's parameters hold no plaintext answer.

// answerBlank is the placeholder a real question file carries on its answer line.
const answerBlank = "<Type Answer Here>"

func forensicsFile(h host.Host, f *Facts, n int) string {
	return host.Join(h, host.DesktopOf(h, f.You), "Forensics Question "+strconv.Itoa(n)+".txt")
}

func answerSalt(question string) string {
	s := sha256.Sum256([]byte("bluefire-forensics:" + question))
	return hex.EncodeToString(s[:8])
}

// sealAnswers replaces plaintext answers with hashes and drops every
// parameter that would reveal them.
func sealAnswers(question string, answers []string, p P, drop ...string) P {
	out := P{}
	for k, v := range p {
		out[k] = v
	}
	var hashes []any
	for _, a := range answers {
		hashes = append(hashes, seal.HashAnswer(a, answerSalt(question)))
	}
	out["answer_hashes"] = hashes
	for _, k := range append(drop, "answers") {
		delete(out, k)
	}
	return out
}

type forensic struct {
	n        int
	question string
	answers  []string // plaintext; empty once sealed
	hashes   []string
	f        *Facts
	// optional evidence file planted with the question
	evPath string
	evData func(c *Ctx) []byte
	fix    string
}

func (m *forensic) Describe() Desc {
	fix := m.fix
	if fix == "" {
		fix = "Work out the answer from the system and type it after `ANSWER:` in the file on the desktop."
	}
	ch := []string{"write Forensics Question " + strconv.Itoa(m.n) + ".txt to the desktop"}
	if m.evPath != "" {
		ch = append(ch, "create "+m.evPath)
	}
	return Desc{Title: "Forensics Question " + strconv.Itoa(m.n) + " correct", Fix: fix, Changes: ch,
		Dedupe: "forensics:" + answerSalt(m.question), Question: m.question, Answers: m.answers}
}

func (m *forensic) Inject(c *Ctx) error {
	if m.evPath != "" {
		p := expandHome(c.Host, m.f, m.evPath)
		if err := plantFile(c, "ev", p, m.evData(c), 0o644, ownerOfPath(c.Host, p)); err != nil {
			return err
		}
	}
	nl := "\n"
	if c.Host.OS() == "windows" {
		nl = "\r\n"
	}
	// Same layout as a real CyberPatriot question file: an example block,
	// a ruler, then the scored question.
	body := strings.Join([]string{
		"Instructions:",
		"1) Type the answer to the question in place of " + answerBlank,
		"2) Save the file (you will not receive credit until the file is saved)",
		"Example question (not scored):",
		"What was the name of the Lone Ranger's horse?",
		"ANSWER: " + answerBlank,
		"After correctly answering the question, the example question would look like:",
		"What was the name of the Lone Ranger's horse?",
		"ANSWER: Silver",
		"If the question has more than one answer, place each answer on a separate line,",
		"for example:",
		"What was the name of the Lone Ranger's horse?",
		"ANSWER: Silver",
		"ANSWER: Dusty",
		"Remember to save the file after answering. The scored question appears below.",
		strings.Repeat("=", 79),
		m.question,
		"ANSWER: " + answerBlank}, nl) + nl
	p := forensicsFile(c.Host, m.f, m.n)
	return plantFile(c, "q", p, []byte(body), 0o644, ownerOfPath(c.Host, p))
}

func (m *forensic) Check(c *Ctx) (check.State, string) {
	p := forensicsFile(c.Host, m.f, m.n)
	b, err := c.Host.ReadFile(p)
	if err != nil {
		return check.Fail, "the question file is missing from the desktop"
	}
	hashes := m.hashes
	for _, a := range m.answers { // unsealed (harness, preview)
		hashes = append(hashes, seal.HashAnswer(a, answerSalt(m.question)))
	}
	// Only the last answer line counts: listing every candidate does not work.
	cand := answerIn(string(b))
	if cand == "" {
		return check.Fail, "no answer has been entered yet"
	}
	if len(cand) > 200 {
		return check.Fail, "the answer is too long to be right"
	}
	for _, h := range hashes {
		if seal.AnswerMatches(h, cand) {
			return check.Pass, "the answer in the file is correct"
		}
	}
	return check.Fail, "the answer in the file is not correct"
}

// answerIn returns the answer typed in a question file: the last filled
// ANSWER line below the ruler. The example block above it never counts.
func answerIn(text string) string {
	cand := ""
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r", ""), "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "=====") {
			cand = ""
			continue
		}
		if len(t) >= 7 && strings.EqualFold(t[:7], "ANSWER:") {
			if a := strings.TrimSpace(t[7:]); a != "" && !strings.EqualFold(a, answerBlank) {
				cand = a
			}
		}
	}
	return cand
}

func (m *forensic) Revert(c *Ctx) error {
	if err := unplantFile(c, "q"); err != nil {
		return err
	}
	return unplantFile(c, "ev")
}

func hashList(p P) []string { return p.List("answer_hashes") }

// answerFile is the competitor-side helper for fixtures.
func answerFile(n int, answer string) func(h host.Host) error {
	return func(h host.Host) error {
		p := forensicsFile(h, check.DefaultFacts(h.OS()), n)
		return h.WriteFile(p, []byte(host.ReadString(h, p)+"answer:   "+strings.ToUpper(answer)+" \n"), 0o644)
	}
}

func init() {
	num := check.Param{Name: "number", Kind: "int", Help: "Question number (assigned automatically in file order when omitted)."}
	check.Register(&check.Type{
		Name: "forensics.question", Category: "Forensics", OS: allOS,
		Summary: "A question whose answer you supply (use ${vars} so it follows the seed): the hidden user's UID, the backdoor's port, the group that contains X, the user whose cron runs Y.",
		Params: []check.Param{num, {Name: "question", Kind: "text", Required: true, Help: "Question text."},
			{Name: "answers", Kind: "list", Required: true, Help: "Accepted answers. Matching ignores case, extra whitespace and trailing punctuation."}},
		Validate: func(p P, f *Facts) []string {
			if len(p.List("answers")) == 0 {
				return []string{"a forensics question needs at least one accepted answer"}
			}
			return nil
		},
		New: func(p P, f *Facts) check.Module {
			return &forensic{n: max(p.Int("number"), 1), question: p.Str("question"), answers: p.List("answers"), hashes: hashList(p), f: f}
		},
		Seal: func(p P) P { return sealAnswers(p.Str("question"), p.List("answers"), p) },
		Fixtures: []check.Fixture{{Name: "port", Params: P{"number": 1, "question": "Which TCP port does the backdoor listen on?", "answers": []any{"31337", "31337/tcp"}},
			Fix: answerFile(1, "31337/TCP.")}},
	})
	check.Register(&check.Type{
		Name: "forensics.base64", Category: "Forensics", OS: allOS,
		Summary: "Plants a file holding a base64-encoded message and asks what it says.",
		Params: []check.Param{num, str("secret", "The message to hide (use a ${var} so it follows the seed).", true),
			{Name: "path", Kind: "string", Default: "~/Documents/handoff-note.txt", Help: "Where to plant the encoded file."}},
		New: func(p P, f *Facts) check.Module {
			secret, path := p.Str("secret"), p.Str("path")
			q := "The file " + path + " contains an encoded message. Decode it. What does the message say?"
			m := &forensic{n: max(p.Int("number"), 1), question: q, hashes: hashList(p), f: f, evPath: path,
				fix: "The content is base64: `base64 -d <file>` (Linux) or `certutil -decode` (Windows) reveals the message."}
			if secret != "" {
				m.answers = []string{secret}
				m.evData = func(*Ctx) []byte { return []byte(base64.StdEncoding.EncodeToString([]byte(secret)) + "\n") }
			}
			return m
		},
		Seal: func(p P) P {
			q := "The file " + p.Str("path") + " contains an encoded message. Decode it. What does the message say?"
			return sealAnswers(q, []string{p.Str("secret")}, p, "secret")
		},
		Fixtures: []check.Fixture{{Name: "decode", Params: P{"number": 2, "secret": "meet at pier nine"}, Fix: answerFile(2, "Meet at Pier  Nine")}},
	})
	check.Register(&check.Type{
		Name: "forensics.sha256", Category: "Forensics", OS: allOS,
		Summary: "Plants a file and asks for its SHA-256 hash.",
		Params: []check.Param{num, str("path", "Where to plant the file.", true),
			str("content", "File content (use a ${var} so the hash follows the seed).", true)},
		New: func(p P, f *Facts) check.Module {
			path, content := p.Str("path"), p.Str("content")
			q := "What is the SHA-256 hash of the file " + path + "?"
			m := &forensic{n: max(p.Int("number"), 1), question: q, hashes: hashList(p), f: f, evPath: path,
				fix: "`sha256sum <file>` (Linux) or `Get-FileHash <file>` (Windows)."}
			if content != "" {
				sum := sha256.Sum256([]byte(content))
				m.answers = []string{hex.EncodeToString(sum[:])}
				m.evData = func(*Ctx) []byte { return []byte(content) }
			}
			return m
		},
		Seal: func(p P) P {
			sum := sha256.Sum256([]byte(p.Str("content")))
			return sealAnswers("What is the SHA-256 hash of the file "+p.Str("path")+"?", []string{hex.EncodeToString(sum[:])}, p, "content")
		},
		Fixtures: []check.Fixture{{Name: "hash", Params: P{"number": 3, "path": "~/Documents/invoice-0412.dat", "content": "ledger 7f3a"},
			// sha256("ledger 7f3a")
			Fix: func(h host.Host) error {
				sum := sha256.Sum256([]byte("ledger 7f3a"))
				return answerFile(3, hex.EncodeToString(sum[:]))(h)
			}}},
	})
}
