package engine

import (
	"encoding/json"
	"time"
)

// StatusName is the progress file in Paths.Data (Linux /var/lib/bluefire/status.json, Windows
// C:\ProgramData\Bluefire\status.json). A lab monitor reads it through the hypervisor's guest agent
// (file-read) instead of running a script in the guest. See lab/proxmox/STATUS.md.
const StatusName = "status.json"

// Status is answer-free by construction: a stage name and counts only, never a check ID, description,
// evidence, answer or seed. Its score fields are a subset of what /api/report already serves the competitor.
type Status struct {
	At    string       `json:"at,omitempty"`    // engine only (UTC, RFC 3339): a stale time means the engine stopped
	Stage string       `json:"stage"`           // build: accounts, checks, README, scoring engine, cleanup, failed; engine: scoring
	Done  int          `json:"done,omitempty"`  // build: checks planted so far
	Total int          `json:"total,omitempty"` // build: checks to plant
	Score *StatusScore `json:"score,omitempty"`
}

type StatusScore struct {
	Totals
	Elapsed   int64 `json:"elapsed"`
	TimeLimit int   `json:"time_limit"`
	Seq       int   `json:"seq"`
	Waiting   bool  `json:"waiting,omitempty"`
	TimeUp    bool  `json:"time_up,omitempty"`
	Ended     bool  `json:"ended,omitempty"`
}

// StatusJSON is the status file for this report.
func (r *Report) StatusJSON() []byte {
	b, _ := json.Marshal(Status{At: r.Generated.UTC().Format(time.RFC3339), Stage: "scoring", Score: &StatusScore{Totals: r.Totals, Elapsed: r.Elapsed,
		TimeLimit: r.TimeLimit, Seq: r.Seq, Waiting: r.Waiting, TimeUp: r.TimeUp, Ended: r.Ended}})
	return b
}
