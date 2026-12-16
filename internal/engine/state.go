package engine

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"bluefire/internal/check"
	"bluefire/internal/seal"
)

// Event is one scoring transition, kept with its evidence.
type Event struct {
	Seq      int       `json:"seq"`
	Time     time.Time `json:"time"`
	Elapsed  int64     `json:"elapsed"` // image seconds
	Check    string    `json:"check"`
	Kind     string    `json:"kind"` // gained | lost | penalty | penalty-cleared | ordering | engine-stopped | flag
	Delta    int       `json:"delta"`
	Title    string    `json:"title"`
	Evidence string    `json:"evidence"`
	Hash     string    `json:"hash"` // HMAC chain
}

// Flag is a tamper indicator. Flags are shown to the coach; they never change the score.
type Flag struct {
	Kind   string    `json:"kind"`
	Detail string    `json:"detail"`
	Time   time.Time `json:"time"`
	Count  int       `json:"count"`
}

// Fine is a one-time penalty that is not tied to a check's current state.
type Fine struct {
	Kind   string    `json:"kind"`
	Check  string    `json:"check,omitempty"`
	Points int       `json:"points"` // positive number of points lost
	Detail string    `json:"detail"`
	Time   time.Time `json:"time"`
}

type checkState struct {
	Last       check.State `json:"last"`
	Evidence   string      `json:"evidence"`
	EverPassed bool        `json:"ever_passed"`
	Awarded    int         `json:"awarded"`
}

// State is everything the engine remembers between ticks.
type State struct {
	Started    time.Time              `json:"started"`
	Elapsed    int64                  `json:"elapsed"` // seconds the image has been running, from monotonic time
	LastWall   time.Time              `json:"last_wall"`
	LastBoot   int64                  `json:"last_boot"`   // seconds since boot at the last tick
	LastActive int64                  `json:"last_active"` // same, not counting suspend
	BootID     string                 `json:"boot_id"`
	Seq        int                    `json:"seq"` // heartbeat counter
	Team       string                 `json:"team"`
	Instance   string                 `json:"instance"` // random id of this installed image (scoreboard key)
	Checks     map[string]*checkState `json:"checks"`
	Events     []Event                `json:"events"`
	Flags      []Flag                 `json:"flags"`
	Fines      []Fine                 `json:"fines"`
	History    []Point                `json:"history"` // score over time, for the timeline
	// start_button images: Start round was pressed. Until then the round clock (Elapsed) stands still.
	RoundStarted bool `json:"round_started,omitempty"`
	// time_limit: once Elapsed reaches the limit the score is frozen (see round.go).
	TimeUp      bool      `json:"time_up,omitempty"`
	TimeUpAt    time.Time `json:"time_up_at,omitempty"`
	FrozenFines int       `json:"frozen_fines,omitempty"` // len(Fines) when time ran out
	Warned      []int     `json:"warned,omitempty"`       // minutes-left warnings already sent (30, 5, 0 = time up)
	// The competitor ended the round on the review page to see the answers. Ending freezes the
	// score like time running out, for good (see round.go).
	Ended        bool      `json:"ended,omitempty"`
	EndedAt      time.Time `json:"ended_at,omitempty"`
	EndedElapsed int64     `json:"ended_elapsed,omitempty"` // round time when it was ended
	MAC          string    `json:"mac,omitempty"`
}

// Point is one sample of the score timeline.
type Point struct {
	Elapsed int64 `json:"t"`
	Score   int   `json:"s"`
}

func newState() *State { return &State{Checks: map[string]*checkState{}} }

func (s *State) flag(kind, detail string, now time.Time) {
	for i := range s.Flags {
		if s.Flags[i].Kind == kind {
			s.Flags[i].Count++
			s.Flags[i].Detail, s.Flags[i].Time = detail, now
			return
		}
	}
	s.Flags = append(s.Flags, Flag{kind, detail, now, 1})
}

func (s *State) event(key []byte, e Event) {
	e.Seq = 1
	prev := ""
	if n := len(s.Events); n > 0 {
		e.Seq, prev = s.Events[n-1].Seq+1, s.Events[n-1].Hash
	}
	e.Hash = ""
	j, _ := json.Marshal(e)
	m := hmac.New(sha256.New, key)
	m.Write([]byte(prev))
	m.Write(j)
	e.Hash = hex.EncodeToString(m.Sum(nil))
	s.Events = append(s.Events, e)
	if len(s.Events) > 5000 {
		s.Events = s.Events[len(s.Events)-5000:]
	}
}

// loadState reads the state file. tampered is true when a file exists but
// does not authenticate; the caller then starts from a fresh state and flags
// it. The file is encrypted as well as authenticated: check ids and evidence
// in it would otherwise give answers away.
func loadState(path string, key []byte) (s *State, tampered bool) {
	b, err := os.ReadFile(path)
	for i := 0; i < 3 && err != nil && !os.IsNotExist(err); i++ { // a scanner may hold the file for a moment
		time.Sleep(100 * time.Millisecond)
		b, err = os.ReadFile(path)
	}
	if err != nil {
		return newState(), false
	}
	j, err := seal.Open(key, b)
	s = newState()
	if err != nil || json.Unmarshal(j, s) != nil {
		return newState(), true
	}
	if s.Checks == nil {
		s.Checks = map[string]*checkState{}
	}
	return s, false
}

func (s *State) save(path string, key []byte) error {
	s.MAC = ""
	b, _ := json.Marshal(s)
	os.MkdirAll(filepath.Dir(path), 0o700)
	return writeAtomic(path, seal.Seal(key, b), 0o600)
}
