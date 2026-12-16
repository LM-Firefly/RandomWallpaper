//go:build !windows && !android

package main

import "errors"

// Autostart is Windows' registry feature and Android's boot receiver; other platforms no-op.
func setAutostart(enable bool) error { return errors.ErrUnsupported }
