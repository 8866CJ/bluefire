package engine

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"bluefire/internal/scenario"
	"bluefire/internal/seal"
)

func postReview(h http.Handler, confirm, origin string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/review", strings.NewReader(url.Values{"confirm": {confirm}}.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	h.ServeHTTP(w, r)
	return w
}

func TestEndRoundRevealsAnswersAndFreezes(t *testing.T) {
	b := &seal.Bundle{Checks: []scenario.CheckDef{
		flag("a", 5), flag("b", 3),
		{ID: "svc", Type: "test.keep", Points: -4, Params: map[string]any{"name": "svc"}},
	}}
	b.Review = seal.Seal(seal.ReviewKey([]byte(testSecret)), []byte("<html>THE-ANSWER-KEY</html>"))
	e, h, clk := newEngine(t, b)
	var notes []string
	e.Notify = func(title, body string, gain bool) { notes = append(notes, title) }
	srv := e.Handler(make(chan struct{}, 1))
	e.Tick()
	clk.step(10 * time.Minute)

	// While the round runs nothing about the answers is served.
	if w := get(srv, "/review/key"); w.Code != http.StatusForbidden || strings.Contains(w.Body.String(), "THE-ANSWER-KEY") {
		t.Fatalf("key served before the round ended: %d %q", w.Code, w.Body.String())
	}
	if w := get(srv, "/review"); !strings.Contains(w.Body.String(), "End round and show answers") || strings.Contains(w.Body.String(), "every check</h2>") {
		t.Fatalf("review page before ending: %q", w.Body.String())
	}
	if w := postReview(srv, "", ""); w.Code != http.StatusBadRequest || e.Ended() {
		t.Fatalf("ended without confirmation: %d", w.Code)
	}
	if w := postReview(srv, "end", "http://evil.example"); w.Code != http.StatusMethodNotAllowed || e.Ended() {
		t.Fatalf("ended from another site: %d", w.Code)
	}

	// A fix made just before ending still counts; then the round is over.
	set(h, "a")
	if w := postReview(srv, "end", ""); w.Code != http.StatusSeeOther || !e.Ended() {
		t.Fatalf("end round: %d ended=%v", w.Code, e.Ended())
	}
	r := e.Last()
	if !r.Ended || !r.TimeUp || r.Points != 5 || !strings.Contains(flags(r), "answers-revealed") || r.Elapsed != 600 {
		t.Fatalf("after ending: %+v ended=%v flags=%q elapsed=%d", r.Totals, r.Ended, flags(r), r.Elapsed)
	}
	if strings.Join(notes, "|") != "You gained 5 points!|Round ended" {
		t.Fatalf("notifications: %v", notes)
	}
	if !strings.Contains(r.HTML(false), "The round has ended") {
		t.Fatal("desktop report does not say the round ended")
	}

	// Now the review shows every check and the key.
	if w := get(srv, "/review"); !strings.Contains(w.Body.String(), "Debug: every check") || !strings.Contains(w.Body.String(), "/review/key") {
		t.Fatalf("review page after ending: %q", w.Body.String())
	}
	if w := get(srv, "/review/key"); w.Code != 200 || !strings.Contains(w.Body.String(), "THE-ANSWER-KEY") {
		t.Fatalf("key after ending: %d %q", w.Code, w.Body.String())
	}

	// Fixing or breaking anything afterwards changes nothing, and the clock stays where it ended.
	clk.step(5 * time.Minute)
	set(h, "b")
	h.WriteFile("/broken/svc", nil, 0o644)
	if r = e.Tick(); r.Points != 5 || r.Penalties != 0 || r.Elapsed != 600 {
		t.Fatalf("score moved after the end: %+v elapsed=%d", r.Totals, r.Elapsed)
	}

	// A restart does not reopen the round.
	e2 := New(e.Paths, b, []byte(testSecret), h, clk)
	clk.step(time.Minute)
	if r = e2.Tick(); !r.Ended || r.Points != 5 {
		t.Fatalf("restart reopened the round: %+v ended=%v", r.Totals, r.Ended)
	}
	// Nor does deleting the state file: the anchor remembers, and the deletion is flagged.
	os.Remove(e.Paths.State)
	e3 := New(e.Paths, b, []byte(testSecret), h, clk)
	clk.step(time.Minute)
	if r = e3.Tick(); !r.Ended || !e3.Ended() || r.Points == 8 || !strings.Contains(flags(r), "state-tamper") {
		t.Fatalf("deleted state reopened the round: %+v ended=%v flags=%q", r.Totals, r.Ended, flags(r))
	}
}

func TestReviewWithoutAnswerKey(t *testing.T) {
	b := &seal.Bundle{Checks: []scenario.CheckDef{flag("a", 5)}}
	e, _, _ := newEngine(t, b)
	srv := e.Handler(make(chan struct{}, 1))
	e.Tick()
	if w := get(srv, "/review"); !strings.Contains(w.Body.String(), "has no answer key") {
		t.Fatalf("review page should say there is no key: %q", w.Body.String())
	}
	postReview(srv, "end", "")
	if w := get(srv, "/review/key"); w.Code != http.StatusForbidden {
		t.Fatalf("no key on the image, yet /review/key answered %d", w.Code)
	}
	if w := get(srv, "/review"); !strings.Contains(w.Body.String(), "Debug: every check") || strings.Contains(w.Body.String(), "/review/key") {
		t.Fatalf("review without key: %q", w.Body.String())
	}
}

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	return w
}
