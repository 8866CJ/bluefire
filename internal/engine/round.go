package engine

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"bluefire/internal/scenario"
)

// Round mechanics: the time limit (score freeze, warnings) and team ID modes.

// finesNow is the fine list that counts toward the score: after time is up, only those that
// existed at the limit.
func (s *State) finesNow() []Fine {
	if s.TimeUp && s.FrozenFines <= len(s.Fines) {
		return s.Fines[:s.FrozenFines]
	}
	return s.Fines
}

// limitReached reports whether the score is frozen, starting the freeze on the first pass at or
// after the limit. Elapsed is round time (it only runs after Start round on start_button images).
// A pass that finds time already up does not score, so the score can be up to one interval short.
func (e *Engine) limitReached(now time.Time) bool {
	s := e.state
	if t := e.pendingTeam.Swap(nil); t != nil {
		s.Team = *t
	}
	if lim := e.Bundle.Engine.TimeLimit; lim > 0 && !s.TimeUp && s.Elapsed >= int64(lim)*60 {
		s.TimeUp, s.TimeUpAt, s.FrozenFines = true, now, len(s.Fines)
	}
	return s.TimeUp
}

type roundNote struct{ title, body string }

// limitNotes returns the 30-minute, 5-minute and time-up messages that are due. Each is sent once:
// what was sent is kept in State, so a restart does not repeat them.
func (e *Engine) limitNotes(tot Totals) []roundNote {
	s, lim := e.state, e.Bundle.Engine.TimeLimit
	if lim <= 0 {
		return nil
	}
	left := int64(lim)*60 - s.Elapsed
	var due []int // most urgent last
	for _, m := range []int{30, 5} {
		if lim > m && left <= int64(m)*60 && left > 0 && !slices.Contains(s.Warned, m) {
			due = append(due, m)
		}
	}
	if s.TimeUp && !slices.Contains(s.Warned, 0) {
		due = append(due, 0)
	}
	if len(due) == 0 {
		return nil
	}
	// Mark everything crossed as sent but only announce the most urgent one.
	for _, m := range []int{30, 5} {
		if lim > m && left <= int64(m)*60 && !slices.Contains(s.Warned, m) {
			s.Warned = append(s.Warned, m)
		}
	}
	m := due[len(due)-1]
	if m == 0 {
		s.Warned = append(s.Warned, 0)
		return []roundNote{{"Time is up", fmt.Sprintf("Your final score is %d points. Further changes no longer count.", tot.Points+tot.Penalties)}}
	}
	return []roundNote{{fmt.Sprintf("%d minutes left", m), "The round ends when the time runs out."}}
}

// TeamMode is the scenario's team ID mode: off, optional or required.
func (e *Engine) TeamMode() string { return e.Bundle.Engine.TeamMode() }

// ValidTeam trims team and checks it against the team format (required mode only).
func (e *Engine) ValidTeam(team string) (string, bool) {
	team = strings.TrimSpace(team)
	if len(team) > 40 {
		team = team[:40]
	}
	if e.TeamMode() != "required" {
		return team, true
	}
	re, err := regexp.Compile(e.Bundle.Engine.TeamPattern())
	if err != nil { // the scenario validator rejects this; never lock a round out over it
		re = regexp.MustCompile(scenario.DefaultTeamFormat)
	}
	return team, team != "" && re.MatchString(team)
}

// StartRoundAs starts the round, saving team first (it is applied by the next pass, so this
// returns at once like StartRound). It returns false and starts nothing if team mode is
// required and team is not valid.
func (e *Engine) StartRoundAs(team string) bool {
	if e.TeamMode() == "required" {
		t, ok := e.ValidTeam(team)
		if !ok {
			return false
		}
		e.pendingTeam.Store(&t)
	}
	e.StartRound()
	return true
}
