# AGENTS.md

RandomWallpaper: a Windows tray app that fetches and applies wallpapers. Native Go + [MyGo](https://github.com/egoist/mygo) UI (GPU-rendered, no WebView2, no cgo).
One `main` package at the repo root plus one native module under `modules/wallpaper/`.

## Build & verify

```powershell
./build.ps1    # go build -trimpath -ldflags "-s -w -H windowsgui" -o bin\RandomWallpaper.exe .
./install.ps1  # build then launch
```

- No test files exist. Verification is `go build ./...` + `go vet ./...`. `go vet` reports two known `possible misuse of unsafe.Pointer` warnings in `wallpaper.go` (COM vtable calls) — pre-existing, do not chase.
- Debug hook, no GUI needed: `bin\RandomWallpaper.exe --set-wallpaper <path>` applies one image through the real wallpaper path and exits with debug logs.
- Android builds with `mygo build -platform android` (see CI for SDK/NDK pins).

## Version strings live in three places

- `main.go` `const version` — **CI greps this** to name the portable zip.
- `mygo.json` `"version"` — MyGo/Android manifest.
- `adapters.go` `const ua` — HTTP User-Agent.

Update all three together when bumping the version.

## Platform build-tag split

`*_windows.go` / `*_other.go` (plus `wallpaper_android.go`) each implement the same surface:
  `SetWallpaperAll`, `SetWallpaperForMonitor`, `MonitorCount`, `SetPosition`, `CanCropWallpaper`/`CropAndSetWallpaper`, `CanScrollWallpaper`, `systemWallpaperPath`, plus lockscreen, autostart, and hidden-`powershell` helpers.
  Windows drives `IDesktopWallpaper` COM via syscall in `wallpaper.go`; Android goes through the native module; other platforms are stubs. Keep these in sync across the platform files when changing the wallpaper API.

`wallpaper.go`'s header documents two COM traps that must stay worked around:
  a NULL monitorID hits `RPC_X_NULL_REF_POINTER` on the out-of-proc server (set each monitor by device path), and UTF-16 buffers passed as `uintptr` need `runtime.KeepAlive` across the call or the GC reclaims them mid-call.

## Native module `modules/wallpaper/`

MyGo native module — read `modules/wallpaper/AGENTS.md` before touching it.

- `wallpaper.go` is the contract (interfaces, `//mygo:native` markers).
- `wallpaper_native.go` and `kotlin/**/Wallpaper.mygo.kt` are **generated** by `mygo dev` / `mygo build` / `mygo native check` — never edit them.
- Only the Kotlin implementation exists (Android `WallpaperManager`). Windows sets the wallpaper in the app itself, not through this module.
- `mygo native check` validates the module without opening the app.

## UI & async

- MyGo 1.0 `ui` package, retained mode: `a.view()` in `ui.go` runs once and state lives in `*ui.Signal` fields on `app`; `Set`/`Update` re-run what reads them. Rebuilds go through `ui.Dynamic`/`DynamicOn`/`Show`/`For`, not re-invoked view methods.
- Signals: a `ui.Effect` must not write back a signal it reads (the reactive drain panics with "effects keep waking each other" after 10k reruns); use `ui.Watch(compute, apply)`, whose apply runs untracked and may write. Goroutines never read signals; they hand results to `a.win.Update`.
- Background work (fetch, update check) must marshal results back with `a.win.Update(func(){ ... })` before touching signals or UI state.
- Closing the window hides to the tray; quitting only happens via the tray menu (which sets `a.quitting` so the close is allowed through).
- Theme: `applyThemeEffect` is a Watch on the font settings that `SetThemes`s copies of `ui.LightTheme()`/`ui.DarkTheme()` so the window keeps following the system's light/dark appearance — `SetTheme` would pin it, and an Effect that reads `c.Theme()` and writes it back self-wakes.
- Page scrolling: the single page `ScrollView` floats under the glass bars and is bound to `a.page` with `TrackScroll`. `dragScroll`/`panStart`/`panMove` pan it by pressed-pointer drags (touchpad tap-drag), gated to non-Android — Android's Scroll already pans by finger.
  The pan consumes no click on its own, so the history image's `OnClick` skips opening the preview when `dragged()` (|panDy| > 3px); keep that guard.
- History lays cards in a plain `ui.Box` with `style.Columns` inside the page scroll — never a nested scroll container, or it would swallow the finger's drags.
- Dialogs: `Dialog`/`DialogFor` apply `dialogStyle`, which caps the panel at `MaxWidth(560)`; the preview panel overrides it with `MaxWidth(Percent(100))` because its viewport follows the window — without the override the image overflows the panel on large windows.
- Glass: bars and cards use `glassPane` (Regular, Clarity lets wallpaper color read through large cards); the source editor dialog uses `glassModal` (a heavier Regular frost for form legibility) on a `ui.DialogFor` panel that clears `dialogStyle`'s solid background so the frost paints;
  controls on cards use `glass.Clear` materials (`glassCtl`/`glassField`, primary tinted by the accent) — Regular's tone floor made small controls look solid. `glassRequest` is the exception: it sits on the raw wallpaper, so it stays Regular to keep its theme-colored label readable over any picture (Clear left the dark-mode white label on a bright backdrop).
- Glass elements clear the style's border (`style.BorderWidth(0)`): a material paints where the background would and the border over it, so a theme `BorderColor` would ring the material's own lit rim. Buttons, inputs and the editor dialog panel carry borders in their styles and clear them; the look-less select trigger/popup have none.

## Settings & storage

- Single JSON `{"state":{general,sources,history}}`: `%APPDATA%\firefly.randomwallpaper\random-wallpaper.json`, or portable mode when a `data` folder exists next to the exe. Wallpaper cache lives under `wallpapers/` in `%LOCALAPPDATA%\firefly.randomwallpaper\`, or in the portable `data` folder.
- JSON tags in `model.go` mix kebab-case (general settings) with camelCase (sources, history) and must stay compatible with older store files — do not rename them casually.

## i18n

`i18n.go` uses `tr(key)` with inline `zh` / `de` maps keyed by the English string (locales en / zh-CN / de, auto-detected via `osLang()`). Any new UI string needs entries in both maps or it silently falls back to English.

## CI / release

`.github/workflows/windows-release.yml` builds the exe and a portable zip on every push; `workflow_dispatch` with a `tag` publishes a release, and a blank tag refreshes the rolling `prerelease`. The Android job (Java 17, SDK 35, NDK 27.2) builds APK/AAB via `mygo build -platform android` and attaches them to the same tag.

## Small gotchas

- `icon_windows_amd64.syso` is a prebuilt Windows resource linked into the exe (icon/manifest) — not a stale build artifact. `assets/icon.png` is embedded separately via `go:embed` for the tray/window icon.
- Autostart registers the exe with a `--minimized` flag; the window starts hidden only when that flag is present and the `start-minimized` setting is on, so a manual double-click always shows the window.
- The backdrop's wallpaper path comes from the shell's record (`Explorer\Wallpapers\BackgroundHistoryPath0`) first; `SPI_GETDESKWALLPAPER` can lag behind (a stale `TranscodedWallpaper`). The backdrop bitmap cache is keyed by file identity (path, size, mtime), since the file at a wallpaper path can change in place (slideshows rewrite `TranscodedWallpaper`).
- Bitmaps decode through mygo's `ui.DecodeBitmapScaled` → `image.Decode`, so supported formats come from decoder imports: `ui.go` blank-imports `golang.org/x/image/webp` for the sources' `.webp` files — drop it and every webp logs "image: unknown format".
