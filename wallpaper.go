//go:build windows

package main

// IDesktopWallpaper COM via syscall (no cgo).
//
// Two traps this file works around:
//   - IDesktopWallpaper is an out-of-proc COM server: a NULL monitorID ("all monitors") hits RPC_X_NULL_REF_POINTER in the proxy stub,
//     so every monitor is set by its own device path.
//   - UTF-16 buffers passed as uintptr must be kept alive across the call (runtime.KeepAlive), or the GC can reclaim them mid-call and crash.
//
// The interface pointer stays typed (*comIface), never a uintptr turned back into a pointer: that conversion is
// what vet flags as a possible misuse of unsafe.Pointer, and the typed pointer also keeps the vtable alive.

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	ole32                = windows.NewLazySystemDLL("ole32.dll")
	procCoInitializeEx   = ole32.NewProc("CoInitializeEx")
	procCoCreateInstance = ole32.NewProc("CoCreateInstance")
	procCoTaskMemFree    = ole32.NewProc("CoTaskMemFree")
	user32               = windows.NewLazySystemDLL("user32.dll")
	procSystemParameters = user32.NewProc("SystemParametersInfoW")
)

// spiSetWallpaper is the reliable fallback (SPI_SETDESKWALLPAPER).
func spiSetWallpaper(path string) error {
	w := windows.StringToUTF16(path)
	r, _, err := procSystemParameters.Call(20, 0, uintptr(unsafe.Pointer(&w[0])), 3)
	runtime.KeepAlive(w)
	if r == 0 {
		return fmt.Errorf("SystemParametersInfo: %v", err)
	}
	return nil
}

// systemWallpaperPath is the wallpaper file the desktop currently shows, or "" when it cannot be read (e.g. a solid colour).
// The shell's own record comes first, since SPI_GETDESKWALLPAPER can lag behind: it still pointed at a stale
// TranscodedWallpaper while the desktop already showed the picture the app had set.
func systemWallpaperPath() string {
	if p := shellWallpaperPath(); p != "" {
		return p
	}
	buf := make([]uint16, 4096)
	r, _, _ := procSystemParameters.Call(0x73, uintptr(len(buf)), uintptr(unsafe.Pointer(&buf[0])), 0)
	runtime.KeepAlive(buf)
	if r == 0 {
		return ""
	}
	return windows.UTF16ToString(buf)
}

// shellWallpaperPath is BackgroundHistoryPath0, which the Windows 11 shell writes for every wallpaper it applies, whether set here or elsewhere.
func shellWallpaperPath() string {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Explorer\Wallpapers`, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	p, _, err := k.GetStringValue("BackgroundHistoryPath0")
	if err != nil || p == "" {
		return ""
	}
	if st, err := os.Stat(p); err != nil || st.IsDir() {
		return ""
	}
	return p
}

type guid struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

// comIface is a COM interface pointer: the first word points at its vtable,
// whose first three slots are IUnknown's. The array's size is only a bound.
type comIface struct {
	vtbl *[16]uintptr
}

var (
	clsidDesktopWallpaper = guid{0xC2CF3110, 0x460E, 0x4FC1, [8]byte{0xB9, 0xD0, 0x8A, 0x1C, 0x0C, 0x9C, 0xC4, 0xBD}}
	iidDesktopWallpaper   = guid{0xB92B56A9, 0x8B55, 0x4E14, [8]byte{0x9A, 0x89, 0x01, 0x99, 0xBB, 0xB6, 0xF9, 0x3B}}
)

// IDesktopWallpaper vtable slots; IUnknown occupies 0-2.
const (
	vtRelease                   = 2
	vtSetWallpaper              = 3
	vtGetMonitorDevicePathAt    = 5
	vtGetMonitorDevicePathCount = 6
	vtSetPosition               = 10
)

func comInit() {
	procCoInitializeEx.Call(0, 2) // COINIT_APARTMENTTHREADED; ignore RPC_E_CHANGED_MODE
}

func newWallpaper() (*comIface, error) {
	var iface *comIface
	hr, _, _ := procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidDesktopWallpaper)), 0, 4, // CLSCTX_LOCAL_SERVER
		uintptr(unsafe.Pointer(&iidDesktopWallpaper)), uintptr(unsafe.Pointer(&iface)),
	)
	if hr != 0 || iface == nil {
		return nil, fmt.Errorf("CoCreateInstance(IDesktopWallpaper) hr=0x%X", hr)
	}
	return iface, nil
}

func comCall(iface *comIface, index int, args ...uintptr) uintptr {
	fn := iface.vtbl[index]
	all := append([]uintptr{uintptr(unsafe.Pointer(iface))}, args...)
	r, _, _ := syscall.SyscallN(fn, all...)
	return r
}

// setOne sets the wallpaper on one monitor by its device path.
func setOne(iface *comIface, monitorID uintptr, wide *uint16) uintptr {
	hr := comCall(iface, vtSetWallpaper, monitorID, uintptr(unsafe.Pointer(wide)))
	runtime.KeepAlive(wide)
	return hr
}

func SetWallpaperAll(path, mode string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	comInit()
	logDebug("wallpaper", "comInit done")
	iface, err := newWallpaper()
	if err != nil {
		logWarn("wallpaper", "COM create failed (%v), falling back to SPI", err)
		return spiSetWallpaper(path)
	}
	logDebug("wallpaper", "COM created")
	defer comCall(iface, vtRelease) // Release
	wide := windows.StringToUTF16(path)
	logDebug("wallpaper", "wide len=%d", len(wide))
	var count uint32
	logDebug("wallpaper", "calling GetMonitorDevicePathCount")
	hr := comCall(iface, vtGetMonitorDevicePathCount, uintptr(unsafe.Pointer(&count))) // GetMonitorDevicePathCount
	logDebug("wallpaper", "monitor count hr=0x%X count=%d", hr, count)
	if hr != 0 || count == 0 {
		logWarn("wallpaper", "COM monitor count hr=0x%X, falling back to SPI", hr)
		return spiSetWallpaper(path)
	}
	for i := uint32(0); i < count; i++ {
		var monitorID uintptr
		if hr := comCall(iface, vtGetMonitorDevicePathAt, uintptr(i), uintptr(unsafe.Pointer(&monitorID))); hr != 0 {
			logWarn("wallpaper", "COM GetMonitorDevicePathAt hr=0x%X, falling back to SPI", hr)
			return spiSetWallpaper(path)
		}
		hr := setOne(iface, monitorID, &wide[0])
		logDebug("wallpaper", "monitor %d set hr=0x%X", i, hr)
		procCoTaskMemFree.Call(monitorID)
		if hr != 0 {
			logWarn("wallpaper", "COM SetWallpaper hr=0x%X, falling back to SPI", hr)
			return spiSetWallpaper(path)
		}
	}
	runtime.KeepAlive(wide)
	return nil
}

func MonitorCount() (int, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	comInit()
	iface, err := newWallpaper()
	if err != nil {
		return 0, err
	}
	defer comCall(iface, vtRelease) // Release
	var count uint32
	hr := comCall(iface, vtGetMonitorDevicePathCount, uintptr(unsafe.Pointer(&count))) // GetMonitorDevicePathCount
	if hr != 0 {
		return 0, fmt.Errorf("GetMonitorDevicePathCount hr=0x%X", hr)
	}
	return int(count), nil
}

func SetWallpaperForMonitor(index int, path, mode string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	comInit()
	iface, err := newWallpaper()
	if err != nil {
		return err
	}
	defer comCall(iface, vtRelease) // Release
	var monitorID uintptr
	hr := comCall(iface, vtGetMonitorDevicePathAt, uintptr(index), uintptr(unsafe.Pointer(&monitorID))) // GetMonitorDevicePathAt
	if hr != 0 {
		return fmt.Errorf("GetMonitorDevicePathAt hr=0x%X", hr)
	}
	defer procCoTaskMemFree.Call(monitorID)
	wide := windows.StringToUTF16(path)
	if hr := setOne(iface, monitorID, &wide[0]); hr != 0 {
		return fmt.Errorf("SetWallpaper hr=0x%X", hr)
	}
	return nil
}

func SetPosition(mode string) error {
	pos := map[string]uintptr{"center": 0, "tile": 1, "stretch": 2, "fit": 3, "fill": 4, "span": 5}[mode]
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	comInit()
	iface, err := newWallpaper()
	if err != nil {
		return err
	}
	defer comCall(iface, vtRelease)                        // Release
	if hr := comCall(iface, vtSetPosition, pos); hr != 0 { // SetPosition
		return fmt.Errorf("SetPosition hr=0x%X", hr)
	}
	return nil
}

// CanCropWallpaper reports that Windows has no crop UI of its own: the desktop's scaling modes cover it.
func CanCropWallpaper() bool { return false }

func CropAndSetWallpaper(path string, left, top, right, bottom float64) error {
	return errors.ErrUnsupported
}
