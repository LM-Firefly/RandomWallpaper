# Build and launch the native MyGo executable (portable; no installer / WebView2).
$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
try {
    & "$PSScriptRoot/build.ps1"
    $exe = Join-Path $PSScriptRoot 'bin\RandomWallpaper.exe'
    if (-not (Test-Path $exe)) { throw "Executable not found: $exe" }
    Write-Host "Launching: $exe" -ForegroundColor Green
    Start-Process -FilePath $exe
} finally {
    Pop-Location
}
