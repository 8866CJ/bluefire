//go:build !windows

package main

// runService is only meaningful on Windows; elsewhere systemd runs "run".
func runService(run func()) { run() }
