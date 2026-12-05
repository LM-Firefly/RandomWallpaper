//go:build !windows

package main

// The post-apply command is a PowerShell feature of the Windows app.
func runPostCommand(command string) {
	logWarn("post", "post-apply command is Windows-only; skipped")
}
