package scoreboard

import (
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestScoreboard(t *testing.T) {
	file := filepath.Join(t.TempDir(), "round.json")
	now := time.Date(2026, 2, 1, 9, 0, 0, 0, time.UTC)
	s := New("correct-horse-key", 120, file)
	s.Now = func() time.Time { return now }
	s.Started = now
	srv := httptest.NewServer(s.Handler())
	defer srv.Close()

	u := Update{Team: "Falcons", Instance: "i1", Scenario: "ubuntu2204-easy", Image: "Front Desk", Seq: 1, Elapsed: 60, Points: 10, Found: 2, Scored: 14, Max: 66}
	if _, err := Post(srv.URL, "correct-horse-key", u); err != nil {
		t.Fatal(err)
	}
	// Wrong key and a forged team are refused.
	if _, err := Post(srv.URL, "wrong-key", u); err == nil || !strings.Contains(err.Error(), "bad signature") {
		t.Fatalf("wrong key accepted: %v", err)
	}
	body, _ := json.Marshal(Update{Team: "Owls", Instance: "x", Points: 66, Max: 66})
	if r := s.Accept(body, "Owls", Sign("correct-horse-key", "Falcons", body), ""); r.OK {
		t.Fatal("signature for another team accepted")
	}
	bad := u
	bad.Points = 999
	if _, err := Post(srv.URL, "correct-horse-key", bad); err == nil {
		t.Fatal("score above the maximum accepted")
	}

	now = now.Add(10 * time.Minute)
	u.Seq, u.Elapsed, u.Points, u.Penalties, u.Found = 11, 660, 40, -5, 9
	Post(srv.URL, "correct-horse-key", u)
	Post(srv.URL, "correct-horse-key", Update{Team: "Owls", Instance: "o1", Image: "Front Desk", Seq: 4, Elapsed: 500, Points: 50, Found: 11, Scored: 14, Max: 66})

	// Snapshot revert: the pass counter goes backwards.
	now = now.Add(5 * time.Minute)
	u.Seq, u.Elapsed, u.Points, u.Penalties = 3, 180, 20, 0
	rep, err := Post(srv.URL, "correct-horse-key", u)
	if err != nil || len(rep.Flags) != 1 || rep.Flags[0] != "snapshot-revert" {
		t.Fatalf("revert not flagged: %v %v", rep, err)
	}

	b := s.Snapshot()
	if len(b.Rows) != 2 || b.Rows[0].Team != "Owls" || b.Rows[0].Rank != 1 || b.Rows[1].Score != 20 || b.Remaining != 105*60 {
		t.Fatalf("board: %+v", b)
	}
	if len(b.Rows[1].Timeline) != 3 {
		t.Fatalf("timeline: %+v", b.Rows[1].Timeline)
	}
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	html := rec.Body.String()
	for _, want := range []string{"Falcons", "Owls", "snapshot-revert", "1:45:00 left", "<polyline"} {
		if !strings.Contains(html, want) {
			t.Errorf("page lacks %q", want)
		}
	}

	// State survives a scoreboard restart; after the round ends scores freeze.
	s2 := New("correct-horse-key", 120, file)
	if len(s2.Entries) != 2 {
		t.Fatal("round not restored from disk")
	}
	now = now.Add(3 * time.Hour)
	if _, err := Post(srv.URL, "correct-horse-key", u); err == nil || !strings.Contains(err.Error(), "round is over") {
		t.Fatalf("update accepted after the round: %v", err)
	}
}
