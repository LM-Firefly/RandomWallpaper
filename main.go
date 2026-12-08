package main

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

//go:embed assets/icon.png
var iconPNG []byte

const version = "0.3.1"

type app struct {
	state        PersistedState
	tab          int
	status       string
	fetching     bool
	checking     bool
	confirmClear bool
	editorOpen   bool
	editing      *SourceMeta
	newType      SourceType
	thumbs       map[string]*ui.Bitmap
	loading      map[string]bool
	bgKey        string
	bgWant       string
	bgBad        string
	bgBm         *ui.Bitmap
	previewOpen  bool
	previewPath  string
	previewZoom  float32
	previewOff   ui.Point
	quitting     bool
	fonts        map[string]bool
	page         ui.ScrollState
	updateMsg    string
	releaseURL   string
	win          *mygo.Window
	tray         *mygo.Tray
	lastFetch    time.Time
	saveSig      string
}

func atoi(s string) int {
	n := 0
	fmt.Sscanf(s, "%d", &n)
	return n
}
func joinStrings(s []string, sep string) string { return strings.Join(s, sep) }
func splitTrim(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func pickFolder() (string, error) {
	res, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Directory: true})
	if err != nil || len(res) == 0 {
		return "", err
	}
	return res[0], nil
}

func openPath(p string) { _ = mygo.Shell.OpenExternal(p) }

func (a *app) maybeSave() {
	sig := fmt.Sprintf("%v|%v", a.state.General, a.state.Sources)
	if sig != a.saveSig {
		a.saveSig = sig
		_ = saveState(a.state)
	}
}

func (a *app) clearHistory() {
	for _, e := range a.state.History {
		_ = os.Remove(e.Path)
	}
	a.state.History = nil
	a.thumbs = map[string]*ui.Bitmap{}
	_ = saveState(a.state)
	logInfo("history", "cleared")
	a.status = tr("History cleared.")
}

func (a *app) spawnFetch() {
	if a.fetching {
		return
	}
	a.fetching = true
	a.status = tr("Fetching…")
	go func() {
		entries, err := a.fetchAll()
		a.win.Update(func() {
			a.fetching = false
			if err != nil {
				logError("fetch", "%v", err)
				a.status = tr("Failed") + ": " + err.Error()
				return
			}
			a.state.History = append(entries, a.state.History...)
			max := a.state.General.HistoryLength
			if max < 2 {
				max = 2
			}
			for len(a.state.History) > max {
				old := a.state.History[len(a.state.History)-1]
				a.state.History = a.state.History[:len(a.state.History)-1]
				_ = os.Remove(old.Path)
				delete(a.thumbs, old.Path)
			}
			_ = saveState(a.state)
			a.status = tr("Idle")
		})
	}()
}

func (a *app) fetchAll() ([]HistoryEntry, error) {
	logInfo("fetch", "start")
	var enabled []SourceMeta
	for _, s := range a.state.Sources {
		if s.Enabled {
			enabled = append(enabled, s)
		}
	}
	if len(enabled) == 0 {
		logWarn("fetch", "no enabled sources")
		return nil, fmt.Errorf("no enabled sources")
	}
	monitors := 1
	if a.state.General.MultipleDisplays {
		if n, err := MonitorCount(); err == nil && n > 0 {
			monitors = n
		}
	}
	buckets := map[int]int{}
	for i := 0; i < monitors; i++ {
		buckets[i%len(enabled)]++
	}
	var fetched []HistoryEntry
	for idx, count := range buckets {
		entries, err := requestSources(enabled[idx], count)
		if err != nil {
			if len(entries) == 0 {
				logError("fetch", "source %s: %v", enabled[idx].Type.Label(), err)
				return nil, err
			}
			logWarn("fetch", "source %s partial (%d of %d): %v", enabled[idx].Type.Label(), len(entries), count, err)
		}
		for _, e := range entries {
			data, err := download(e.Source.ImageDownloadURL)
			if err != nil {
				logError("fetch", "download %s: %v", e.Source.ImageDownloadURL, err)
				continue
			}
			if err := os.WriteFile(e.Path, data, 0o644); err != nil {
				logError("fetch", "write %s: %v", e.Path, err)
				continue
			}
			fetched = append(fetched, e)
		}
	}
	if len(fetched) == 0 {
		logWarn("fetch", "no wallpapers downloaded")
		return nil, fmt.Errorf("no wallpapers downloaded")
	}
	if a.state.General.MultipleDisplays && len(fetched) >= monitors {
		for i := 0; i < monitors; i++ {
			_ = SetWallpaperForMonitor(i, fetched[i].Path, a.state.General.ScalingMode)
		}
	} else {
		if err := SetWallpaperAll(fetched[0].Path, a.state.General.ScalingMode); err != nil {
			logError("wallpaper", "set: %v", err)
			return nil, err
		}
	}
	logInfo("fetch", "applied %d wallpaper(s)", len(fetched))
	_ = SetPosition(a.state.General.ScalingMode)
	if a.state.General.SyncLockScreen {
		_ = setLockScreen(fetched[0].Path)
	}
	if cmd := strings.TrimSpace(a.state.General.GeneralPostCommand); cmd != "" {
		runPostCommand(cmd)
	}
	return fetched, nil
}

// download fetches an image, retrying once for flaky links/timeouts.
func download(url string) ([]byte, error) {
	var last error
	for attempt := 1; attempt <= 2; attempt++ {
		data, err := httpGet(url, nil)
		if err == nil {
			return data, nil
		}
		last = err
		logWarn("fetch", "download attempt %d failed: %v", attempt, err)
	}
	return nil, last
}

func (a *app) spawnUpdateCheck() {
	if a.checking {
		return
	}
	a.checking = true
	a.updateMsg = tr("Checking…")
	go func() {
		res, err := checkUpdate()
		a.win.Update(func() {
			a.checking = false
			if err != nil {
				a.updateMsg = tr("Update check failed") + ": " + err.Error()
				return
			}
			a.releaseURL = res.ReleaseURL
			if res.UpToDate {
				if res.LatestVersion == "" {
					a.updateMsg = tr("Up to date")
				} else {
					a.updateMsg = fmt.Sprintf("%s (v%s)", tr("Up to date"), res.LatestVersion)
				}
			} else {
				pre := ""
				if res.Prerelease {
					pre = " (" + tr("Prerelease") + ")"
				}
				a.updateMsg = fmt.Sprintf("%s v%s%s", tr("New version available"), res.LatestVersion, pre)
			}
		})
	}()
}

func (a *app) setupTray() {
	t, err := mygo.NewTray(mygo.TrayOptions{ID: "main"})
	if err != nil {
		logWarn("tray", "create: %v", err)
		return
	}
	a.tray = t
	_ = t.SetIcon(iconPNG, false)
	t.SetToolTip("Random Wallpaper")
	m := mygo.NewMenu([]*mygo.MenuItem{
		{ID: "request", Label: tr("Request New Wallpaper"), Click: func(*mygo.MenuItem, *mygo.Window) { a.win.Update(a.spawnFetch) }},
		{ID: "folder", Label: tr("Open Save Folder"), Click: func(*mygo.MenuItem, *mygo.Window) { openPath(cacheDir()) }},
		{ID: "settings", Label: tr("Settings"), Click: func(*mygo.MenuItem, *mygo.Window) { a.win.Show(); a.win.Focus() }},
		{ID: "quit", Label: tr("Quit"), Click: func(*mygo.MenuItem, *mygo.Window) {
			a.quitting = true
			mygo.App.Quit()
		}},
	})
	t.SetMenu(m)
	t.OnClick(func() { a.win.Show(); a.win.Focus() })
	// The notification area can refuse the icon once while explorer starts up,
	// and only tells a running icon when explorer restarts: ask where the icon is a few times,
	// which adds it again if it was refused.
	go func() {
		for range 5 {
			time.Sleep(2 * time.Second)
			t.Bounds()
		}
	}()
}

func main() {
	// Debug hook: apply one image through the wallpaper path and exit,
	// exercising the same code the app uses (no visible change when the path is the current wallpaper).
	if len(os.Args) == 3 && os.Args[1] == "--set-wallpaper" {
		setLogLevel(lvlDebug)
		logInfo("test", "begin %s", os.Args[2])
		err := SetWallpaperAll(os.Args[2], "fill")
		if err == nil {
			logInfo("test", "SetWallpaperAll ok")
		} else {
			logError("test", "SetWallpaperAll: %v", err)
		}
		return
	}
	a := &app{state: loadState(), thumbs: map[string]*ui.Bitmap{}, loading: map[string]bool{}, fonts: map[string]bool{}, status: tr("Idle"), lastFetch: time.Now()}
	setLocale(a.state.General.Language)
	setLogLevel(a.state.General.LogLevel)
	logInfo("app", "started version=%s portable=%v", version, portableDataDir() != "")
	// --minimized is what autostart registers: hiding on launch comes from the start-minimized setting then,
	// so a double-click always shows the window, even with the setting on.
	minimized := false
	for _, arg := range os.Args[1:] {
		if arg == "--minimized" {
			minimized = true
		}
	}
	mygo.App.WhenReady(func() {
		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title: "Random Wallpaper", Width: 900, Height: 700, MinWidth: 720, MinHeight: 560,
			Content: ui.View(a.view),
		})
		a.setupTray()
		if err := a.win.SetIcon(iconPNG); err != nil {
			logWarn("window", "set icon: %v", err)
		}
		// Close hides to the tray instead of quitting; Quit is in the tray menu,
		// which sets quitting so the close is allowed through.
		a.win.OnClose(func(e *mygo.CloseEvent) {
			if a.quitting {
				return
			}
			e.PreventDefault()
			a.win.Hide()
		})
		if minimized && a.state.General.StartMinimized {
			a.win.Hide()
		}
		if a.state.General.FetchOnStartup {
			a.spawnFetch()
		}
		go func() {
			for {
				time.Sleep(30 * time.Second)
				a.win.Update(func() {
					g := a.state.General
					if !g.AutoFetch || a.fetching {
						return
					}
					interval := time.Duration(max(1, g.Hours*60+g.Minutes)) * time.Minute
					if time.Since(a.lastFetch) >= interval {
						a.lastFetch = time.Now()
						a.spawnFetch()
					}
				})
			}
		}()
	})
	if err := mygo.App.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

var _ = filepath.Join
