package invariants

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bluefire/internal/build"
	"bluefire/internal/engine"
	"bluefire/internal/scenario"
)

// BF-E7. The control page only obeys the page itself: a form posted from another site open in the competitor's browser
// must not score, set a team, or open the coach's debug view. The report must not carry answers.

func debugImage(t *testing.T) (*built, *engine.Engine) {
	t.Helper()
	res := load(t, filepath.Join("..", "..", "scenarios", "ubuntu2204-easy.yaml"), 1)
	h := stock(res)
	p := enginePaths(h.OS())
	out, err := build.Apply(res, h, build.Options{EngineBin: []byte("\x7fELF fake engine"), Paths: p, KeepTools: true, DebugPass: "coach-secret"})
	if err != nil {
		t.Fatal(err)
	}
	b := &built{Res: res, H: h, Out: out, Paths: p}
	e, _ := engineFor(t, b)
	e.Tick()
	return b, e
}

func post(h http.Handler, path, origin string, form url.Values) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestControlPageRefusesOtherSites(t *testing.T) {
	_, e := debugImage(t)
	h := e.Handler(make(chan struct{}, 1))
	self := "http://127.0.0.1:" + itoa(e.Port())
	before := e.Last().Seq
	for _, bad := range []string{"http://evil.example", "http://127.0.0.1:1", "https://127.0.0.1:" + itoa(e.Port()), "null", "http://localhost.evil.example"} {
		for _, path := range []string{"/score", "/team", "/start"} {
			if w := post(h, path, bad, url.Values{"team": {"99-9999"}}); w.Code != http.StatusMethodNotAllowed && w.Code != http.StatusNotFound {
				t.Errorf("POST %s from %q: status %d, want the request refused", path, bad, w.Code)
			}
		}
		if w := post(h, "/debug", bad, url.Values{"pass": {"coach-secret"}}); strings.Contains(w.Body.String(), "Gained") || w.Code == http.StatusOK && strings.Contains(w.Body.String(), "debug-only") {
			t.Errorf("the debug view opened for a request from %q", bad)
		}
	}
	if e.Last().Seq != before {
		t.Error("a refused request still ran a scoring pass")
	}
	if w := post(h, "/score", self, nil); w.Code != http.StatusSeeOther {
		t.Errorf("the page's own Score now button: status %d, want a redirect", w.Code)
	}
	if w := post(h, "/score", "", nil); w.Code != http.StatusSeeOther {
		t.Errorf("a request with no Origin (the engine's own tools): status %d", w.Code)
	}
	r := httptest.NewRequest(http.MethodGet, "/score", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET /score: status %d, want 405 (scoring must not be triggered by a link or an image)", w.Code)
	}
}

func TestDebugViewNeedsThePassphraseAndLocksOut(t *testing.T) {
	_, e := debugImage(t)
	h := e.Handler(make(chan struct{}, 1))
	self := "http://127.0.0.1:" + itoa(e.Port())
	if !e.DebugAllowed("coach-secret") || e.DebugAllowed("") || e.DebugAllowed("coach") || e.DebugAllowed("coach-secret-2") {
		t.Fatal("DebugAllowed accepts a wrong or empty passphrase")
	}
	// observation (tests/FINDINGS.md, F-DBG-NORMALIZE): the passphrase is compared like a forensics answer
	t.Logf("case and trailing blanks ignored: %v %v", e.DebugAllowed("COACH-SECRET"), e.DebugAllowed("coach-secret ."))
	if w := post(h, "/debug", self, url.Values{"pass": {"nope"}}); strings.Contains(w.Body.String(), "Evidence") {
		t.Error("a wrong passphrase showed the debug view")
	}
	ok := post(h, "/debug", self, url.Values{"pass": {"coach-secret"}})
	if ok.Code != http.StatusOK || len(ok.Body.String()) < 500 {
		t.Errorf("the right passphrase did not open the debug view: %d, %d bytes", ok.Code, ok.Body.Len())
	}
	for i := 0; i < 5; i++ {
		post(h, "/debug", self, url.Values{"pass": {"wrong"}})
	}
	if w := post(h, "/debug", self, url.Values{"pass": {"coach-secret"}}); w.Code != http.StatusTooManyRequests {
		t.Errorf("after five wrong guesses even the right passphrase is accepted (status %d): no lock-out", w.Code)
	}
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

// The live report and its JSON must not reveal an answer, the check ids or the injected values.
func TestReportNeverRevealsAnswers(t *testing.T) {
	b, e := debugImage(t)
	h := e.Handler(make(chan struct{}, 1))
	var secrets []string
	for _, c := range b.Res.Checks {
		m, _ := scenario.Module(&c, &b.Res.Facts)
		d := m.Describe()
		secrets = append(secrets, d.Answers...)
		if strings.HasPrefix(c.Type, "user.") || c.Type == "file.prohibited" {
			if v, ok := c.Params["user"].(string); ok && len(v) > 4 {
				secrets = append(secrets, v)
			}
		}
	}
	if len(secrets) == 0 {
		t.Skip("no secrets to look for")
	}
	for _, path := range []string{"/", "/api/report", "/start", "/api/round"} {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		body := strings.ToLower(w.Body.String())
		for _, s := range secrets {
			if strings.Contains(body, strings.ToLower(s)) {
				t.Errorf("GET %s contains %q", path, s)
			}
		}
	}
	_ = os.Getenv
}
