//go:build windows

package main

import (
	"os"

	"golang.org/x/sys/windows/svc"
)

type handler struct{ run func() }

func (h handler) Execute(args []string, r <-chan svc.ChangeRequest, s chan<- svc.Status) (bool, uint32) {
	s <- svc.Status{State: svc.StartPending}
	go h.run()
	s <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	for c := range r {
		switch c.Cmd {
		case svc.Interrogate:
			s <- c.CurrentStatus
		case svc.Stop, svc.Shutdown:
			s <- svc.Status{State: svc.StopPending}
			return false, 0
		}
	}
	return false, 0
}

// runService runs the engine under the Windows service control manager.
// When started from a console instead, it just runs in the foreground.
func runService(run func()) {
	if is, err := svc.IsWindowsService(); err != nil || !is {
		run()
		return
	}
	if err := svc.Run("BluefireEngine", handler{run}); err != nil {
		os.Exit(1)
	}
}
