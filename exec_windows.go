//go:build windows

package main

import (
	"os/exec"
	"syscall"
)

// hiddenCmd builds a child process that never flashes a console window
// (CREATE_NO_WINDOW), for the PowerShell helpers behind wallpaper features.
func hiddenCmd(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return cmd
}

// runPostCommand runs the user's PowerShell post-apply command invisibly.
func runPostCommand(command string) {
	err := hiddenCmd("powershell", "-NoProfile", "-NonInteractive", "-Command", command).Start()
	if err != nil {
		logWarn("post", "command: %v", err)
	}
}
