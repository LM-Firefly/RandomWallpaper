//go:build windows

package main

import (
	"fmt"
	"strings"
)

// setLockScreen applies the image to the Windows lock screen via the WinRT
// LockScreen API, driven through PowerShell (no cgo / WinRT projection in Go).
func setLockScreen(path string) error {
	escaped := strings.ReplaceAll(path, "'", "''")
	script := "$path = '" + escaped + "'\n" +
		"Add-Type -AssemblyName System.Runtime.WindowsRuntime\n" +
		"$asTask = ([System.WindowsRuntimeSystemExtensions].GetMethods() | Where-Object { $_.Name -eq 'AsTask' -and $_.GetParameters().Count -eq 1 -and $_.GetParameters()[0].ParameterType.Name -eq 'IAsyncOperation`1' })[0]\n" +
		"$asTaskAction = ([System.WindowsRuntimeSystemExtensions].GetMethods() | Where-Object { $_.Name -eq 'AsTask' -and $_.GetParameters().Count -eq 1 -and $_.GetParameters()[0].ParameterType.Name -eq 'IAsyncAction' })[0]\n" +
		"function AwaitOp($op, $rt) { $t = $asTask.MakeGenericMethod($rt); $nt = $t.Invoke($null, @($op)); $nt.Wait(-1) | Out-Null; $nt.Result }\n" +
		"function AwaitAction($a) { $nt = $asTaskAction.Invoke($null, @($a)); $nt.Wait(-1) | Out-Null }\n" +
		"[Windows.Storage.StorageFile,Windows.Storage,ContentType=WindowsRuntime] | Out-Null\n" +
		"[Windows.System.UserProfile.LockScreen,Windows.System.UserProfile,ContentType=WindowsRuntime] | Out-Null\n" +
		"$f = AwaitOp ([Windows.Storage.StorageFile]::GetFileFromPathAsync($path)) ([Windows.Storage.StorageFile])\n" +
		"AwaitAction ([Windows.System.UserProfile.LockScreen]::SetImageFileAsync($f))\n"
	out, err := hiddenCmd("powershell", "-NoProfile", "-NonInteractive", "-Command", script).CombinedOutput()
	if err != nil {
		return fmt.Errorf("lock screen: %v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
