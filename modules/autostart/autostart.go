// Package autostart is a native module: it records whether the app starts when the device boots.
// Android's BOOT_COMPLETED receiver reads the record at boot; Windows uses its own implementation in the app instead.
package autostart

// AutoStart turns starting the app when the device boots on or off.
//
//mygo:native
type AutoStart interface {
	// SetEnabled records whether the app starts when the device boots.
	// The boot receiver runs without the app and cannot reach it, so the record lives on the platform side.
	SetEnabled(enabled bool) error
}
