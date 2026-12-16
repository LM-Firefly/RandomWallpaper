//go:build android

package main

import (
	auto "github.com/lmfirefly/randomwallpaper/modules/autostart"
)

// Android records the choice for the module's BOOT_COMPLETED receiver, which starts the app at boot.
func setAutostart(enable bool) error {
	a, err := auto.NewAutoStart()
	if err != nil {
		logError("autostart", "android module: %v", err)
		return err
	}
	return a.SetEnabled(enable)
}
