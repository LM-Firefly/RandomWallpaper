# AGENTS.md

RandomWallpaper: a Windows tray app that fetches and applies wallpapers. Native
Go + [MyGo](https://github.com/egoist/mygo) UI (GPU-rendered, no WebView2, no
cgo). One `main` package at the repo root plus one native module under
`modules/wallpaper/`.

## Build & verify

```powershell
./build.ps1    # go build -trimpath -ldflags "-s -w -H windowsgui" -o bin\RandomWallpaper.exe .
./install.ps1  # build then launch
```

- No test files exist. Verification is `go build ./...` + `go vet ./...`.
  `go vet` reports two known `possible misuse of unsafe.Pointer` warnings in
  `wallpaper.go` (COM vtable calls) — pre-existing, do not chase.
- Debug hook, no GUI needed: `bin\RandomWallpaper.exe --set-wallpaper <path>`
  applies one image through the real wallpaper path and exits with debug logs.
- Android builds with `mygo build -platform android` (see CI for SDK/NDK pins).

## Version strings live in three places

- `main.go` `const version` — **CI greps this** to name the portable zip.
- `mygo.json` `"version"` — MyGo/Android manifest.
- `adapters.go` `const ua` — HTTP User-Agent.

Update all three together when bumping the version.

## Platform build-tag split

`*_windows.go` / `*_other.go` (plus `wallpaper_android.go`) each implement the
same surface: `SetWallpaperAll`, `SetWallpaperForMonitor`, `MonitorCount`,
`SetPosition`, plus lockscreen, autostart, and hidden-`powershell` helpers.
Windows drives `IDesktopWallpaper` COM via syscall in `wallpaper.go`; Android
goes through the native module; other platforms are stubs. Keep the four
functions in sync across the three files when changing the wallpaper API.

`wallpaper.go`'s header documents two COM traps that must stay worked around:
a NULL monitorID hits `RPC_X_NULL_REF_POINTER` on the out-of-proc server (set
each monitor by device path), and UTF-16 buffers passed as `uintptr` need
`runtime.KeepAlive` across the call or the GC reclaims them mid-call.

## Native module `modules/wallpaper/`

MyGo native module — read `modules/wallpaper/AGENTS.md` before touching it.

- `wallpaper.go` is the contract (interfaces, `//mygo:native` markers).
- `wallpaper_native.go` and `kotlin/**/Wallpaper.mygo.kt` are **generated** by
  `mygo generate` / `mygo dev` — never edit them.
- Only the Kotlin implementation exists (Android `WallpaperManager`).
  Windows sets the wallpaper in the app itself, not through this module.
- `mygo native check` validates the module without opening the app.

## UI & async

- MyGo `ui` package: immediate-mode-style `a.view(c *ui.Context)` in `ui.go`.
- Background work (fetch, update check) must marshal results back with
  `a.win.Update(func(){ ... })` before touching UI state.
- Closing the window hides to the tray; quitting only happens via the tray
  menu (which sets `a.quitting` so the close is allowed through).
- Page scrolling: the single page `ui.Scroll` floats under the glass bars and
  is bound to `a.page` with `TrackScroll`. `dragScroll`/`dragPan` pan it by
  pressed-pointer drags (touchpad tap-drag), gated to non-Android — Android's
  Scroll already pans by finger. A drag ending over a history image must not
  open the preview: `dragPan` returns whether `DragEnded` fired and the click
  is skipped then (`dragRec` click suppression only exists for `Draggable`,
  not `Dragged`).
- History lays cards in a plain `ui.Grid` inside the page scroll — never a
  nested scroll container, or it would swallow the finger's drags.
- Glass: bars and cards use `glassPane` (Regular, Clarity lets wallpaper color
  read through large cards); the source editor dialog uses `glassModal` (a
  heavier Regular frost for form legibility) on a `ui.DialogBase` panel —
  `ui.Modal`'s panel is theme-solid; controls on cards use `glass.Clear`
  materials (`glassCtl`/`glassField`, primary tinted by the accent) — Regular's
  tone floor made small controls look solid. `glassRequest` is the exception:
  it sits on the raw wallpaper, so it stays Regular to keep its theme-colored
  label readable over any picture (Clear left the dark-mode white label on a
  bright backdrop).

## Settings & storage

- Single JSON `{"state":{general,sources,history}}`:
  `%APPDATA%\firefly.randomwallpaper\random-wallpaper.json`, or portable mode
  when a `data` folder exists next to the exe. Wallpaper cache similarly under
  `...\wallpapers\` in either root.
- JSON field names in `model.go` are kebab-case and must stay compatible with
  older store files — do not rename them casually.

## i18n

`i18n.go` uses `tr(key)` with inline `zh` / `de` maps keyed by the English
string (locales en / zh-CN / de, auto-detected via `osLang()`). Any new UI
string needs entries in both maps or it silently falls back to English.

## CI / release

`.github/workflows/windows-release.yml` builds the exe and a portable zip on
every push; `workflow_dispatch` with a `tag` publishes a release, and a blank
tag refreshes the rolling `prerelease`. The Android job (Java 17, SDK 35,
NDK 27.2) builds APK/AAB via `mygo build -platform android` and attaches them
to the same tag.

## Small gotchas

- `icon_windows_amd64.syso` is a prebuilt Windows resource linked into the exe
  (icon/manifest) — not a stale build artifact. `assets/icon.png` is embedded
  separately via `go:embed` for the tray/window icon.
- Autostart registers the exe with a `--minimized` flag; the window starts
  hidden only when that flag is present and the `start-minimized` setting is
  on, so a manual double-click always shows the window.
- The backdrop's wallpaper path comes from the shell's record
  (`Explorer\Wallpapers\BackgroundHistoryPath0`) first; `SPI_GETDESKWALLPAPER`
  can lag behind (a stale `TranscodedWallpaper`). The backdrop bitmap cache is
  keyed by file identity (path, size, mtime), since the file at a wallpaper
  path can change in place (slideshows rewrite `TranscodedWallpaper`).
