// Package wallpaper is a native module:
//  the system wallpaper is set by the platform's own API (Android's WallpaperManager);
//  Windows uses its own implementation in the app instead.
package wallpaper

// SystemWallpaper sets the device's wallpaper.
//
//mygo:native
type SystemWallpaper interface {
	// SetWallpaper applies the image at path as the system wallpaper.
	// mode is the app's scaling mode;
	// "scroll" keeps the image's full width so the launcher pans it while the home screen scrolls.
	SetWallpaper(path string, mode string) error
	// CropAndSetWallpaper opens the system's own crop-and-set UI for the image at path,
	// where the user chooses the region to show.
	CropAndSetWallpaper(path string) error
}
