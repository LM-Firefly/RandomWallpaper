//go:build android

package main

import (
	wallmod "github.com/LM-Firefly/RandomWallpaper/modules/wallpaper"
)

// Android sets the wallpaper through the wallpaper native module (WallpaperManager in Kotlin).
func SetWallpaperAll(path, mode string) error {
	w, err := wallmod.NewSystemWallpaper()
	if err != nil {
		logError("wallpaper", "android module: %v", err)
		return err
	}
	return w.SetWallpaper(path, mode)
}

func MonitorCount() (int, error) { return 1, nil }

func SetWallpaperForMonitor(index int, path, mode string) error { return SetWallpaperAll(path, mode) }

// Android's WallpaperManager has no per-image scaling mode here; the system crops/centers the bitmap itself,
// except for "scroll" which is applied when the wallpaper is set.
func SetPosition(mode string) error { return nil }

// CanScrollWallpaper reports that Android can hand the launcher a wallpaper wider than the screen,
// which pans while the home screen scrolls.
func CanScrollWallpaper() bool { return true }

// CanCropWallpaper reports that Android has its own crop-and-set UI.
func CanCropWallpaper() bool { return true }

// CropAndSetWallpaper opens Android's crop-and-set UI for the image.
func CropAndSetWallpaper(path string) error {
	w, err := wallmod.NewSystemWallpaper()
	if err != nil {
		logError("wallpaper", "android module: %v", err)
		return err
	}
	return w.CropAndSetWallpaper(path)
}

// systemWallpaperPath is not exposed by the native module;
// callers fall back to the last wallpaper the app itself applied.
func systemWallpaperPath() string { return "" }
