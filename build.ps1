# Build script: produces a native MyGo (Go) release executable. No WebView2.
$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
try {
    Write-Host 'Building native release (Go / MyGo)...' -ForegroundColor Cyan
    go build -trimpath -ldflags "-s -w -H windowsgui" -o bin\RandomWallpaper.exe .
    Write-Host 'Output: bin\RandomWallpaper.exe' -ForegroundColor Green
} finally {
    Pop-Location
}
