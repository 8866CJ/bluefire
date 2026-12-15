//go:build !linux && !windows && !freebsd

package host

// Local is unavailable on this platform; the fake host still works.
func Local() Host {
	panic("bluefire: this platform cannot be a build target (linux, windows and freebsd only)")
}
