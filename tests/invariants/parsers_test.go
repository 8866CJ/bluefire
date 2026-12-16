package invariants

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"bluefire/internal/host"
	"bluefire/internal/seal"
)

// BF-P1, BF-P2, BF-P4. Properties of the parsers and the answer normaliser.

func TestNormalizeProperties(t *testing.T) {
	r := rand.New(rand.NewSource(5))
	words := []string{"the", "spare", "key", "is", "under", "mat", "31337", "Pier", "Nine", "svc_relay"}
	pad := []string{"", " ", "  ", "\t", "\r\n"}
	for i := 0; i < 2000; i++ {
		n := 1 + r.Intn(5)
		var w []string
		for j := 0; j < n; j++ {
			w = append(w, words[r.Intn(len(words))])
		}
		plain := strings.Join(w, " ")
		var messy strings.Builder
		messy.WriteString(pad[r.Intn(len(pad))])
		for j, x := range w {
			if j > 0 {
				messy.WriteString(pad[1+r.Intn(len(pad)-1)] + " ")
			}
			if r.Intn(2) == 0 {
				x = strings.ToUpper(x)
			}
			messy.WriteString(x)
		}
		messy.WriteString([]string{"", ".", " .", ";", ",  "}[r.Intn(5)])
		if seal.Normalize(plain) != seal.Normalize(messy.String()) {
			t.Fatalf("%q and %q are the same answer but normalise to %q and %q", plain, messy.String(), seal.Normalize(plain), seal.Normalize(messy.String()))
		}
		if seal.Normalize(seal.Normalize(plain)) != seal.Normalize(plain) {
			t.Fatalf("not idempotent for %q", plain)
		}
		if i%40 == 0 { // PBKDF2 at 60000 rounds is slow: sample
			h := seal.HashAnswer(plain, "abcd")
			if !seal.AnswerMatches(h, messy.String()) {
				t.Fatalf("the hash of %q rejects %q", plain, messy.String())
			}
			if seal.AnswerMatches(h, plain+" extra") || seal.AnswerMatches(h, "") {
				t.Fatalf("hash of %q accepts a different answer", plain)
			}
		}
	}
	for _, bad := range []string{"", "nodollar", "$", "salt$"} {
		if seal.AnswerMatches(bad, "x") {
			t.Errorf("malformed stored hash %q accepts an answer", bad)
		}
	}
}

func TestParseSeceditRoundTrip(t *testing.T) {
	r := rand.New(rand.NewSource(9))
	for i := 0; i < 500; i++ {
		want := map[string]string{}
		var sb strings.Builder
		sb.WriteString("[Unicode]\r\nUnicode=yes\r\n[System Access]\r\n")
		for j := 0; j < 1+r.Intn(12); j++ {
			k := fmt.Sprintf("Key%dName", r.Intn(30))
			v := []string{"0", "14", "-1", `"Guest"`, "*S-1-5-32-544,*S-1-5-32-545", "a b c"}[r.Intn(6)]
			want[strings.ToLower(k)] = strings.Trim(v, `"`)
			sb.WriteString(k + " = " + v + "\r\n")
		}
		got := host.ParseSecedit(sb.String())
		for k, v := range want {
			if got[k] != v {
				t.Fatalf("case %d: %s = %q, want %q\n%s", i, k, got[k], v, sb.String())
			}
		}
		if _, ok := got["[system access]"]; ok {
			t.Fatal("a section header was read as a key")
		}
	}
}

func TestParseAuditpolRoundTrip(t *testing.T) {
	csv := "Machine Name,Policy Target,Subcategory,Subcategory GUID,Inclusion Setting,Exclusion Setting\r\n" +
		"HOST,System,Logon,{0CCE9215},Success and Failure,\r\n" +
		"HOST,System,\"Special Logon\",{0CCE921B},No Auditing,\r\n" +
		"HOST,System,Credential Validation,{0CCE923F},Failure,\r\n"
	got := host.ParseAuditpol(csv)
	for k, v := range map[string]string{"logon": "Success and Failure", "special logon": "No Auditing", "credential validation": "Failure"} {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
	if len(host.ParseAuditpol("")) != 0 {
		t.Error("empty input gave entries")
	}
}

// BF-P1: no input crashes a parser.
func FuzzParsers(f *testing.F) {
	f.Add("[Unicode]\r\nKey = 1\r\n")
	f.Add("a,b,c\n\"unterminated")
	f.Add("\xff\xfe\x00=\x00")
	f.Fuzz(func(t *testing.T, s string) {
		host.ParseSecedit(s)
		host.ParseAuditpol(s)
		seal.Normalize(s)
	})
}
