package main

import (
	"fmt"

	"bluefire/internal/engine"
	"bluefire/internal/scoreboard"
)

// attachScoreboard wires the optional LAN scoreboard client. Posting happens
// in the background: a slow or absent scoreboard never delays or changes scoring.
func attachScoreboard(e *engine.Engine) {
	sb := e.Bundle.Engine.Scoreboard
	if sb == nil || sb.URL == "" {
		return
	}
	busy := make(chan struct{}, 1)
	e.Publish = func(r *engine.Report) {
		if r.Team == "" {
			r.Board = fmt.Sprintf("not reporting yet: set your team ID at http://127.0.0.1:%d/", r.Port)
			return
		}
		u := scoreboard.Update{Team: r.Team, Instance: r.Instance, Scenario: r.Scenario, Image: r.Image, Seq: r.Seq, Elapsed: r.Elapsed,
			Points: r.Points, Penalties: r.Penalties, Found: r.Found, Scored: r.Scored, Max: r.Max}
		for _, f := range r.Flags {
			u.Flags = append(u.Flags, f.Kind)
		}
		select {
		case busy <- struct{}{}:
		default:
			return // the previous post is still in flight
		}
		go func() {
			defer func() { <-busy }()
			rep, err := scoreboard.Post(sb.URL, sb.RoundKey, u)
			if err != nil {
				e.SetBoard("not connected (your score is still counted on this image)")
				return
			}
			e.SetBoard("connected")
			for _, f := range rep.Flags {
				if f == "snapshot-revert" {
					e.AddFlag(f, "the scoreboard has seen a later state of this image than the one it is in now")
				}
			}
		}()
	}
}
