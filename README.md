# RandomWallpaper for Windows

Windows port of the [RandomWallpaperGnome3](https://github.com/ifl0w/RandomWallpaperGnome3)
GNOME Shell extension, rebuilt as a **native desktop application in Go** with
[MyGo](https://github.com/egoist/mygo)'s native UI toolkit (GPU-rendered,
Direct3D 11 on Windows). **No WebView2 / browser runtime and no cgo**: a single
Go binary draws the UI and drives the Windows `IDesktopWallpaper` COM API
(with a `SystemParametersInfo` fallback), keeping background memory low.

## Features

* Tray-resident application; settings window can start hidden.
* Adapters: Wallhaven, Reddit, Unsplash, Pexels, Palace Museum (故宫博物院),
  WallHere, Wallhalla, Generic JSON, Static URL, Local Folder.
* Per-monitor wallpapers; scaling modes Fill / Fit / Stretch / Tile / Center / Span.
* Auto-fetch timer; fetch-on-startup option.
* Save-for-later, per-source blocklist, post-apply PowerShell command.
* Virtualized history grid (only visible thumbnails decoded) and source list.
* GitHub release update check (REST API with Atom-feed fallback).
* Portable mode: a `data` folder next to the exe keeps all state local.

## Prerequisites

* Windows 10/11 x64.
* [Go](https://go.dev/dl/) 1.27 or later. No C toolchain, no Node, no WebView2.

## Build & run

```powershell
./build.ps1      # go build -o bin\RandomWallpaper.exe
./install.ps1    # build then launch
```

Or directly:

```powershell
go build -trimpath -ldflags "-s -w -H windowsgui" -o bin\RandomWallpaper.exe .
./bin/RandomWallpaper.exe
```

## Settings storage

Single JSON file (`{"state":{general,sources,history}}`), compatible with earlier versions:

* Normal: `%APPDATA%\firefly.randomwallpaper\random-wallpaper.json`
* Portable (a `data` folder next to the exe): `<exe dir>\data\random-wallpaper.json`

Cached wallpapers: `%LOCALAPPDATA%\firefly.randomwallpaper\wallpapers\`, or
`<exe dir>\data\wallpapers\` in portable mode.

## License

GPL-3.0 — see [LICENSE](LICENSE).
