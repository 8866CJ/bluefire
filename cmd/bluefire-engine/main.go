// Command bluefire-engine is the scoring engine that runs on a built image.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	_ "bluefire/internal/checks"
	"bluefire/internal/engine"
	"bluefire/internal/host"
)

func open() *engine.Engine {
	p := engine.DefaultPaths(runtime.GOOS)
	if self, err := os.Executable(); err == nil && os.Getenv("BLUEFIRE_DEV") != "" {
		p.Engine = self
	}
	h := host.Local()
	// Scoring re-runs every check each interval: a command that hangs (Windows servicing
	// busy, a stuck tool) must not freeze scoring and the control page. Builds keep 20 min.
	if t, ok := h.(interface{ SetCmdTimeout(time.Duration) }); ok {
		t.SetCmdTimeout(90 * time.Second)
	}
	e, err := engine.Open(p, h, engine.SystemClock())
	if err != nil {
		fmt.Fprintln(os.Stderr, "bluefire-engine:", err)
		// a service has no console: leave the reason where a coach can find it
		os.MkdirAll(p.Data, 0o700)
		os.WriteFile(filepath.Join(p.Data, "engine-error.log"), []byte(time.Now().Format(time.RFC3339)+" "+err.Error()+"\n"), 0o600)
		os.Exit(1)
	}
	b := e.Bundle.Engine
	if b.Notifications == nil || *b.Notifications {
		if b.Sounds {
			engine.WriteSounds(p.Dir)
		}
		e.Notify = engine.DesktopNotifier(e.Host, e.Bundle.Facts.You, b.Sounds, p.Dir)
	}
	attachScoreboard(e)
	return e
}

func run() {
	e := open()
	e.WritePlaceholderReport()
	stop, kick := make(chan struct{}), make(chan struct{}, 1)
	go func() {
		if err := e.Serve(kick); err != nil {
			fmt.Fprintln(os.Stderr, "bluefire-engine: control page unavailable:", err)
		}
	}()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() { <-sig; close(stop) }()
	e.Run(stop, kick)
}

func main() {
	cmd := "help"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	switch cmd {
	case "run":
		run()
	case "service":
		runService(run)
	case "once", "now":
		// Prefer the running engine (one writer for the state file); score
		// in-process only when no engine is running.
		e := open()
		var t engine.Totals
		url := fmt.Sprintf("http://127.0.0.1:%d", e.Port())
		if resp, err := http.Post(url+"/score", "text/plain", strings.NewReader("")); err == nil {
			resp.Body.Close()
			if resp, err = http.Get(url + "/api/report"); err == nil {
				var r engine.Report
				json.NewDecoder(resp.Body).Decode(&r)
				resp.Body.Close()
				t = r.Totals
			}
		} else {
			t = e.Tick().Totals
		}
		fmt.Printf("%d points (%d gained, %d penalties), %d of %d issues fixed\n", t.Points+t.Penalties, t.Points, t.Penalties, t.Found, t.Scored)
	case "debug":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: bluefire-engine debug <passphrase>   (prints the coach's debug view as HTML)")
			os.Exit(2)
		}
		e := open()
		if !e.DebugAllowed(os.Args[2]) {
			fmt.Fprintln(os.Stderr, "bluefire-engine: wrong passphrase, or the debug view was not enabled at build time")
			os.Exit(1)
		}
		e.Notify, e.Publish = nil, nil
		fmt.Print(e.Tick().HTML(true))
	default:
		fmt.Println("Bluefire scoring engine\n\n  bluefire-engine run            score on an interval (what the service runs)\n  bluefire-engine once           score now and print the total\n  bluefire-engine debug <pass>   coach's debug view (needs the build-time passphrase)")
	}
}
