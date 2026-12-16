//go:build android

package main

import (
	wallmod "github.com/lmfirefly/randomwallpaper/modules/wallpaper"
)

// Android sets the wallpaper through the wallpaper native module (WallpaperManager in Kotlin).
func SetWallpaperAll(path, mode string) error {
	w, err := wallmod.NewSystemWallpaper()
	if err != nil {
		logError("wallpaper", "android module: %v", err)
		return err
	}
	return w.SetWallpaper(path)
}

func MonitorCount() (int, error) { return 1, nil }

func SetWallpaperForMonitor(index int, path, mode string) error { return SetWallpaperAll(path, mode) }

// Android's WallpaperManager has no per-image scaling mode here; the system crops/centers the bitmap itself.
func SetPosition(mode string) error { return nil }

// CanCropWallpaper reports that the app draws its own crop UI: the preview's screen-shaped viewport.
func CanCropWallpaper() bool { return true }

// CropAndSetWallpaper applies the region left, top, right, bottom (fractions of the image) as the
// system wallpaper's visible range: the screen shows the region's center, and a launcher that
// scrolls the wallpaper reveals the rest of it.
func CropAndSetWallpaper(path string, left, top, right, bottom float64) error {
	w, err := wallmod.NewSystemWallpaper()
	if err != nil {
		logError("wallpaper", "android module: %v", err)
		return err
	}
	return w.SetWallpaperVisible(path, left, top, right, bottom)
}

// systemWallpaperPath is not exposed by the native module;
// callers fall back to the last wallpaper the app itself applied.
func systemWallpaperPath() string { return "" }
