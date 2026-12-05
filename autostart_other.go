//go:build !windows

package main

import "errors"

// Autostart is a Windows registry feature here; other platforms no-op.
func setAutostart(enable bool) error { return errors.ErrUnsupported }
