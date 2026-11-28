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
<form method="post" action="/team" style="display:inline;margin-left:12px"><label>Team ID <input name="team" value="{{.}}" maxlength="40" style="padding:7px;font:inherit"></label> <button style="padding:8px 14px;font:inherit;cursor:pointer">Save</button></form>
</div>`))

// Serve runs the loopback-only control page: live report, "score now", team ID
// and the passphrase-protected debug view.
func (e *Engine) Serve(kick chan<- struct{}) error {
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
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		var b strings.Builder
		liveTmpl.Execute(&b, rep.Team)
		fmt.Fprint(w, strings.Replace(rep.HTML(false), "<main>", b.String()+"<main>", 1))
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
		e.SetTeam(r.FormValue("team"))
		e.Tick()
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})
	mux.HandleFunc("/api/report", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(e.Last())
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
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", e.port()))
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	return srv.Serve(ln)
}

// DebugAllowed reports whether pass is the coach's debug passphrase.
func (e *Engine) DebugAllowed(pass string) bool {
	return e.Bundle.DebugHash != "" && pass != "" && seal.AnswerMatches(e.Bundle.DebugHash, pass)
}
