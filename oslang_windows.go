//go:build windows

package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

func osLang() string {
	k32 := windows.NewLazySystemDLL("kernel32.dll")
	p := k32.NewProc("GetUserDefaultLocaleName")
	buf := make([]uint16, 85)
	r, _, _ := p.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if r == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:r-1])
}
