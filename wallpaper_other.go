//go:build !windows && !android

package main

import "errors"

// Non-Windows platforms: system wallpaper is set by the platform module
// (Android) or unsupported; these stubs keep the app compiling everywhere.
func SetWallpaperAll(path string) error { return errors.ErrUnsupported }
func MonitorCount() (int, error)        { return 1, nil }
func SetWallpaperForMonitor(index int, path string) error {
	return SetWallpaperAll(path)
}
func SetPosition(mode string) error { return nil }
