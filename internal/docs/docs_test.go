package docs_test

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "bluefire/internal/checks"
	"bluefire/internal/docs"
	"bluefire/internal/scenario"
)

var update = flag.Bool("update", false, "rewrite the golden files")

func load(t *testing.T, file string, seed *int64) *scenario.Resolved {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "scenarios", file))
	if err != nil {
		t.Fatal(err)
	}
	res, ds := scenario.Load(file, data, seed)
	if res == nil {
		t.Fatal(ds)
	}
	return res
}

// TestGolden pins the exact README and answer key of every shipped scenario
// at its default seed. Run `go test ./internal/docs -update` after an
// intentional change and review the diff.
//
// The answer keys are pinned by hash only (<id>.key.sha256): the repo is
// public, and a key in it would give away every scenario's answers, blind ones
// included. To read a key, run `bluefire key scenarios/<id>.yaml` or end the
// round on a built image's review page.
func TestGolden(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join("..", "..", "scenarios", "*.yaml"))
	if len(files) < 5 {
		t.Fatalf("expected the shipped scenarios, found %d", len(files))
	}
	for _, f := range files {
		name := strings.TrimSuffix(filepath.Base(f), ".yaml")
		res := load(t, filepath.Base(f), nil)
		for suffix, got := range map[string]string{
			".readme.md": docs.ReadmeMarkdown(res), ".readme.html": docs.ReadmeHTML(res),
			".key.sha256": "md " + sha(docs.AnswerKeyMarkdown(res)) + "\nhtml " + sha(docs.AnswerKeyHTML(res)) + "\n",
		} {
			golden := filepath.Join("testdata", name+suffix)
			if *update {
				os.MkdirAll("testdata", 0o755)
				os.WriteFile(golden, []byte(got), 0o644)
				continue
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatalf("%s missing; run with -update", golden)
			}
			if string(want) != got {
				if strings.HasSuffix(suffix, ".sha256") {
					t.Errorf("the answer key of %s changed; review it with `bluefire key scenarios/%s.yaml`, then run `go test ./internal/docs -update`", name, name)
				} else {
					t.Errorf("%s differs from the generated output; run `go test ./internal/docs -update` and review", golden)
				}
			}
		}
	}
}

func sha(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// TestNoAnswerKeysInRepo keeps plaintext answer keys out of the public repo.
func TestNoAnswerKeysInRepo(t *testing.T) {
	for _, pat := range []string{"*.key.md", "*.key.html"} {
		if m, _ := filepath.Glob(filepath.Join("testdata", pat)); len(m) > 0 {
			t.Errorf("answer keys in testdata (the repo is public): %v; delete them, only <id>.key.sha256 is kept", m)
		}
	}
}

func TestReadmeNeverLeaksAnswers(t *testing.T) {
	for _, f := range []string{"ubuntu2404-medium.yaml", "mint22-ftp-hard.yaml", "debian12-hard.yaml"} {
		for seed := int64(1); seed <= 15; seed++ {
			res := load(t, f, &seed)
			readme := docs.ReadmeMarkdown(res) + docs.ReadmeHTML(res)
			for k, v := range res.Vars {
				if k == "you" || len(v) < 4 || res.Facts.IsAuthorized(v) {
					continue // authorized account names are public by design
				}
				// Variables that the scenario itself puts in a question or task are public.
				public := false
				for _, c := range res.Checks {
					if q, _ := c.Params["question"].(string); strings.Contains(q, v) {
						public = true
					}
				}
				if !public && strings.Contains(readme, v) {
					t.Errorf("%s seed %d: README reveals seeded value %s=%s", f, seed, k, v)
				}
			}
			for _, c := range res.Checks {
				// only distinctive ids: short ones ("tz") occur inside ordinary words
				if len(c.ID) >= 7 && strings.Contains(c.ID, "-") && strings.Contains(readme, c.ID) {
					t.Errorf("%s: README mentions check id %s", f, c.ID)
				}
			}
			key := docs.AnswerKeyMarkdown(res)
			for _, c := range res.Checks {
				if !strings.Contains(key, "`"+c.ID+"`") {
					t.Errorf("%s: answer key lacks check %s", f, c.ID)
				}
			}
		}
	}
}

func TestDifficultyHidesLists(t *testing.T) {
	hard := docs.ReadmeMarkdown(load(t, "mint22-ftp-hard.yaml", nil))
	if strings.Contains(hard, "## Critical services") {
		t.Error("a hard README must not list critical services explicitly")
	}
	if !strings.Contains(hard, "FTP server (vsftpd) must remain operational") || !strings.Contains(hard, "anonymous FTP access must keep working") {
		t.Error("hard README lost a requirement that should be in the prose")
	}
	easy := docs.ReadmeMarkdown(load(t, "ubuntu2204-easy.yaml", nil))
	if !strings.Contains(easy, "## Critical services") || !strings.Contains(easy, "## Authorized security tools") {
		t.Error("an easy README lists services and tools explicitly")
	}
	key := docs.AnswerKeyMarkdown(load(t, "mint22-ftp-hard.yaml", nil))
	if !strings.Contains(key, "INERT TRAINING ARTIFACT") || !strings.Contains(key, "Accepted answers") {
		t.Error("answer key must label inert artifacts and list forensics answers")
	}
}
