package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo/ui"
)

var (
	cCard   = ui.Hex("#fbfcfd")
	cCanvas = ui.Hex("#f2f3f5")
	cBorder = ui.Hex("#e4e7eb")
	cInk    = ui.Hex("#24292f")
	cGray   = ui.Hex("#6a737d")
	cBlue   = ui.Hex("#3b82f6")
	cRed    = ui.Hex("#e5484d")
)

func (a *app) view(c *ui.Context) {
	a.applyTheme(c)
	ui.Column(c).Fill().Background(cCanvas).Children(func() {
		// centered tab pills
		ui.Row(c).Justify(ui.Center).Padding(10, 16).Background(cCard).Children(func() {
			ui.Tabs(c, &a.tab, tr("General"), tr("Wallpaper Sources"), tr("History"))
		})
		ui.Scroll(c).Grow(1).Padding(20, 24).Gap(16).Children(func() {
			switch a.tab {
			case 0:
				a.general(c)
			case 1:
				a.sources(c)
			default:
				a.history(c)
			}
		})
		ui.Row(c).Padding(8, 16).Background(cCard).Children(func() {
			ui.Text(c, a.status).FontSize(13).TextColor(cGray)
		})
	})
	ui.Modal(c, &a.editorOpen, func() {
		if a.editing != nil {
			a.sourceEditor(c)
		}
	})
	if !a.editorOpen {
		a.editing = nil
	}
	ui.DialogBase(c, &a.previewOpen, func(backdrop, panel ui.Element) {
		if a.previewPath == "" {
			return
		}
		backdrop.Background(ui.RGBA(0, 0, 0, 0.4))
		panel.Padding(1).Radius(10).Background(cCard)
		panel.Shadow(0, 12, 32, 0, ui.RGBA(0, 0, 0, 0.35))
		ui.Column(c).AlignItems(ui.Center).Children(func() {
			if bm := a.bitmap(a.previewPath, 1600); bm != nil {
				w, h := bm.Size()
				ww, wh := c.Size()
				mw, mh := ww*0.82, wh*0.80
				s := min(mw/float32(w), mh/float32(h), 1)
				ui.Image(c, bm).Size(float32(w)*s, float32(h)*s).Radius(9)
			} else {
				ui.Text(c, tr("Fetching…")).TextColor(cGray).Padding(60, 120)
			}
			ui.Row(c).Absolute().Left(0).Right(0).Bottom(14).Justify(ui.Center).Children(func() {
				if ui.Button(c, tr("Close")).Shadow(0, 4, 12, 0, ui.RGBA(0, 0, 0, 0.25)).Clicked() {
					a.previewOpen = false
				}
			})
		})
	})
	if !a.previewOpen {
		a.previewPath = ""
	}
}

func card(c *ui.Context, title string, body func()) {
	ui.Column(c).Padding(16).Gap(10).Radius(12).Background(cCard).Border(1, cBorder).Children(func() {
		if title != "" {
			ui.Text(c, title).FontSize(13).Bold().TextColor(cGray)
		}
		body()
	})
}

func row(c *ui.Context, label string, control func()) {
	ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
		ui.Text(c, label).FontSize(15).TextColor(cInk).Grow(1)
		control()
	})
}

func (a *app) general(c *ui.Context) {
	g := &a.state.General
	if ui.Button(c, tr("Request New Wallpaper")).Height(52).Radius(12).Background(cCard).Border(1, cBorder).Center().Bold().Disabled(a.fetching).Clicked() {
		a.spawnFetch()
	}
	card(c, tr("Wallpaper"), func() {
		row(c, tr("Scaling mode"), func() {
			ui.Select(c, &g.ScalingMode, []string{"fill", "fit", "stretch", "tile", "center", "span"}).Width(220)
		})
		row(c, tr("Different wallpaper per monitor"), func() { ui.Switch(c, &g.MultipleDisplays) })
		row(c, tr("Also set as lock screen wallpaper"), func() { ui.Switch(c, &g.SyncLockScreen) })
		row(c, tr("Post-apply command (PowerShell)"), func() {
			ui.TextInput(c, &g.GeneralPostCommand).Width(320)
		})
	})
	card(c, tr("History"), func() {
		row(c, tr("History length"), func() {
			f := float64(g.HistoryLength)
			ui.NumberInput(c, &f, 2, 50, 1)
			g.HistoryLength = int(f)
		})
		row(c, tr("Save-for-later folder"), func() {
			ui.TextInput(c, &g.FavoritesFolder).Width(280)
			if ui.Button(c, tr("Browse")).Clicked() {
				if p, err := pickFolder(); err == nil && p != "" {
					g.FavoritesFolder = p
				}
			}
		})
		ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
			if ui.Button(c, tr("Open Save Folder")).Clicked() {
				openPath(cacheDir())
			}
			if ui.Button(c, tr("Clear History")).TextColor(cRed).Clicked() {
				a.confirmClear = true
			}
		})
		if a.confirmClear {
			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, tr("Delete all cached wallpapers?")).TextColor(cRed).Grow(1)
				if ui.Button(c, tr("Save")).Clicked() {
					a.confirmClear = false
				}
				if ui.Button(c, tr("Delete")).TextColor(cRed).Clicked() {
					a.confirmClear = false
					a.clearHistory()
				}
			})
		}
	})
	card(c, tr("Auto-Fetching"), func() {
		row(c, tr("Auto-fetch enabled"), func() { ui.Switch(c, &g.AutoFetch) })
		row(c, tr("Hours"), func() {
			f := float64(g.Hours)
			ui.NumberInput(c, &f, 0, 23, 1)
			g.Hours = int(f)
		})
		row(c, tr("Minutes"), func() {
			f := float64(g.Minutes)
			ui.NumberInput(c, &f, 1, 59, 1)
			g.Minutes = int(f)
		})
		row(c, tr("Fetch on startup"), func() { ui.Switch(c, &g.FetchOnStartup) })
	})
	card(c, tr("Startup"), func() {
		row(c, tr("Start with Windows"), func() {
			if ui.Switch(c, &g.StartWithWindows).Changed() {
				_ = setAutostart(g.StartWithWindows)
			}
		})
		row(c, tr("Start minimized to tray"), func() { ui.Switch(c, &g.StartMinimized) })
	})
	card(c, tr("Appearance"), func() {
		row(c, tr("Font size"), func() {
			f := float64(g.FontSize)
			ui.NumberInput(c, &f, 10, 24, 1)
			g.FontSize = int(f)
		})
		row(c, tr("Custom font family"), func() { ui.TextInput(c, &g.FontFamily).Width(320) })
	})
	card(c, tr("Notifications & Logs"), func() {
		row(c, tr("Show notifications"), func() { ui.Switch(c, &g.ShowNotifications) })
		row(c, tr("Log level"), func() {
			names := []string{tr("Silent"), tr("Error"), tr("Warn"), tr("Info"), tr("Debug")}
			lv := g.LogLevel
			if lv < 0 || lv >= len(names) {
				lv = 2
			}
			cur := names[lv]
			ui.Select(c, &cur, names).Width(220)
			for i, n := range names {
				if n == cur {
					g.LogLevel = i
					setLogLevel(i)
				}
			}
		})
		row(c, tr("Language"), func() {
			ui.Select(c, &g.Language, []string{"auto", "en", "zh-CN", "de"}).Width(220)
			setLocale(g.Language)
		})
	})
	card(c, tr("About"), func() {
		row(c, tr("Version"), func() {
			ui.Text(c, "v"+version).TextColor(cGray)
			if ui.Button(c, tr("Check for updates")).Disabled(a.checking).Clicked() {
				a.spawnUpdateCheck()
			}
			if a.releaseURL != "" {
				if ui.Button(c, tr("Open release page")).Clicked() {
					openPath(a.releaseURL)
				}
			}
		})
		row(c, tr("Data folder"), func() {
			d := portableDataDir()
			if d == "" {
				d = filepath.Dir(storePath())
			}
			ui.Text(c, d).FontSize(13).TextColor(cGray)
		})
		if a.updateMsg != "" {
			ui.Text(c, a.updateMsg).FontSize(13).TextColor(cGray)
		}
	})
	a.maybeSave()
}

func (a *app) sources(c *ui.Context) {
	labels := make([]string, 0)
	for _, t := range AllSourceTypes() {
		labels = append(labels, t.Label())
	}
	cur := a.newType.Label()
	ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Select(c, &cur, labels).Grow(1)
		for _, t := range AllSourceTypes() {
			if t.Label() == cur {
				a.newType = t
			}
		}
		if ui.PrimaryButton(c, tr("Add Source")).Clicked() {
			a.editing = &SourceMeta{
				ID: fmt.Sprint(time.Now().UnixMilli()), Type: a.newType,
				Enabled: true, Config: map[string]interface{}{},
			}
			a.editorOpen = true
		}
	})
	if len(a.state.Sources) == 0 && a.editing == nil {
		ui.Text(c, tr("No sources configured yet.")).TextColor(cGray)
	}
	delIdx, editIdx := -1, -1
	for i := range a.state.Sources {
		src := &a.state.Sources[i]
		ui.Row(c).Padding(12, 16).Gap(12).AlignItems(ui.Center).Radius(12).Background(cCard).Border(1, cBorder).Children(func() {
			ui.Switch(c, &src.Enabled)
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, src.Type.Label()).FontSize(15).Bold().TextColor(cInk)
				sub := src.Name
				if sub == "" {
					sub = src.Type.Label()
				}
				ui.Text(c, sub).FontSize(13).TextColor(cGray)
			})
			if ui.Button(c, tr("Edit")).Clicked() {
				editIdx = i
			}
			if ui.Button(c, tr("Delete")).TextColor(cRed).Clicked() {
				delIdx = i
			}
		})
	}
	if delIdx >= 0 {
		a.state.Sources = append(a.state.Sources[:delIdx], a.state.Sources[delIdx+1:]...)
		a.maybeSave()
	}
	if editIdx >= 0 {
		cp := a.state.Sources[editIdx]
		a.editing = &cp
		a.editorOpen = true
	}
}

func (a *app) sourceEditor(c *ui.Context) {
	d := a.editing
	card(c, tr("Edit"), func() {
		row(c, tr("Name"), func() { ui.TextInput(c, &d.Name).Width(320) })
		labels := []string{}
		for _, t := range AllSourceTypes() {
			labels = append(labels, t.Label())
		}
		cur := d.Type.Label()
		row(c, tr("Type"), func() {
			ui.Select(c, &cur, labels).Width(220)
			for _, t := range AllSourceTypes() {
				if t.Label() == cur {
					d.Type = t
				}
			}
		})
		row(c, tr("Enabled"), func() { ui.Switch(c, &d.Enabled) })
		a.configEditor(c, d)
		ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
			if ui.Button(c, tr("Delete")).Clicked() {
				a.editing = nil
				a.editorOpen = false
			}
			if ui.PrimaryButton(c, tr("Save")).Clicked() {
				found := false
				for i := range a.state.Sources {
					if a.state.Sources[i].ID == d.ID {
						a.state.Sources[i] = *d
						found = true
					}
				}
				if !found {
					a.state.Sources = append(a.state.Sources, *d)
				}
				a.editing = nil
				a.editorOpen = false
				a.maybeSave()
			}
		})
	})
}

func (a *app) configEditor(c *ui.Context, d *SourceMeta) {
	if d.Config == nil {
		d.Config = map[string]interface{}{}
	}
	text := func(key, label, def string) {
		v := cfgStr(d.Config, key, def)
		row(c, label, func() { ui.TextInput(c, &v).Width(320) })
		d.Config[key] = v
	}
	switch d.Type {
	case SrcWallhaven:
		text("keyword", "Keyword", "")
		text("api-key", "API key", "")
		text("minimal-resolution", "Min resolution", "")
		text("aspect-ratios", "Aspect ratios", "16x9")
	case SrcUnsplash:
		text("api-key", "API key", "")
		text("query", "Query", "")
		text("orientation", "Orientation", "")
	case SrcPexels:
		text("api-key", "API key", "")
		text("query", "Query", "wallpaper")
	case SrcReddit:
		text("subreddits", "Subreddits", "wallpapers")
	case SrcLocalFolder:
		text("folder", "Folder", "")
		if ui.Button(c, tr("Browse")).Clicked() {
			if p, err := pickFolder(); err == nil && p != "" {
				d.Config["folder"] = p
			}
		}
	case SrcStaticURL:
		text("image-url", "Image URL", "")
		text("author-name", "Author", "")
		text("post-url", "Post URL", "")
	case SrcPalaceMuseum:
		text("page-url", "Page URL", "https://www.dpm.org.cn/lights/royal.html")
		text("author-name", "Author", "故宫博物院")
	case SrcWallHere:
		text("keyword", "Keyword", "wallpaper")
	case SrcWallhalla:
		text("keyword", "Keyword", "abstract")
	case SrcGenericJSON:
		text("request-url", "Request URL", "")
		text("image-path", "Image JSON path", "")
		text("image-prefix", "Image prefix", "")
		text("post-path", "Post JSON path", "")
	}
	blocked := joinStrings(d.BlockedImages, ", ")
	row(c, "Blocked images", func() { ui.TextInput(c, &blocked).Width(320) })
	d.BlockedImages = splitTrim(blocked)
}

func (a *app) history(c *ui.Context) {
	if len(a.state.History) == 0 {
		ui.Text(c, tr("No wallpapers in the history yet.")).TextColor(cGray)
		return
	}
	w, _ := c.Size()
	colW := (w - 48 - 32) / 3
	imgH := colW * 0.62
	itemH := imgH + 132
	setIdx, saveIdx, linkIdx := -1, -1, -1
	ui.GridView(c, &a.grid, len(a.state.History), colW, itemH, func(i int) {
		e := &a.state.History[i]
		ui.Column(c).Fill().Radius(12).Background(cCard).Border(1, cBorder).Clip().Children(func() {
			var img ui.Element
			if bm := a.thumb(e.Path); bm != nil {
				img = ui.Image(c, bm).Size(colW, imgH).Cursor(ui.CursorPointer)
			} else {
				img = ui.Box(c).Size(colW, imgH).Background(cCanvas).Cursor(ui.CursorPointer)
			}
			if img.Clicked() {
				a.previewPath = e.Path
				a.previewOpen = true
			}
			ui.Column(c).Padding(12).Gap(2).Children(func() {
				src := ""
				if e.Source.Source != nil {
					src = *e.Source.Source
				}
				ui.Text(c, src).FontSize(16).Bold().TextColor(cInk)
				ui.Text(c, time.UnixMilli(e.Timestamp).Format("2006/01/02 15:04:05")).FontSize(13).TextColor(cGray)
				if e.Source.Author != nil {
					ui.Text(c, "by "+*e.Source.Author).FontSize(13).TextColor(cGray)
				}
				ui.Row(c).Gap(6).Padding(8, 0, 0).Children(func() {
					if ui.PrimaryButton(c, tr("Set as wallpaper")).Clicked() {
						setIdx = i
					}
					if ui.Button(c, tr("Save")).Clicked() {
						saveIdx = i
					}
					if ui.Button(c, tr("Open Link")).Clicked() {
						linkIdx = i
					}
				})
			})
		})
	})
	if setIdx >= 0 {
		e := a.state.History[setIdx]
		_ = SetWallpaperAll(e.Path)
		_ = SetPosition(a.state.General.ScalingMode)
	}
	if saveIdx >= 0 {
		e := a.state.History[saveIdx]
		dir := a.state.General.FavoritesFolder
		if dir == "" {
			dir = defaultFavoritesDir()
		}
		_ = os.MkdirAll(dir, 0o755)
		name := fileName(e.Path)
		if e.Name != nil {
			name = *e.Name
		}
		data, err := os.ReadFile(e.Path)
		if err == nil {
			_ = os.WriteFile(filepath.Join(dir, name), data, 0o644)
		}
	}
	if linkIdx >= 0 {
		if u := a.state.History[linkIdx].Source.ImageLinkURL; u != nil {
			openPath(*u)
		}
	}
}

func (a *app) thumb(path string) *ui.Bitmap { return a.bitmap(path, 480) }

// bitmap decodes the image off the UI thread at the given max side, caching
// by (path, maxSide) so preview (1600) and thumbs (480) do not clash.
func (a *app) bitmap(path string, maxSide int) *ui.Bitmap {
	key := fmt.Sprintf("%d:%s", maxSide, path)
	if bm, ok := a.thumbs[key]; ok {
		return bm
	}
	if a.loading[key] {
		return nil
	}
	a.loading[key] = true
	go func() {
		data, err := os.ReadFile(path)
		if err != nil {
			a.win.Update(func() { delete(a.loading, key) })
			return
		}
		bm, err := ui.DecodeBitmapScaled(data, maxSide)
		if err != nil {
			a.win.Update(func() { delete(a.loading, key) })
			return
		}
		a.win.Update(func() {
			a.thumbs[key] = bm
			delete(a.loading, key)
		})
	}()
	return nil
}
