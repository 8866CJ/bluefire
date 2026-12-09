//go:build windows

package engine

import (
	"os"
	"path/filepath"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"bluefire/internal/host"
)

func init() { windowsToast = launchToast }

// launchToast starts powershell hidden in the active console session as the
// logged-on user (WTSQueryUserToken + CreateProcessAsUser; the engine is
// SYSTEM). It never waits on the user; a watchdog kills the child after 60 s.
// Only the real Windows host launches anything, never a fake.
func launchToast(h host.Host, script string) bool {
	if _, ok := h.(*host.Windows); !ok {
		return false
	}
	sid := windows.WTSGetActiveConsoleSessionId()
	if sid == 0xFFFFFFFF {
		return false
	}
	var tok windows.Token
	if windows.WTSQueryUserToken(sid, &tok) != nil {
		return false // nobody logged on (or Server Core): caller falls back
	}
	defer tok.Close()
	var env *uint16
	flags := uint32(windows.CREATE_NO_WINDOW)
	if windows.CreateEnvironmentBlock(&env, tok, false) == nil {
		defer windows.DestroyEnvironmentBlock(env)
		flags |= windows.CREATE_UNICODE_ENVIRONMENT
	} else {
		env = nil
	}
	ps := filepath.Join(os.Getenv("SystemRoot"), `System32\WindowsPowerShell\v1.0\powershell.exe`)
	cmd, err := windows.UTF16PtrFromString(`"` + ps + `" -NoProfile -NonInteractive -WindowStyle Hidden -ExecutionPolicy Bypass -EncodedCommand ` + encodedCommand(script))
	if err != nil {
		return false
	}
	desk, _ := windows.UTF16PtrFromString(`winsta0\default`)
	si := windows.StartupInfo{Desktop: desk}
	si.Cb = uint32(unsafe.Sizeof(si))
	var pi windows.ProcessInformation
	if windows.CreateProcessAsUser(tok, nil, cmd, nil, nil, false, flags, env, nil, &si, &pi) != nil {
		return false
	}
	windows.CloseHandle(pi.Thread)
	go func() {
		if ev, _ := windows.WaitForSingleObject(pi.Process, uint32(60*time.Second/time.Millisecond)); ev == uint32(windows.WAIT_TIMEOUT) {
			windows.TerminateProcess(pi.Process, 1)
		}
		windows.CloseHandle(pi.Process)
	}()
	return true
}
