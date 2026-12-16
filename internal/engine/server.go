package engine

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"bluefire/internal/seal"
)

var liveTmpl = template.Must(template.New("l").Parse(`<div style="max-width:860px;margin:0 auto;padding:12px 16px;font:15px system-ui,sans-serif">
<form method="post" action="/score" style="display:inline"><button style="padding:8px 14px;font:inherit;cursor:pointer">Score now</button></form>
{{if ne .Mode "off"}}<form method="post" action="/team" style="display:inline;margin-left:12px"><label>Team ID <input name="team" value="{{.Team}}" maxlength="40" style="padding:7px;font:inherit"></label> <button style="padding:8px 14px;font:inherit;cursor:pointer">Save</button></form>{{end}}
</div>`))

func roundLength(minutes int) string {
	if minutes <= 0 {
		return "round"
	}
	return fmt.Sprintf("%d:%02d", minutes/60, minutes%60)
}

// Serve runs the loopback-only control page: live report, "score now", team ID
// and the passphrase-protected debug view.
func (e *Engine) Serve(kick chan<- struct{}) error {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", e.port()))
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: e.Handler(kick), ReadHeaderTimeout: 5 * time.Second}
	return srv.Serve(ln)
}

// Handler is the control page's HTTP handler.
func (e *Engine) Handler(kick chan<- struct{}) http.Handler {
	mux := http.NewServeMux()
	// Requests that change something must come from this page, not from
	// another site open in the competitor's browser.
	local := func(r *http.Request) bool {
		o := r.Header.Get("Origin")
		return o == "" || o == fmt.Sprintf("http://127.0.0.1:%d", e.port()) || o == fmt.Sprintf("http://localhost:%d", e.port())
	}
	var dbgMu sync.Mutex
	dbgFails, dbgUntil := 0, time.Time{}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		rep := e.Last()
		if rep == nil {
			fmt.Fprint(w, "The first scoring pass is still running; reload in a moment.")
			return
		}
		if rep.Waiting && e.RoundStarted() { // pressed during a pass: the saved report catches up next pass
			c := *rep
			c.Waiting = false
			rep = &c
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		var b strings.Builder
		liveTmpl.Execute(&b, map[string]string{"Team": rep.Team, "Mode": e.TeamMode()})
		fmt.Fprint(w, strings.Replace(rep.HTML(false), "<main>", b.String()+"<main>", 1))
	})
	// start_button images: the logon window shows /start until the round runs.
	mux.HandleFunc("/start", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		bad := false
		if r.Method == http.MethodPost {
			if !local(r) {
				http.Error(w, "POST from this page only", http.StatusMethodNotAllowed)
				return
			}
			if !e.StartRoundAs(r.FormValue("team")) {
				w.WriteHeader(http.StatusBadRequest)
				bad = true
			}
			if !bad {
				select { // score soon, so the report shows the running clock
				case kick <- struct{}{}:
				default:
				}
			}
		}
		page := func(refresh bool, body string) {
			meta := ""
			if refresh {
				meta = `<meta http-equiv="refresh" content="5">`
			}
			fmt.Fprintf(w, `<!DOCTYPE html><html><head><meta charset="utf-8">%s<title>Bluefire</title></head><body style="margin:0;height:100vh;display:grid;place-items:center;background:#0d1424;color:#e8edf8;font:20px system-ui,sans-serif;text-align:center"><div style="max-width:640px;padding:24px">%s</div></body></html>`, meta, body)
		}
		rep := e.Last()
		switch {
		case rep != nil && rep.Ended:
			page(false, fmt.Sprintf(`<h1>The round has ended</h1><p>Your final score is <b>%d</b> points. Changes made now no longer count. See what you missed on the <a style="color:#7aa2ff" href="/review">review page</a>.</p>`, rep.Points+rep.Penalties))
		case e.RoundStarted() && rep != nil && rep.TimeUp:
			page(false, fmt.Sprintf(`<h1>Time is up</h1><p>Your final score is <b>%d</b> points. Changes made now no longer count.</p>`, rep.Points+rep.Penalties))
		case e.RoundStarted():
			page(false, `<h1>The round has started</h1><p>The clock is running. Press <b>Alt+F4</b> to close this window. Your score report is on the desktop.</p>`)
		case e.Last() == nil:
			page(true, `<h1>Preparing your image&hellip;</h1><p>Bluefire is checking the system for the first time. This takes a few minutes; do not use the computer yet. This page changes on its own when it is ready.</p>`)
		default:
			teamBox := ""
			if e.TeamMode() == "required" {
				msg := ""
				if bad {
					msg = `<p style="color:#ff8a80">Enter a valid team ID to start.</p>`
				}
				teamBox = msg + `<p><label>Team ID <input name="team" maxlength="40" style="padding:8px;font:inherit" required autofocus></label></p>`
			}
			page(false, fmt.Sprintf(`<h1>Your image is ready</h1><p>Read the README on the desktop once the round starts. The %s clock starts when you press the button.</p><form method="post">%s<button style="margin-top:16px;padding:18px 42px;font:inherit;font-size:28px;cursor:pointer;border:0;border-radius:10px;background:#1f5eff;color:#fff"%s>Start round</button></form>`, roundLength(e.Bundle.Engine.TimeLimit), teamBox, map[bool]string{true: "", false: " autofocus"}[teamBox != ""]))
		}
	})
	mux.HandleFunc("/api/round", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]bool{"gated": e.Bundle.Engine.StartButton, "ready": e.Last() != nil, "started": e.RoundStarted()})
	})
	mux.HandleFunc("/score", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !local(r) {
			http.Error(w, "POST from this page only", http.StatusMethodNotAllowed)
			return
		}
		e.Tick()
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})
	mux.HandleFunc("/team", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !local(r) {
			http.Error(w, "POST from this page only", http.StatusMethodNotAllowed)
			return
		}
		if e.TeamMode() == "off" {
			http.NotFound(w, r)
			return
		}
		if _, ok := e.ValidTeam(r.FormValue("team")); !ok {
			http.Error(w, "That is not a valid team ID.", http.StatusBadRequest)
			return
		}
		e.SetTeam(r.FormValue("team"))
		e.Tick()
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})
	mux.HandleFunc("/api/report", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(e.Last())
	})
	// Review: the competitor ends the round for good, then sees every check and the answer key.
	// Nothing about the answers is served while the round can still score.
	mux.HandleFunc("/review", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			if !local(r) {
				http.Error(w, "POST from this page only", http.StatusMethodNotAllowed)
				return
			}
			if r.FormValue("confirm") != "end" {
				http.Error(w, "Tick the box to confirm that the round ends for good.", http.StatusBadRequest)
				return
			}
			e.EndRound()
			http.Redirect(w, r, "/review", http.StatusSeeOther)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		rep := e.Last()
		if !e.Ended() || rep == nil {
			score := "your score so far"
			if rep != nil {
				score = fmt.Sprintf("<b>%d</b> points", rep.Points+rep.Penalties)
			}
			what := "every check, whether you got it, how to fix what you missed, and the full answer key (forensics answers included)"
			if !e.HasAnswerKey() {
				what = "every check, whether you got it and how to fix what you missed (this image has no answer key)"
			}
			fmt.Fprintf(w, `<!DOCTYPE html><html><head><meta charset="utf-8"><title>Bluefire review</title></head><body style="font:17px/1.5 system-ui,sans-serif;max-width:680px;margin:48px auto;padding:0 16px">
<h1>End the round and see the answers</h1>
<p>This shows %s.</p>
<p><b>It ends the round for good.</b> Bluefire scores once more, then your score is frozen at that result (now %s). Nothing you change afterwards counts, restarting the machine or the engine does not reopen the round, and the score report tells your coach that the answers were opened.</p>
<form method="post"><p><label><input type="checkbox" name="confirm" value="end" required> I am finished: end the round and show me the answers.</label></p><button style="padding:10px 18px;font:inherit;cursor:pointer">End round and show answers</button> <a href="/" style="margin-left:12px">Back to the score report</a></form>
</body></html>`, what, score)
			return
		}
		bar := `<div style="max-width:860px;margin:0 auto;padding:12px 16px;font:15px system-ui,sans-serif"><b>Review.</b> The round has ended. Below is every check with what the engine saw on this machine. `
		if e.HasAnswerKey() {
			bar += `<a href="/review/key">Open the full answer key</a> (questions, accepted answers, what was planted and how to fix it).`
		}
		bar += `</div>`
		fmt.Fprint(w, strings.Replace(rep.HTML(true), "<main>", bar+"<main>", 1))
	})
	mux.HandleFunc("/review/key", func(w http.ResponseWriter, r *http.Request) {
		key, err := e.AnswerKeyHTML()
		if err != nil {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, key)
	})
	mux.HandleFunc("/debug", func(w http.ResponseWriter, r *http.Request) {
		pass := r.FormValue("pass")
		// One guess at a time, and a lock-out after repeated failures.
		dbgMu.Lock()
		defer dbgMu.Unlock()
		if time.Now().Before(dbgUntil) {
			http.Error(w, "Too many wrong passphrases. Try again in a few minutes.", http.StatusTooManyRequests)
			return
		}
		ok := r.Method == http.MethodPost && local(r) && e.DebugAllowed(pass)
		if r.Method == http.MethodPost && !ok {
			if dbgFails++; dbgFails >= 5 {
				dbgFails, dbgUntil = 0, time.Now().Add(5*time.Minute)
			}
		}
		if !ok {
			time.Sleep(500 * time.Millisecond)
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, `<form method="post" style="font:16px system-ui;margin:40px"><p>Coach debug view. Enter the debug passphrase chosen at build time.</p><input type="password" name="pass" autofocus> <button>Open</button></form>`)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, e.Tick().HTML(true))
	})
	return mux
}

// DebugAllowed reports whether pass is the coach's debug passphrase.
func (e *Engine) DebugAllowed(pass string) bool {
	return e.Bundle.DebugHash != "" && pass != "" && seal.AnswerMatches(e.Bundle.DebugHash, pass)
}
