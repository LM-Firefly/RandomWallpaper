//go:build !windows

package main

// Lock-screen sync is Windows-only here.
func setLockScreen(path string) error { return nil }
