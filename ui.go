package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/plugins/glass"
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
	ui.Column(c).Fill().Background(cCanvas).Draw(func(p *ui.Painter, r ui.Rect) {
		// The wallpaper sits under everything so the glass bars and popups have something to frost; a wash keeps the light theme readable.
		if path := a.bgPath(); path != "" {
			if bm := a.backdrop(path, 1920); bm != nil {
				p.Image(bm, r, ui.Cover)
				p.Fill(r, ui.RGBA(255, 255, 255, 0.06), 0)
			}
		}
	}).Children(func() {
		// The bars float over the content, which scrolls under their glass.
		// A pressed drag on what does not take the press itself — cards, texts,
		// the gaps between them — pans the page, so the touchpad's tap-drag scrolls as two fingers do.
		page := ui.Scroll(c).Grow(1).Padding(76, 24, 52, 24).Gap(16).ScrollbarInsets(76, 0, 52).TrackScroll(&a.page)
		a.dragScroll(page)
		page.Children(func() {
			switch a.tab {
			case 0:
				a.general(c)
			case 1:
				a.sources(c)
			default:
				a.history(c)
			}
		})
		ui.Row(c).Absolute().Top(0).Left(0).Right(0).Justify(ui.Center).Padding(10, 16).Material(glassPane).Children(func() {
			ui.Tabs(c, &a.tab, tr("General"), tr("Wallpaper Sources"), tr("History"))
		})
		ui.Row(c).Absolute().Left(0).Right(0).Bottom(0).Padding(8, 16).Material(glassPane).Children(func() {
			ui.Text(c, a.status).FontSize(13).TextColor(cGray)
		})
	})
	ui.DialogBase(c, &a.editorOpen, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, 0.28))
		ww, wh := c.Size()
		panel.Padding(20).Gap(12).Radius(12).Material(glassModal).MaxWidth(ww - 40).MaxHeight(wh - 40)
		panel.Shadow(0, 12, 32, 0, ui.RGBA(0, 0, 0, 0.18))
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
		backdrop.Background(ui.RGBA(0, 0, 0, 0.28))
		panel.Padding(1).Radius(10).Background(cCard)
		panel.Shadow(0, 12, 32, 0, ui.RGBA(0, 0, 0, 0.16))
		bm := a.bitmap(a.previewPath, 2560)
		if bm == nil {
			ui.Column(c).AlignItems(ui.Center).Children(func() {
				ui.Text(c, tr("Fetching…")).TextColor(cGray).Padding(60, 120)
				if glassButton(c, tr("Close")).Clicked() {
					a.previewOpen = false
				}
			})
			return
		}
		w, h := bm.Size()
		ww, wh := c.Size()
		var vw, vh, fit float32
		if wh > ww {
			// In portrait the preview takes the screen's own shape, like the wallpaper will;
			// cover crops what does not fit, and pan and zoom reveal the rest.
			vw, vh = ww*0.92, wh*0.92
			fit = max(vw/float32(w), vh/float32(h))
		} else {
			s := min(ww*0.86/float32(w), wh*0.82/float32(h), 1)
			vw, vh = float32(w)*s, float32(h)*s
			fit = s
		}
		if a.previewZoom < 1 {
			a.previewZoom = 1
		}
		zoomBy := func(f float32) { a.previewZoom = clampF(a.previewZoom*f, 1, 6) }
		// The image grows over a fixed viewport that clips it: panning shows the rest of the picture, and pinch or the buttons zoom.
		iw, ih := float32(w)*fit*a.previewZoom, float32(h)*fit*a.previewZoom
		maxX, maxY := max(0, (iw-vw)/2), max(0, (ih-vh)/2)
		a.previewOff.X = clampF(a.previewOff.X, -maxX, maxX)
		a.previewOff.Y = clampF(a.previewOff.Y, -maxY, maxY)
		ui.Column(c).Size(vw, vh).Radius(9).Clip().Children(func() {
			// Draggable moves the image by the offset itself; the layout only centers it, or the offset would apply twice.
			ui.Image(c, bm).Size(iw, ih).Fit(ui.Contain).
				Absolute().Left((vw-iw)/2).Top((vh-ih)/2).
				Draggable(&a.previewOff, ui.DraggableOptions{
					Bounds: &ui.Rect{X: -maxX, Y: -maxY, W: 2 * maxX, H: 2 * maxY},
					Rigid:  true,
				}).
				HandleInput(func(ev ui.InputEvent) bool {
					if ev.Kind == ui.InputZoom && ev.Scale > 0 {
						zoomBy(ev.Scale)
						return true
					}
					return false
				})
			ui.Row(c).Absolute().Left(0).Right(0).Bottom(14).Justify(ui.Center).Gap(8).Children(func() {
				shade := ui.RGBA(0, 0, 0, 0.25)
				if glassButton(c, "−").Shadow(0, 4, 12, 0, shade).Clicked() {
					zoomBy(1 / 1.5)
				}
				if glassButton(c, "+").Shadow(0, 4, 12, 0, shade).Clicked() {
					zoomBy(1.5)
				}
				if glassButton(c, tr("Close")).Shadow(0, 4, 12, 0, shade).Clicked() {
					a.previewOpen = false
				}
			})
		})
	})
	if !a.previewOpen {
		a.previewPath = ""
		a.previewZoom = 1
		a.previewOff = ui.Point{}
	}
}

// glassPane is the frosted pane of cards and bars.
// The material already frosts and lightens what is under it; a light tint only keeps the pane a step lighter than the canvas it lies on.
// Clarity lets wallpaper color read through a card's frost, so the glass controls on it have something to show through;
// bars stay under its 100-DIP threshold and keep the measured material.
var glassPane = glass.Glass{Tint: ui.RGBA(255, 255, 255, 0.12), Clarity: 0.5}

// glassModal is the pane of dialogs: a heavier frost than the cards', since without Clarity a pane keeps the Regular material however large.
// It keeps a form's text readable over the dimmed wallpaper, while the Clear controls on it still have something to show through.
var glassModal = glass.Glass{Tint: ui.RGBA(255, 255, 255, 0.16)}

func card(c *ui.Context, title string, body func()) {
	ui.Column(c).Padding(16).Gap(10).Radius(12).Material(glassPane).Children(func() {
		if title != "" {
			ui.Text(c, title).FontSize(13).Bold().TextColor(cGray)
		}
		body()
	})
}

// The glass controls are Clear: a control-sized pane would keep the Regular material's full tone
//
//	— in light mode it maps black to 54%
//	— so over a card that is frosted already it reads as a solid milky pill.
//
// Clear barely tones, so what lies under shows through, lit along the rim and bent by the bezel, as Liquid Glass does over content.
// Interactive buttons light their rim on hover and grow while pressed.
var (
	glassCtl   = glass.Glass{Style: glass.Clear, Tint: ui.RGBA(255, 255, 255, 0.18), Interactive: true}
	glassField = glass.Glass{Style: glass.Clear, Tint: ui.RGBA(255, 255, 255, 0.12)}
	// glassRequest sits on the wallpaper itself, so it is Regular, the material that keeps its label readable over anything:
	//  in dark mode it tones a bright picture down to mid gray under the white label, where Clear would leave the label on whatever shows through.
	glassRequest = glass.Glass{Tint: ui.RGBA(255, 255, 255, 0.18), Interactive: true}
)

func glassButton(c *ui.Context, label string) ui.Element {
	return ui.Button(c, label).Material(glassCtl)
}

func glassPrimary(c *ui.Context, label string) ui.Element {
	// A translucent tint keeps the glass visible through a prominent button.
	tint := c.Theme().Accent
	tint.A = 150
	return ui.PrimaryButton(c, label).Material(glass.Glass{Style: glass.Clear, Tint: tint, Interactive: true})
}

func glassInput(c *ui.Context, value *string) ui.Element {
	return ui.TextInput(c, value).Material(glassField)
}

// glassSelect is Select with the trigger and its option popup frosted: the themed popup is an opaque panel, so both are rebuilt here.
func glassSelect(c *ui.Context, selected *string, options []string) ui.Element {
	t := c.Theme()
	sel := ui.SelectBase(c, selected)
	b := sel.Trigger
	b.Padding(t.Space(1.5), t.Space(3.5)).Radius(t.Radius).Border(1, t.Border)
	b.Justify(ui.SpaceBetween).MinWidth(t.Space(35))
	b.Material(glassCtl)
	b.Children(func() {
		ui.Text(c, *selected).SingleLine()
		selectChevron(c, t.TextMuted)
	})
	sel.Popup(func(panel ui.Element) {
		panel.Margin(t.Space(1), 0, 0, 0).Padding(t.Space(1)).Radius(t.Radius+2).Border(1, t.Border)
		panel.Material(glassPane)
		panel.Shadow(0, 6, 20, 0, ui.RGBA(0, 0, 0, 0.18))
		for _, opt := range options {
			item := sel.Item(opt).Padding(t.Space(1.5), t.Space(2.5)).Radius(t.Radius)
			switch {
			case item.Highlighted():
				item.Background(t.Accent).TextColor(t.AccentText)
			case opt == *selected:
				item.Background(t.Surface)
			}
			item.Children(func() { ui.Text(c, opt).SingleLine() })
		}
	})
	return b
}

func selectChevron(c *ui.Context, color ui.Color) {
	s := c.Theme().Space(2.5)
	ui.Box(c).Size(s, s).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
		var path ui.Path
		path.MoveTo(r.X+r.W*0.1, r.Y+r.H*0.3).LineTo(r.X+r.W*0.5, r.Y+r.H*0.7).LineTo(r.X+r.W*0.9, r.Y+r.H*0.3)
		p.StrokePath(&path, 1.5, color)
	})
}

// narrow reports whether rows stack their label above the control, as on phone-sized screens.
func narrow(c *ui.Context) bool {
	w, _ := c.Size()
	return w < 560
}

func clampF(v, lo, hi float32) float32 {
	return min(max(v, lo), hi)
}

// dragPans reports whether a pressed drag pans the page: on the desktop the touchpad's tap-drag scrolls it,
// while Android's fingers pan natively already, and a draggable element would take them from the scroll container instead (touch.go's dragsPress).
func dragPans() bool { return runtime.GOOS != "android" }

// panPage pans the page by dy DIPs of a drag, kept where the content goes.
func (a *app) panPage(dy float32) {
	a.page.Y = clampF(a.page.Y-dy, 0, a.page.MaxY)
}

// dragScroll pans the page by a drag the scroll container carries, which starts on what in it does not take the press itself.
func (a *app) dragScroll(page ui.Element) {
	if !dragPans() {
		return
	}
	if _, dy, ok := page.Dragged(); ok && dy != 0 {
		a.panPage(dy)
	}
}

// dragPan pans the page by a drag the element carries, as over a history image that takes presses,
// and reports whether the press was a drag, whose release clicks nothing.
func (a *app) dragPan(e ui.Element) (dragged bool) {
	if !dragPans() {
		return false
	}
	if _, dy, ok := e.Dragged(); ok && dy != 0 {
		a.panPage(dy)
	}
	_, _, dragged = e.DragEnded()
	return dragged
}

// numberInput is NumberInput in the glass of the other controls:
//
//	a field that edits v between lo and hi as soon as what is typed is a number in range,
//	and steps it by one with the buttons beside it or the arrows.
func numberInput(c *ui.Context, v *int, lo, hi int) {
	t := c.Theme()
	s := fmt.Sprint(*v)
	ui.Row(c).Gap(t.Space(1)).AlignItems(ui.Center).Children(func() {
		in := glassInput(c, &s).Width(t.Space(14))
		if in.Changed() {
			if n, err := strconv.Atoi(strings.TrimSpace(s)); err == nil && n >= lo && n <= hi {
				*v = n
			}
		}
		if in.Shortcut(0, ui.KeyUp) {
			*v = min(hi, *v+1)
		}
		if in.Shortcut(0, ui.KeyDown) {
			*v = max(lo, *v-1)
		}
		if !in.Focused() {
			// What is typed shows as the value it left once it loses the focus.
			s = fmt.Sprint(*v)
		}
		step := func(label string, inc bool) {
			b := glassButton(c, label).Padding(t.Space(1), t.Space(2)).Label(tr(map[bool]string{true: "Increase", false: "Decrease"}[inc]))
			b.Disabled(inc && *v >= hi || !inc && *v <= lo)
			if b.Clicked() {
				if inc {
					*v = min(hi, *v+1)
				} else {
					*v = max(lo, *v-1)
				}
			}
		}
		step("−", false)
		step("+", true)
	})
}

// field sizes a form control; narrow layouts stretch it to the card so the fixed desktop widths never overflow.
func field(c *ui.Context, e ui.Element, w float32) ui.Element {
	if narrow(c) {
		return e.FillWidth()
	}
	return e.Width(w)
}

func row(c *ui.Context, label string, control func()) {
	if narrow(c) {
		ui.Column(c).Gap(4).Children(func() {
			ui.Text(c, label).FontSize(15).TextColor(cInk)
			control()
		})
		return
	}
	ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
		ui.Text(c, label).FontSize(15).TextColor(cInk).Grow(1)
		control()
	})
}

// rowInline keeps a compact control (switch, stepper) on the label's line at every width.
func rowInline(c *ui.Context, label string, control func()) {
	ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
		ui.Text(c, label).FontSize(15).TextColor(cInk).Grow(1)
		control()
	})
}

func (a *app) general(c *ui.Context) {
	g := &a.state.General
	if ui.Button(c, tr("Request New Wallpaper")).Height(52).Radius(12).Material(glassRequest).Center().Bold().Disabled(a.fetching).Clicked() {
		a.spawnFetch()
	}
	card(c, tr("Wallpaper"), func() {
		row(c, tr("Scaling mode"), func() {
			modes := []string{"fill", "fit", "stretch", "tile", "center", "span"}
			if CanScrollWallpaper() {
				modes = append(modes, "scroll")
			}
			field(c, glassSelect(c, &g.ScalingMode, modes), 220)
		})
		rowInline(c, tr("Different wallpaper per monitor"), func() { ui.Switch(c, &g.MultipleDisplays) })
		rowInline(c, tr("Also set as lock screen wallpaper"), func() { ui.Switch(c, &g.SyncLockScreen) })
		row(c, tr("Post-apply command (PowerShell)"), func() {
			field(c, glassInput(c, &g.GeneralPostCommand), 320)
		})
	})
	card(c, tr("History"), func() {
		rowInline(c, tr("History length"), func() { numberInput(c, &g.HistoryLength, 2, 50) })
		row(c, tr("Save-for-later folder"), func() {
			field(c, glassInput(c, &g.FavoritesFolder), 280)
			if glassButton(c, tr("Browse")).Clicked() {
				if p, err := pickFolder(); err == nil && p != "" {
					g.FavoritesFolder = p
				}
			}
		})
		ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
			if glassButton(c, tr("Open Save Folder")).Clicked() {
				openPath(cacheDir())
			}
			if glassButton(c, tr("Clear History")).TextColor(cRed).Clicked() {
				a.confirmClear = true
			}
		})
		if a.confirmClear {
			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, tr("Delete all cached wallpapers?")).TextColor(cRed).Grow(1)
				if glassButton(c, tr("Save")).Clicked() {
					a.confirmClear = false
				}
				if glassButton(c, tr("Delete")).TextColor(cRed).Clicked() {
					a.confirmClear = false
					a.clearHistory()
				}
			})
		}
	})
	card(c, tr("Auto-Fetching"), func() {
		rowInline(c, tr("Auto-fetch enabled"), func() { ui.Switch(c, &g.AutoFetch) })
		rowInline(c, tr("Hours"), func() { numberInput(c, &g.Hours, 0, 23) })
		rowInline(c, tr("Minutes"), func() { numberInput(c, &g.Minutes, 1, 59) })
		rowInline(c, tr("Fetch on startup"), func() { ui.Switch(c, &g.FetchOnStartup) })
	})
	card(c, tr("Startup"), func() {
		rowInline(c, tr("Start with Windows"), func() {
			if ui.Switch(c, &g.StartWithWindows).Changed() {
				_ = setAutostart(g.StartWithWindows)
			}
		})
		rowInline(c, tr("Start minimized to tray"), func() { ui.Switch(c, &g.StartMinimized) })
	})
	card(c, tr("Appearance"), func() {
		rowInline(c, tr("Font size"), func() { numberInput(c, &g.FontSize, 10, 24) })
		row(c, tr("Custom font family"), func() { field(c, glassInput(c, &g.FontFamily), 320) })
	})
	card(c, tr("Notifications & Logs"), func() {
		rowInline(c, tr("Show notifications"), func() { ui.Switch(c, &g.ShowNotifications) })
		row(c, tr("Log level"), func() {
			names := []string{tr("Silent"), tr("Error"), tr("Warn"), tr("Info"), tr("Debug")}
			lv := g.LogLevel
			if lv < 0 || lv >= len(names) {
				lv = 2
			}
			cur := names[lv]
			field(c, glassSelect(c, &cur, names), 220)
			for i, n := range names {
				if n == cur {
					g.LogLevel = i
					setLogLevel(i)
				}
			}
		})
		row(c, tr("Language"), func() {
			field(c, glassSelect(c, &g.Language, []string{"auto", "en", "zh-CN", "de"}), 220)
			setLocale(g.Language)
		})
	})
	card(c, tr("About"), func() {
		row(c, tr("Version"), func() {
			ui.Text(c, "v"+version).TextColor(cGray)
			if glassButton(c, tr("Check for updates")).Disabled(a.checking).Clicked() {
				a.spawnUpdateCheck()
			}
			if a.releaseURL != "" {
				if glassButton(c, tr("Open release page")).Clicked() {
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
		glassSelect(c, &cur, labels).Grow(1)
		for _, t := range AllSourceTypes() {
			if t.Label() == cur {
				a.newType = t
			}
		}
		if glassPrimary(c, tr("Add Source")).Clicked() {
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
		ui.Row(c).Padding(12, 16).Gap(12).AlignItems(ui.Center).Radius(12).Material(glassPane).Children(func() {
			ui.Switch(c, &src.Enabled)
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, src.Type.Label()).FontSize(15).Bold().TextColor(cInk)
				sub := src.Name
				if sub == "" {
					sub = src.Type.Label()
				}
				ui.Text(c, sub).FontSize(13).TextColor(cGray)
			})
			if glassButton(c, tr("Edit")).Clicked() {
				editIdx = i
			}
			if glassButton(c, tr("Delete")).TextColor(cRed).Clicked() {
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
	ui.Text(c, tr("Edit")).FontSize(13).Bold().TextColor(cGray)
	row(c, tr("Name"), func() { field(c, glassInput(c, &d.Name), 320) })
	labels := []string{}
	for _, t := range AllSourceTypes() {
		labels = append(labels, t.Label())
	}
	cur := d.Type.Label()
	row(c, tr("Type"), func() {
		field(c, glassSelect(c, &cur, labels), 220)
		for _, t := range AllSourceTypes() {
			if t.Label() == cur {
				d.Type = t
			}
		}
	})
	rowInline(c, tr("Enabled"), func() { ui.Switch(c, &d.Enabled) })
	a.configEditor(c, d)
	ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
		if glassButton(c, tr("Delete")).Clicked() {
			a.editing = nil
			a.editorOpen = false
		}
		if glassPrimary(c, tr("Save")).Clicked() {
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
}

func (a *app) configEditor(c *ui.Context, d *SourceMeta) {
	if d.Config == nil {
		d.Config = map[string]interface{}{}
	}
	text := func(key, label, def string) {
		v := cfgStr(d.Config, key, def)
		row(c, label, func() { field(c, glassInput(c, &v), 320) })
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
		if glassButton(c, tr("Browse")).Clicked() {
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
	row(c, "Blocked images", func() { field(c, glassInput(c, &blocked), 320) })
	d.BlockedImages = splitTrim(blocked)
}

func (a *app) history(c *ui.Context) {
	if len(a.state.History) == 0 {
		ui.Text(c, tr("No wallpapers in the history yet.")).TextColor(cGray)
		return
	}
	// One card per row on phones: three columns leave the buttons no room.
	// The grid sits in the page's own scroll
	//  — an inner one would swallow the finger's drags
	//  — and on the desktop a drag over a card's image pans the page too, its release clicking nothing.
	cols := 3
	if narrow(c) {
		cols = 1
	}
	const imgAspect = 1 / 0.62
	setIdx, saveIdx, linkIdx, cropIdx := -1, -1, -1, -1
	crop := CanCropWallpaper()
	build := func(i int) {
		e := &a.state.History[i]
		ui.Column(c).Fill().Radius(12).Material(glassPane).Clip().Children(func() {
			var img ui.Element
			if bm := a.thumb(e.Path); bm != nil {
				img = ui.Image(c, bm).FillWidth().AspectRatio(imgAspect).Fit(ui.Cover).Cursor(ui.CursorPointer)
			} else {
				img = ui.Box(c).FillWidth().AspectRatio(imgAspect).Background(cCanvas).Cursor(ui.CursorPointer)
			}
			dragged := a.dragPan(img)
			if img.Clicked() && !dragged {
				a.previewPath = e.Path
				a.previewOpen = true
				a.previewZoom = 1
				a.previewOff = ui.Point{}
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
				ui.Column(c).Gap(6).Padding(8, 0, 0).Children(func() {
					ui.Row(c).Gap(6).Children(func() {
						if glassPrimary(c, tr("Set as wallpaper")).Grow(1).Clicked() {
							setIdx = i
						}
						if crop && glassButton(c, tr("Crop")).Clicked() {
							cropIdx = i
						}
					})
					ui.Row(c).Gap(6).Children(func() {
						if glassButton(c, tr("Save")).Grow(1).Clicked() {
							saveIdx = i
						}
						if glassButton(c, tr("Open Link")).Grow(1).Clicked() {
							linkIdx = i
						}
					})
				})
			})
		})
	}
	ui.Grid(c).Columns(cols).Gap(c.Theme().Space(2)).Children(func() {
		for i := range a.state.History {
			build(i)
		}
	})
	if cropIdx >= 0 {
		if err := CropAndSetWallpaper(a.state.History[cropIdx].Path); err != nil {
			a.status = tr("Failed") + ": " + err.Error()
		}
	}
	if setIdx >= 0 {
		e := a.state.History[setIdx]
		_ = SetWallpaperAll(e.Path, a.state.General.ScalingMode)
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

// bgPath is the image behind the glass:
//
//	the system wallpaper when it can be read, else the newest wallpaper the app itself applied.
func (a *app) bgPath() string {
	if p := systemWallpaperPath(); p != "" {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	if len(a.state.History) > 0 {
		if p := a.state.History[0].Path; p != "" {
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
	}
	return ""
}

// backdrop decodes the wallpaper under the window. Unlike bitmap, the cache is
// keyed by file identity (path, size, mtime), since a wallpaper path can be
// rewritten in place: slideshows keep rewriting TranscodedWallpaper. The
// previous image stays up while the new one decodes.
func (a *app) backdrop(path string, maxSide int) *ui.Bitmap {
	st, err := os.Stat(path)
	if err != nil {
		return a.bgBm
	}
	key := fmt.Sprintf("%d:%s:%d:%d", maxSide, path, st.Size(), st.ModTime().UnixNano())
	if key == a.bgKey || key == a.bgWant || key == a.bgBad {
		return a.bgBm
	}
	a.bgWant = key
	go func() {
		var failedKey string
		data, err := os.ReadFile(path)
		if err != nil {
			failedKey = key
		} else if bm, derr := ui.DecodeBitmapScaled(data, maxSide); derr != nil {
			failedKey = key
		} else {
			a.win.Update(func() {
				a.bgKey, a.bgBm = key, bm
				if a.bgWant == key {
					a.bgWant = ""
				}
			})
			return
		}
		a.win.Update(func() {
			a.bgBad = failedKey
			if a.bgWant == key {
				a.bgWant = ""
			}
		})
	}()
	return a.bgBm
}

// bitmap decodes the image off the UI thread at the given max side,
// caching by (path, maxSide) so preview (2560) and thumbs (480) do not clash.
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
