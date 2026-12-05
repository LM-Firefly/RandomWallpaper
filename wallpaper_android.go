//go:build android

package main

import (
	wallmod "github.com/LM-Firefly/RandomWallpaper/modules/wallpaper"
)

// Android sets the wallpaper through the wallpaper native module
// (WallpaperManager in Kotlin).
func SetWallpaperAll(path string) error {
	w, err := wallmod.NewSystemWallpaper()
	if err != nil {
		logError("wallpaper", "android module: %v", err)
		return err
	}
	return w.SetWallpaper(path)
}

func MonitorCount() (int, error) { return 1, nil }

func SetWallpaperForMonitor(index int, path string) error { return SetWallpaperAll(path) }

// Android's WallpaperManager has no per-image scaling mode here; the system
// crops/centers the bitmap itself.
func SetPosition(mode string) error { return nil }
