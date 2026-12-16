package main

import (
	_ "embed"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

//go:embed assets/icon.png
var iconPNG []byte

const version = "0.3.2"

// settingsSignals are the general settings the view edits, as signals; watchSettings copies them into the persisted state.
type settingsSignals struct {
	scaling      *ui.Signal[string]
	multiDisplay *ui.Signal[bool]
	syncLock     *ui.Signal[bool]
	postCommand  *ui.Signal[string]
	histLen      *ui.Signal[int]
	favFolder    *ui.Signal[string]
	autoFetch    *ui.Signal[bool]
	hours        *ui.Signal[int]
	minutes      *ui.Signal[int]
	fetchStartup *ui.Signal[bool]
	startWithWin *ui.Signal[bool]
	startMin     *ui.Signal[bool]
	fontSize     *ui.Signal[int]
	fontFamily   *ui.Signal[string]
	notify       *ui.Signal[bool]
	logLevel     *ui.Signal[int]
	language     *ui.Signal[string]
}

type app struct {
	state       PersistedState
	g           settingsSignals
	tab         *ui.Signal[int]
	status      *ui.Signal[string]
	fetching    *ui.Signal[bool]
	checking    *ui.Signal[bool]
	clearAsk    *ui.Signal[bool]
	editing     *ui.Signal[*SourceMeta]
	preview     *ui.Signal[*previewState]
	newType     *ui.Signal[string]
	updateMsg   *ui.Signal[string]
	releaseURL  *ui.Signal[string]
	langVer     *ui.Signal[int]
	sources     *ui.Signal[[]SourceMeta]
	history     *ui.Signal[[]HistoryEntry]
	srcOn       map[string]*ui.Signal[bool]
	size        ui.Reader[ui.Size]
	bms         map[string]*ui.Signal[*ui.Bitmap]
	bg          *ui.Signal[*ui.Bitmap]
	bgKey       string
	bgWant      string
	bgBad       string
	previewZoom *ui.Signal[float32]
	previewOff  *ui.Signal[ui.Point]
	panning     bool
	panFrom     float32
	panDy       float32
	panLastY    float32
	quitting    bool
	fonts       map[string]bool
	pages       [3]*ui.ScrollState
	win         *mygo.Window
	tray        *mygo.Tray
	lastFetch   time.Time
	lastApplied time.Time
	saveSig     string
}

func newApp(state PersistedState) *app {
	g := state.General
	return &app{
		state:       state,
		tab:         ui.NewSignal(0),
		status:      ui.NewSignal(tr("Idle")),
		fetching:    ui.NewSignal(false),
		checking:    ui.NewSignal(false),
		clearAsk:    ui.NewSignal(false),
		editing:     ui.NewSignal[*SourceMeta](nil),
		preview:     ui.NewSignal[*previewState](nil),
		newType:     ui.NewSignal(AllSourceTypes()[0].Label()),
		updateMsg:   ui.NewSignal(""),
		releaseURL:  ui.NewSignal(""),
		langVer:     ui.NewSignal(0),
		sources:     ui.NewSignalFunc(append([]SourceMeta(nil), state.Sources...), nil),
		history:     ui.NewSignalFunc(append([]HistoryEntry(nil), state.History...), slices.Equal),
		srcOn:       map[string]*ui.Signal[bool]{},
		bms:         map[string]*ui.Signal[*ui.Bitmap]{},
		bg:          ui.NewSignal[*ui.Bitmap](nil),
		previewZoom: ui.NewSignal[float32](1),
		previewOff:  ui.NewSignal(ui.Point{}),
		fonts:       map[string]bool{},
		pages:       [3]*ui.ScrollState{ui.NewScrollState(), ui.NewScrollState(), ui.NewScrollState()},
		lastFetch:   time.Now(),
		g: settingsSignals{
			scaling:      ui.NewSignal(g.ScalingMode),
			multiDisplay: ui.NewSignal(g.MultipleDisplays),
			syncLock:     ui.NewSignal(g.SyncLockScreen),
			postCommand:  ui.NewSignal(g.GeneralPostCommand),
			histLen:      ui.NewSignal(g.HistoryLength),
			favFolder:    ui.NewSignal(g.FavoritesFolder),
			autoFetch:    ui.NewSignal(g.AutoFetch),
			hours:        ui.NewSignal(g.Hours),
			minutes:      ui.NewSignal(g.Minutes),
			fetchStartup: ui.NewSignal(g.FetchOnStartup),
			startWithWin: ui.NewSignal(g.StartWithWindows),
			startMin:     ui.NewSignal(g.StartMinimized),
			fontSize:     ui.NewSignal(g.FontSize),
			fontFamily:   ui.NewSignal(g.FontFamily),
			notify:       ui.NewSignal(g.ShowNotifications),
			logLevel:     ui.NewSignal(g.LogLevel),
			language:     ui.NewSignal(g.Language),
		},
	}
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
	a.history.Set(nil)
	a.state.History = nil
	a.bms = map[string]*ui.Signal[*ui.Bitmap]{}
	_ = saveState(a.state)
	logInfo("history", "cleared")
	a.status.Set(tr("History cleared."))
}

// startFetch marks a fetch in flight and returns the sources it reads; nil when
// one already runs. UI thread.
func (a *app) startFetch() []SourceMeta {
	if a.fetching.Peek() {
		return nil
	}
	a.fetching.Set(true)
	a.status.Set(tr("Fetching…"))
	a.lastFetch = time.Now()
	a.syncGeneral()
	return append([]SourceMeta(nil), a.state.Sources...)
}

// finishFetch records a fetch's outcome: history, backdrop and status. UI thread.
func (a *app) finishFetch(entries []HistoryEntry, err error) {
	a.fetching.Set(false)
	if err != nil {
		logError("fetch", "%v", err)
		a.status.Set(tr("Failed") + ": " + err.Error())
		return
	}
	a.lastApplied = time.Now()
	hist := append(entries, a.history.Peek()...)
	limit := a.state.General.HistoryLength
	if limit < 2 {
		limit = 2
	}
	for len(hist) > limit {
		old := hist[len(hist)-1]
		hist = hist[:len(hist)-1]
		_ = os.Remove(old.Path)
		delete(a.bms, fmt.Sprintf("480:%s", old.Path))
	}
	a.history.Set(hist)
	a.state.History = hist
	_ = saveState(a.state)
	a.refreshBackdrop()
	a.status.Set(tr("Idle"))
}

func (a *app) spawnFetch() {
	sources := a.startFetch()
	if sources == nil {
		return
	}
	go func() {
		entries, err := a.fetchAll(sources)
		a.win.Update(func() {
			a.finishFetch(entries, err)
		})
	}()
}

func (a *app) fetchAll(sources []SourceMeta) ([]HistoryEntry, error) {
	logInfo("fetch", "start")
	var enabled []SourceMeta
	for _, s := range sources {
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
	var sourceErr error
	for idx, count := range buckets {
		// A bucket is one source's share of the monitors. When its source
		// fails, the next one takes the turn: only a fetch that got nothing
		// at all reports the error.
		for attempt := 0; attempt < len(enabled); attempt++ {
			src := enabled[(idx+attempt)%len(enabled)]
			entries, err := fetchSource(src, count)
			if err != nil {
				logError("fetch", "source %s: %v", src.Type.Label(), err)
				if sourceErr == nil {
					sourceErr = err
				}
				continue
			}
			if len(entries) == 0 {
				continue
			}
			fetched = append(fetched, entries...)
			break
		}
	}
	if len(fetched) == 0 {
		if sourceErr == nil {
			sourceErr = fmt.Errorf("no wallpapers downloaded")
		}
		logWarn("fetch", "%v", sourceErr)
		return nil, sourceErr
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

// fetchSource gets count wallpapers from one source and downloads them. It
// returns the entries written to the cache, and an error only when the source
// itself failed: a download that did is logged and skipped.
func fetchSource(src SourceMeta, count int) ([]HistoryEntry, error) {
	entries, err := requestSources(src, count)
	if err != nil && len(entries) == 0 {
		return nil, err
	}
	if err != nil {
		logWarn("fetch", "source %s partial (%d of %d): %v", src.Type.Label(), len(entries), count, err)
	}
	var out []HistoryEntry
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
		out = append(out, e)
	}
	return out, nil
}

// download fetches an image, retrying once for flaky links/timeouts. A local
// folder source hands a file path instead of a URL: it is read from disk.
func download(raw string) ([]byte, error) {
	if !strings.HasPrefix(raw, "http://") && !strings.HasPrefix(raw, "https://") {
		return os.ReadFile(raw)
	}
	var last error
	for attempt := 1; attempt <= 2; attempt++ {
		data, err := httpGet(raw, nil)
		if err == nil {
			return data, nil
		}
		last = err
		logWarn("fetch", "download attempt %d failed: %v", attempt, err)
	}
	return nil, last
}

func (a *app) spawnUpdateCheck() {
	if a.checking.Peek() {
		return
	}
	a.checking.Set(true)
	a.updateMsg.Set(tr("Checking…"))
	go func() {
		res, err := checkUpdate()
		a.win.Update(func() {
			a.checking.Set(false)
			if err != nil {
				a.updateMsg.Set(tr("Update check failed") + ": " + err.Error())
				return
			}
			a.releaseURL.Set(res.ReleaseURL)
			if res.UpToDate {
				if res.LatestVersion == "" {
					a.updateMsg.Set(tr("Up to date"))
				} else {
					a.updateMsg.Set(fmt.Sprintf("%s (v%s)", tr("Up to date"), res.LatestVersion))
				}
			} else {
				pre := ""
				if res.Prerelease {
					pre = " (" + tr("Prerelease") + ")"
				}
				a.updateMsg.Set(fmt.Sprintf("%s v%s%s", tr("New version available"), res.LatestVersion, pre))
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
	a := newApp(loadState())
	a.registerBackgroundFetch()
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
		// The wakeup alarm starts the app without a window for a fetch: run it
		// now rather than waiting for the timer below.
		if a.state.General.AutoFetch && consumeAlarmTrigger() {
			a.spawnFetch()
		}
		// The system file manager shows these directories through the documents
		// native module: the log and the cached wallpapers can be copied out of it.
		for _, root := range documentsRoots() {
			logInfo("documents", "file manager entry: %s", root)
		}
		go syncBackgroundFetch(a.state.General)
		go func() {
			for {
				time.Sleep(30 * time.Second)
				fired := consumeAlarmTrigger()
				a.win.Update(func() {
					a.refreshBackdrop()
					g := a.state.General
					if !g.AutoFetch || a.fetching.Peek() {
						return
					}
					if fired {
						a.spawnFetch()
						return
					}
					interval := time.Duration(max(1, g.Hours*60+g.Minutes)) * time.Minute
					if time.Since(a.lastFetch) >= interval {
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
