//go:build windows

package main

import (
	"os"

	"golang.org/x/sys/windows/registry"
)

func setAutostart(enable bool) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if enable {
		exe, _ := os.Executable()
		return k.SetStringValue("RandomWallpaper", `"`+exe+`" --minimized`)
	}
	return k.DeleteValue("RandomWallpaper")
}
