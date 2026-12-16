// Package wallpaper is a native module:
//  the system wallpaper is set by the platform's own API (Android's WallpaperManager);
//  Windows uses its own implementation in the app instead.
package wallpaper

// SystemWallpaper sets the device's wallpaper.
//
//mygo:native
type SystemWallpaper interface {
	// SetWallpaper applies the image at path as the system wallpaper.
	SetWallpaper(path string) error
	// SetWallpaperVisible applies the image at path as the system wallpaper,
	// showing the region left, top, right, bottom (fractions of the image, 0..1).
	SetWallpaperVisible(path string, left float64, top float64, right float64, bottom float64) error
}
