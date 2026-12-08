//go:build !windows && !android

package main

import "errors"

// Non-Windows platforms: system wallpaper is set by the platform module (Android) or unsupported;
// these stubs keep the app compiling everywhere.
func SetWallpaperAll(path, mode string) error { return errors.ErrUnsupported }
func MonitorCount() (int, error)              { return 1, nil }
func SetWallpaperForMonitor(index int, path, mode string) error {
	return SetWallpaperAll(path, mode)
}
func SetPosition(mode string) error { return nil }

func CanCropWallpaper() bool { return false }

func CropAndSetWallpaper(path string) error { return errors.ErrUnsupported }

func CanScrollWallpaper() bool { return false }

// systemWallpaperPath is unsupported here; callers fall back to app state.
func systemWallpaperPath() string { return "" }
