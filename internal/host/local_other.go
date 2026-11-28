//go:build !linux && !windows

package host

// Local is unavailable on this platform; the fake host still works.
func Local() Host { panic("bluefire: this platform cannot be a build target (linux and windows only)") }
