# AGENTS.md

RandomWallpaper: a tray app on Windows and a phone app on Android that fetch and apply wallpapers. Native Go + [MyGo](https://github.com/egoist/mygo) UI (GPU-rendered, no WebView2, no cgo).
One `main` package at the repo root plus four native modules under `modules/wallpaper/`, `modules/autostart/`, `modules/alarm/` and `modules/documents/`.

## Build & verify

```powershell
./build.ps1    # go build -trimpath -ldflags "-s -w -H windowsgui" -o bin\RandomWallpaper.exe .
./install.ps1  # build then launch
```

- No test files exist. Verification is `go build ./...` + `go vet ./...` (both clean).
- Debug hook, no GUI needed: `bin\RandomWallpaper.exe --set-wallpaper <path>` applies one image through the real wallpaper path and exits with debug logs.
- Android builds with `mygo build -platform android` (see CI for SDK/NDK pins).

## Version strings live in three places

- `main.go` `const version` — **CI greps this** to name the portable zip.
- `mygo.json` `"version"` — MyGo/Android manifest.
- `adapters.go` `const ua` — HTTP User-Agent.

Update all three together when bumping the version.

## Platform build-tag split

`*_windows.go` / `*_other.go` (plus `wallpaper_android.go` and `autostart_android.go`) each implement the same surface:
  `SetWallpaperAll`, `SetWallpaperForMonitor`, `MonitorCount`, `SetPosition`, `CanCropWallpaper`/`CropAndSetWallpaper`, `systemWallpaperPath`, plus lockscreen, autostart, and hidden-`powershell` helpers.
  Windows drives `IDesktopWallpaper` COM via syscall in `wallpaper.go`; Android goes through the native module; other platforms are stubs. Keep these in sync across the platform files when changing the wallpaper API.

`wallpaper.go`'s header documents two COM traps that must stay worked around:
  a NULL monitorID hits `RPC_X_NULL_REF_POINTER` on the out-of-proc server (set each monitor by device path), and UTF-16 buffers passed as `uintptr` need `runtime.KeepAlive` across the call or the GC reclaims them mid-call.

Android crops in the app, not in the system UI: the history card's Crop opens the preview dialog with `previewState.Crop`, whose screen-shaped viewport frames the range the launcher will show; confirming passes the normalized rect to `CropAndSetWallpaper` → `setBitmap(bitmap, visibleRect)`, its short side widened by two units of the screen ratio (9:16 → 11:16, 9:20 → 11:20) so a launcher that scrolls the wallpaper can reveal the sides. The system cropper (HyperOS) previewed no range and the applied crop differed, so it and its image-provider ContentProvider were removed.
  No `scroll` scaling mode exists: `setBitmap`'s plain path already declares the whole image visible (a null hint means the full rect), so the old scroll branch changed nothing, and whether a launcher pans the wallpaper is its own choice — `desiredMinimumWidth` reports launcher zoom hints, not scrolling (HyperOS and Pixel never pan). An old stored `scroll` falls back to `fill` when the scaling row is built.

## Native modules

Four MyGo native modules — read their AGENTS.md before touching one.

- `modules/wallpaper/`: `wallpaper.go` is the contract (interfaces, `//mygo:native` markers). Only the Kotlin implementation exists (Android `WallpaperManager`). Windows sets the wallpaper in the app itself, not through this module.
- `modules/autostart/`: `autostart.go` is the contract; the Kotlin side stores the choice in SharedPreferences, and its `BootReceiver` starts a `specialUse` foreground service that launches the app after boot (see its AGENTS.md for the BAL/overlay rules).
- `modules/alarm/`: `alarm.go` is the contract; the Kotlin side sets an `AlarmManager` allow-while-idle wakeup (no permission needed), whose receiver re-arms it, records the trigger and starts the Go host headless, so a fetch runs on time even in Doze.
- `modules/documents/`: `documents.go` is the contract; the Kotlin side is a `DocumentsProvider` (declared in its manifest, gated by MANAGE_DOCUMENTS) that shows the app's files (log, settings) and cache (wallpapers) as one root with two folders in the system file manager.
- `*_native.go` and `kotlin/**/*.mygo.kt` are **generated** by `mygo dev` / `mygo build` / `mygo native check` — never edit them.
- `mygo native check <module dir>` validates a module without opening the app.
- A module's Kotlin package derives from the module directory's import path in `go.mod` (`github.com/lmfirefly/randomwallpaper/modules/autostart` → `com.github.lmfirefly.randomwallpaper.modules.autostart`): regenerating writes the generated Kotlin at the new package path and rewrites the `Kotlin:` FQN in `*_native.go`. The `kotlin/build.gradle.kts` namespace was set from it at scaffold time and is not rewritten — edit it (and delete the old generated file) by hand when the module path changes.

## UI & async

- MyGo 1.0 `ui` package, retained mode: `a.view()` in `ui.go` runs once and state lives in `*ui.Signal` fields on `app`; `Set`/`Update` re-run what reads them. Rebuilds go through `ui.Dynamic`/`DynamicOn`/`Show`/`For`, not re-invoked view methods.
- Signals: a `ui.Effect` must not write back a signal it reads (the reactive drain panics with "effects keep waking each other" after 10k reruns); use `ui.Watch(compute, apply)`, whose apply runs untracked and may write. Goroutines never read signals; they hand results to `a.win.Update`.
- Background work (fetch, update check) must marshal results back with `a.win.Update(func(){ ... })` before touching signals or UI state.
- Auto fetch has three drivers. The in-process timer (30 s tick in `main()`) runs only while the process lives; Android's system-scheduled work covers the rest (`scheduler_android.go`, MyGo's `background` plugin — WorkManager): `background.Handle("fetch", …)` registers before `App.Run` because the system may start the process headless for a run (`main` runs as ever; `WhenReady` still fires), and `syncBackgroundFetch` mirrors the settings into one periodic task at launch and on settings changes — cancelled while AutoFetch is off, period floored at 15 minutes, and the system may still run it later under Doze. WorkManager's work is deferred to save power, so `syncAlarm` also sets an allow-while-idle `AlarmManager` wakeup (`modules/alarm`, Kotlin, which needs no permission for it): it is allowed in Doze, its receiver re-arms the next one and starts the app headless, and `consumeAlarmTrigger` — read in `WhenReady` and by the 30 s tick — turns the trigger into a fetch. All drivers fetch through the shared single flight `startFetch`/`finishFetch`, so a scheduled run that starts while a fetch is already in flight skips rather than fetching twice. The system-started handler honors its context across the `win.Update` handshakes, so a run the system stops ends instead of holding the work's clock; it returns an error (never a silent success) when it cannot fetch, so the system retries. `scheduler_other.go` stubs these functions for the desktop timer.
- Closing the window hides to the tray; quitting only happens via the tray menu (which sets `a.quitting` so the close is allowed through).
- Theme: `applyThemeEffect` is a Watch on the font settings that `SetThemes`s copies of `ui.LightTheme()`/`ui.DarkTheme()` so the window keeps following the system's light/dark appearance — `SetTheme` would pin it, and an Effect that reads `c.Theme()` and writes it back self-wakes.
- Safe area (Android): the engine root pads the view by the system insets and paints its own theme background there, so anything laid out at the view's edge stops short of the bars (white strips). The wallpaper backdrop is a full-window absolute box offset by the negated `c.SafeArea()` edges, and the two glass bars extend the same way (`Top(-safe.Top)` / `Bottom(-safe.Bottom)`, padding grown by the inset) so their content stays put — `ui/mobile.BottomBar`'s idiom.
- Pages: `mobile.PageView(a.tab, 3, build)` pages the three tabs by whole-page swipe/throw, a neighbor page peeking in; the engine's drag-axis arbitration routes horizontal finger drags to the pager and vertical ones to the page's scroll. Each page is its own `ScrollView` with `TrackScroll(a.pages[i])`, so each tab keeps its scroll position.
  `dragScroll`/`panStart`/`panMove` pan the pressed tab's page (`panState()` — the pager commits the tab only when the drag lets go) by pressed-pointer drags (touchpad tap-drag), gated to non-Android — Android's Scroll already pans by finger.
  The pan consumes no click on its own, so the history image's `OnClick` skips opening the preview when `dragged()` (|panDy| > 3px); keep that guard.
- History lays cards in a plain `ui.Box` with `style.Columns` inside the page scroll — never a nested scroll container, or it would swallow the finger's drags.
- Platform-gated settings (`runtime.GOOS`): on Android the startup card shows only "Start on boot", the wallpaper card hides the per-monitor, lock-screen and PowerShell post-apply rows, and the history card hides "Open Save Folder" and the save-for-later folder row (the app cannot open its private storage on Android; the system file manager shows it through the documents module); a history card's "Save" then goes through `mygo.Dialog.SaveCopy` (SAF save-as, the user picks the destination per image) instead of copying into a fixed folder — Windows features Android lacks. The Auto-Fetching card adds two hint lines under the interval (the system task's 15-minute floor, and battery deferral).
- Dialogs: `Dialog`/`DialogFor` apply `dialogStyle`, which caps the panel at `MaxWidth(560)`; the preview panel overrides it with `MaxWidth(Percent(100))` because its viewport follows the window — without the override the image overflows the panel on large windows.
- Glass: bars and cards use `glassPane` (Regular, Clarity lets wallpaper color read through large cards); so does the preview/crop dialog's panel, clearing its look's background and outline so the material's lit rim is the panel's only edge; the source editor dialog uses `glassModal` (a heavier Regular frost for form legibility) on a `ui.DialogFor` panel that clears `dialogStyle`'s solid background so the frost paints;
  controls on cards use `glass.Clear` materials (`glassCtl`/`glassField`, primary tinted by the accent) — Regular's tone floor made small controls look solid. `glassRequest` is the exception: it sits on the raw wallpaper, so it stays Regular to keep its theme-colored label readable over any picture (Clear left the dark-mode white label on a bright backdrop).
  Switches use `glassSwitch`, not `ui.Switch`: the framework paints a solid track in its Draw, over any material, so it is rebuilt from `SwitchBase` with a Clear-glass pill and a translucent wash (gray off, accent while on) under the sliding knob.
- Glass elements clear the style's border (`style.BorderWidth(0)`): a material paints where the background would and the border over it, so a theme `BorderColor` would ring the material's own lit rim. Buttons, inputs and the editor dialog panel carry borders in their styles and clear them; the look-less select trigger/popup have none.

## Settings & storage

- Single JSON `{"state":{general,sources,history}}`: `%APPDATA%\firefly.randomwallpaper\random-wallpaper.json`, or portable mode when a `data` folder exists next to the exe. Wallpaper cache lives under `wallpapers/` in `%LOCALAPPDATA%\firefly.randomwallpaper\`, or in the portable `data` folder.
- JSON tags in `model.go` mix kebab-case (general settings) with camelCase (sources, history) and must stay compatible with older store files — do not rename them casually.

## i18n

`i18n.go` uses `tr(key)` with inline `zh` / `de` maps keyed by the English string (locales en / zh-CN / de, auto-detected via `osLang()`: the display locale from `GetUserDefaultLocaleName` on Windows, `mygo.App.PreferredLanguages()` on Android — nothing sets LANG in an app's environment there — and LANG/LC_ALL/LC_MESSAGES elsewhere). Any new UI string needs entries in both maps or it silently falls back to English.

## CI / release

`.github/workflows/windows-release.yml` builds the exe and a portable zip on every push; `workflow_dispatch` with a `tag` publishes a release, and a blank tag refreshes the rolling `prerelease`. The Android job (Java 17, SDK 35, NDK 27.2) builds APK/AAB via `mygo build -platform android` and attaches them to the same tag.

- Android package: `android.identifier` in `mygo.json` (`com.github.lmfirefly.randomwallpaper`); the top-level identifier stays `firefly.randomwallpaper`.
- Release signing: `android.keystore` points at `.github/workflows/RandomWallpaper.keystore` (alias `randomwallpaper`). The keystore is committed to the repo so a clean checkout can always sign (kept binary by `.gitattributes`); CI reads the `MYGO_ANDROID_KEYSTORE_PASSWORD` / `MYGO_ANDROID_KEY_PASSWORD` secrets, the env vars mygo reads. A local release build needs those two env vars set too.

## Small gotchas

- The Android launcher icon is `icon` (legacy, `assets/icon.png`) plus `android.adaptiveIcon` (`assets/icon-adaptive.png` — a 108dp foreground layer with the emblem inside its 72dp safe zone — on a white background) in `mygo.json`; Windows ignores both, using `icon_windows_amd64.syso` and the embedded `assets/icon.png`.
- `icon_windows_amd64.syso` is a prebuilt Windows resource linked into the exe (icon/manifest) — not a stale build artifact. `assets/icon.png` is embedded separately via `go:embed` for the tray/window icon.
- Autostart registers the exe with a `--minimized` flag; the window starts hidden only when that flag is present and the `start-minimized` setting is on, so a manual double-click always shows the window. On Android the "Start on boot" switch stores the choice in the autostart module's SharedPreferences; its BOOT_COMPLETED receiver starts a `specialUse` foreground service, which launches the app with `ActivityOptions` BAL opt-in — background activity launch needs the "Display over other apps" (SYSTEM_ALERT_WINDOW) permission on Android 10+, so enabling the switch opens that settings page when the permission is missing.
- The backdrop's wallpaper path comes from the shell's record (`Explorer\Wallpapers\BackgroundHistoryPath0`) first; `SPI_GETDESKWALLPAPER` can lag behind (a stale `TranscodedWallpaper`). The backdrop bitmap cache is keyed by file identity (path, size, mtime), since the file at a wallpaper path can change in place (slideshows rewrite `TranscodedWallpaper`).
- Bitmaps decode through mygo's `ui.DecodeBitmapScaled` → `image.Decode`, so supported formats come from decoder imports: `ui.go` blank-imports `golang.org/x/image/webp` for the sources' `.webp` files — drop it and every webp logs "image: unknown format".
