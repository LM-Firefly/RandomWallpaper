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
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	// Registers the WebP decoder for ui.DecodeBitmapScaled: it decodes through image.Decode, and sources hand out .webp files.
	_ "golang.org/x/image/webp"
)

var (
	cCard   = style.Hex("#fbfcfd")
	cCanvas = style.Hex("#f2f3f5")
	cBorder = style.Hex("#e4e7eb")
	cInk    = style.Hex("#24292f")
	cGray   = style.Hex("#6a737d")
	cBlue   = style.Hex("#3b82f6")
	cRed    = style.Hex("#e5484d")
)

// previewState is the wallpaper the preview shows, nil while it is closed.
type previewState struct{ Path string }

func (a *app) view() {
	c := ui.Current()
	a.size = c.Size()
	a.watchSettings()
	a.applyThemeEffect()
	a.watchLanguage()
	a.watchAutostart()
	a.watchPreview()
	root := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(cCanvas)).Draw(func(p *ui.Painter, r ui.Rect) {
		// The wallpaper sits under everything so the glass bars and popups have something to frost; a wash keeps the light theme readable.
		if bm := a.bg.Peek(); bm != nil {
			p.Image(bm, r, ui.Cover)
			p.Fill(r, style.RGBA(255, 255, 255, 0.06), 0)
		}
	})
	ui.Effect(func() {
		a.bg.Get()
		root.Repaint()
	})
	a.refreshBackdrop()
	root.Children(func() {
		ui.Dynamic(func() {
			a.langVer.Get()
			// The bars float over the content, which scrolls under their glass.
			// A pressed drag on what does not take the press itself — cards, texts, the gaps between them — pans the page, so the touchpad's tap-drag scrolls as two fingers do.
			page := ui.ScrollView().Style(style.Grow(1), style.Padding(76, 24, 52, 24), style.Gap(16)).ScrollbarInsets(style.Edges{Top: 76, Bottom: 52}).TrackScroll(a.page)
			a.dragScroll(page)
			page.Children(func() {
				ui.DynamicOn(a.tab.Get, func(tab int) {
					switch tab {
					case 0:
						a.general()
					case 1:
						a.sourcesPage()
					default:
						a.historyPage()
					}
				})
			})
			ui.Row().Style(style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Justify(style.Center), style.Padding(10, 16)).Material(glassPane).Children(func() {
				ui.Tabs(a.tab, tr("General"), tr("Wallpaper Sources"), tr("History"))
			})
			ui.Row().Style(style.Position(style.Absolute), style.Left(0), style.Right(0), style.Bottom(0), style.Padding(8, 16)).Material(glassPane).Children(func() {
				ui.Text(a.status).Style(style.FontSize(13), style.TextColor(cGray))
			})
		})
		a.editorDialog()
		a.previewDialog()
	})
}

// watchSettings keeps the persisted state in step with the settings signals the view edits.
func (a *app) watchSettings() {
	ui.Effect(func() {
		// Read each setting so a change of any one syncs them all.
		a.g.scaling.Get()
		a.g.multiDisplay.Get()
		a.g.syncLock.Get()
		a.g.postCommand.Get()
		a.g.histLen.Get()
		a.g.favFolder.Get()
		a.g.autoFetch.Get()
		a.g.hours.Get()
		a.g.minutes.Get()
		a.g.fetchStartup.Get()
		a.g.startWithWin.Get()
		a.g.startMin.Get()
		a.g.fontSize.Get()
		a.g.fontFamily.Get()
		a.g.notify.Get()
		a.g.logLevel.Get()
		a.g.language.Get()
		a.syncGeneral()
		setLogLevel(a.state.General.LogLevel)
		a.maybeSave()
	})
}

// syncGeneral copies the settings signals into the state, which the background work reads; it is called on the UI thread.
func (a *app) syncGeneral() {
	g := &a.state.General
	g.ScalingMode = a.g.scaling.Peek()
	g.MultipleDisplays = a.g.multiDisplay.Peek()
	g.SyncLockScreen = a.g.syncLock.Peek()
	g.GeneralPostCommand = a.g.postCommand.Peek()
	g.HistoryLength = a.g.histLen.Peek()
	g.FavoritesFolder = a.g.favFolder.Peek()
	g.AutoFetch = a.g.autoFetch.Peek()
	g.Hours = a.g.hours.Peek()
	g.Minutes = a.g.minutes.Peek()
	g.FetchOnStartup = a.g.fetchStartup.Peek()
	g.StartWithWindows = a.g.startWithWin.Peek()
	g.StartMinimized = a.g.startMin.Peek()
	g.FontSize = a.g.fontSize.Peek()
	g.FontFamily = a.g.fontFamily.Peek()
	g.ShowNotifications = a.g.notify.Peek()
	g.LogLevel = a.g.logLevel.Peek()
	g.Language = a.g.language.Peek()
}

// watchLanguage retranslates the view as the language setting changes.
func (a *app) watchLanguage() {
	first := true
	ui.Watch(a.g.language.Get, func(v, _ string) {
		if first {
			first = false
			return
		}
		setLocale(v)
		a.langVer.Update(func(n int) int { return n + 1 })
	})
}

// watchAutostart registers or unregisters the app with the system as the setting changes.
func (a *app) watchAutostart() {
	first := true
	ui.Watch(a.g.startWithWin.Get, func(v, _ bool) {
		if first {
			first = false
			return
		}
		_ = setAutostart(v)
	})
}

// watchPreview puts zoom and pan back as the preview closes.
func (a *app) watchPreview() {
	ui.Watch(a.preview.Get, func(v, _ *previewState) {
		if v == nil {
			a.previewZoom.Set(1)
			a.previewOff.Set(ui.Point{})
		}
	})
}

// glassPane is the frosted pane of cards and bars.
// The material already frosts and lightens what is under it; a light tint only keeps the pane a step lighter than the canvas it lies on.
// Clarity lets wallpaper color read through a card's frost, so the glass controls on it have something to show through;
// bars stay under its 100-DIP threshold and keep the measured material.
var glassPane = glass.Glass{Tint: style.RGBA(255, 255, 255, 0.12), Clarity: 0.5}

// glassModal is the pane of dialogs: a heavier frost than the cards', since without Clarity a pane keeps the Regular material however large.
// It keeps a form's text readable over the dimmed wallpaper, while the Clear controls on it still have something to show through.
var glassModal = glass.Glass{Tint: style.RGBA(255, 255, 255, 0.16)}

func card(title string, body func()) {
	ui.Column().Style(style.Padding(16), style.Gap(10), style.Radius(12)).Material(glassPane).Children(func() {
		if title != "" {
			ui.Text(title).Style(style.FontSize(13), style.FontWeight(style.Bold), style.TextColor(cGray))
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
	glassCtl   = glass.Glass{Style: glass.Clear, Tint: style.RGBA(255, 255, 255, 0.18), Interactive: true}
	glassField = glass.Glass{Style: glass.Clear, Tint: style.RGBA(255, 255, 255, 0.12)}
	// glassRequest sits on the wallpaper itself, so it is Regular, the material that keeps its label readable over anything:
	//  in dark mode it tones a bright picture down to mid gray under the white label, where Clear would leave the label on whatever shows through.
	glassRequest = glass.Glass{Tint: style.RGBA(255, 255, 255, 0.18), Interactive: true}
)

// The glass controls clear the style's border: a material paints where the background would and the border over it, so the theme's solid BorderColor would ring the material's own lit rim.
func glassButton(label string) ui.Element {
	return ui.Button(label).Style(style.BorderWidth(0)).Material(glassCtl)
}

func glassPrimary(label string) ui.Element {
	// A translucent tint keeps the glass visible through a prominent button.
	// BorderWidth(0) also clears the border of the faded style an inactive window draws it with.
	tint := style.Palette.Accent
	tint.A = 150
	return ui.PrimaryButton(label).Style(style.BorderWidth(0)).Material(glass.Glass{Style: glass.Clear, Tint: tint, Interactive: true})
}

func glassInput(value *ui.Signal[string]) ui.Element {
	in := ui.TextInput(value)
	in.Style(style.BorderWidth(0))
	in.Material(glassField)
	return in.Element
}

// glassSelect is Select with the trigger and its option popup frosted: the themed popup is an opaque panel, so both are rebuilt here.
func glassSelect[T comparable](selected *ui.Signal[T], options []T, label func(T) string) ui.Element {
	sel := ui.SelectBase(selected)
	b := sel.Trigger
	b.Style(
		style.Padding(6, 14), style.Radius(6),
		style.Justify(style.SpaceBetween), style.MinWidth(140),
	)
	b.Material(glassCtl)
	b.Children(func() {
		ui.Text(func() string { return label(selected.Get()) }).Style(style.SingleLine(true))
		selectChevron(style.Palette.TextMuted)
	})
	sel.Popup(func(panel ui.Element) {
		panel.Style(
			style.MarginTop(4), style.Padding(4), style.Radius(8),
			style.Shadow(style.BoxShadow{Y: 6, Blur: 20, Color: style.RGBA(0, 0, 0, 0.18)}),
		)
		panel.Material(glassPane)
		for _, opt := range options {
			item := sel.Item(opt)
			item.Style(
				style.Padding(6, 10), style.Radius(6),
				style.Focused(style.Background(style.Palette.Accent), style.TextColor(style.Palette.AccentText)),
				style.Checked(style.Background(style.Palette.Surface)),
			)
			item.Children(func() { ui.Text(label(opt)).Style(style.SingleLine(true)) })
		}
	})
	return b
}

func selectChevron(color style.Color) {
	ui.Box().Style(style.Width(10), style.Height(10), style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		var path ui.Path
		path.MoveTo(r.X+r.W*0.1, r.Y+r.H*0.3).LineTo(r.X+r.W*0.5, r.Y+r.H*0.7).LineTo(r.X+r.W*0.9, r.Y+r.H*0.3)
		p.StrokePath(&path, 1.5, color)
	})
}

func clampF(v, lo, hi float32) float32 {
	return min(max(v, lo), hi)
}

// dragPans reports whether a pressed drag pans the page: on the desktop the touchpad's tap-drag scrolls it,
// while Android's fingers pan natively already, and a draggable element would take them from the scroll container instead (touch.go's dragsPress).
func dragPans() bool { return runtime.GOOS != "android" }

// panStart begins a press that may pan the page.
func (a *app) panStart(ev ui.PointerEvent) {
	a.panning = dragPans() && ev.Button == 0
	a.panFrom = a.page.Y()
	a.panDy = 0
	a.panLastY = ev.Y
}

// panMove pans the page by how far the pressed pointer moved.
func (a *app) panMove(ev ui.PointerEvent) {
	if !a.panning {
		return
	}
	a.panDy += ev.Y - a.panLastY
	a.panLastY = ev.Y
	a.page.ScrollTo(0, clampF(a.panFrom-a.panDy, 0, a.page.MaxY()))
}

// panStop ends a pressed drag.
func (a *app) panStop() { a.panning = false }

// dragged tells whether the current press moved far enough to be a drag, whose release clicks nothing.
func (a *app) dragged() bool { return a.panDy > 3 || a.panDy < -3 }

// dragScroll pans the page by a drag the scroll container carries, which starts on what in it does not take the press itself.
func (a *app) dragScroll(page ui.Element) {
	if !dragPans() {
		return
	}
	page.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			a.panStart(ev)
		case ui.PointerMove:
			a.panMove(ev)
		case ui.PointerRelease, ui.PointerCancel:
			a.panStop()
		}
	})
}

// numberInput is NumberInput in the glass of the other controls:
//
//	a field that edits v between lo and hi as soon as what is typed is a number in range,
//	and steps it by one with the buttons beside it or the arrows.
func (a *app) numberInput(v *ui.Signal[int], lo, hi int) {
	text := ui.NewSignal(strconv.Itoa(v.Peek()))
	ui.Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
		in := glassInput(text)
		in.Style(style.Width(56))
		step := func(delta int) {
			v.Set(min(hi, max(lo, v.Peek()+delta)))
			text.Set(strconv.Itoa(v.Peek()))
		}
		in.OnChange(func() {
			if n, err := strconv.Atoi(strings.TrimSpace(text.Peek())); err == nil && n >= lo && n <= hi {
				v.Set(n)
			}
		})
		in.OnKey(func(ev ui.KeyEvent) bool {
			switch ev.Key {
			case ui.KeyUp:
				step(1)
				return true
			case ui.KeyDown:
				step(-1)
				return true
			}
			return false
		})
		// What is typed shows as the value it left once it loses the focus.
		in.OnFocusLeave(func() { text.Set(strconv.Itoa(v.Peek())) })
		btn := func(label string, inc bool) {
			b := glassButton(label).Style(style.Padding(4, 8)).Label(tr(map[bool]string{true: "Increase", false: "Decrease"}[inc]))
			if inc {
				b.Disabled(func() bool { return v.Get() >= hi })
			} else {
				b.Disabled(func() bool { return v.Get() <= lo })
			}
			b.OnClick(func() {
				if inc {
					step(1)
				} else {
					step(-1)
				}
			})
		}
		btn("−", false)
		btn("+", true)
	})
}

// field sizes a form control; narrow layouts stretch it to the card so the fixed desktop widths never overflow.
func (a *app) field(e ui.Element, w float32) ui.Element {
	return e.Style(style.Width(func() style.Length {
		if a.size.Get().Width < 560 {
			return style.Fill
		}
		return style.Px(w)
	}))
}

// row stacks the label above its control on phone-sized screens, and keeps them on one line with the label taking the room elsewhere.
func (a *app) row(label string, control func()) {
	ui.DynamicOn(func() bool { return a.size.Get().Width < 560 }, func(stack bool) {
		if stack {
			ui.Column().Style(style.Gap(4)).Children(func() {
				ui.Text(label).Style(style.FontSize(15), style.TextColor(cInk))
				control()
			})
			return
		}
		ui.Row().Style(style.Align(style.Center), style.Gap(12)).Children(func() {
			ui.Text(label).Style(style.FontSize(15), style.TextColor(cInk), style.Grow(1))
			control()
		})
	})
}

// rowInline keeps a compact control (switch, stepper) on the label's line at every width.
func rowInline(label string, control func()) {
	ui.Row().Style(style.Align(style.Center), style.Gap(12)).Children(func() {
		ui.Text(label).Style(style.FontSize(15), style.TextColor(cInk), style.Grow(1))
		control()
	})
}

func (a *app) general() {
	ui.Button(tr("Request New Wallpaper")).Style(style.Height(52), style.Radius(12), style.BorderWidth(0), style.Align(style.Center), style.Justify(style.Center), style.FontWeight(style.Bold)).Material(glassRequest).Disabled(a.fetching).OnClick(func() {
		a.spawnFetch()
	})
	card(tr("Wallpaper"), func() {
		a.row(tr("Scaling mode"), func() {
			modes := []string{"fill", "fit", "stretch", "tile", "center", "span"}
			if CanScrollWallpaper() {
				modes = append(modes, "scroll")
			}
			a.field(glassSelect(a.g.scaling, modes, func(s string) string { return s }), 220)
		})
		rowInline(tr("Different wallpaper per monitor"), func() {
			ui.Switch(a.g.multiDisplay, "")
		})
		rowInline(tr("Also set as lock screen wallpaper"), func() {
			ui.Switch(a.g.syncLock, "")
		})
		a.row(tr("Post-apply command (PowerShell)"), func() {
			a.field(glassInput(a.g.postCommand), 320)
		})
	})
	card(tr("History"), func() {
		rowInline(tr("History length"), func() { a.numberInput(a.g.histLen, 2, 50) })
		a.row(tr("Save-for-later folder"), func() {
			a.field(glassInput(a.g.favFolder), 280)
			glassButton(tr("Browse")).OnClick(func() {
				if p, err := pickFolder(); err == nil && p != "" {
					a.g.favFolder.Set(p)
				}
			})
		})
		ui.Row().Style(style.Justify(style.End), style.Gap(8)).Children(func() {
			glassButton(tr("Open Save Folder")).OnClick(func() {
				openPath(cacheDir())
			})
			glassButton(tr("Clear History")).Style(style.TextColor(cRed)).OnClick(func() {
				a.clearAsk.Set(true)
			})
		})
		ui.Show(a.clearAsk, func() {
			ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
				ui.Text(tr("Delete all cached wallpapers?")).Style(style.TextColor(cRed), style.Grow(1))
				glassButton(tr("Save")).OnClick(func() {
					a.clearAsk.Set(false)
				})
				glassButton(tr("Delete")).Style(style.TextColor(cRed)).OnClick(func() {
					a.clearAsk.Set(false)
					a.clearHistory()
				})
			})
		})
	})
	card(tr("Auto-Fetching"), func() {
		rowInline(tr("Auto-fetch enabled"), func() {
			ui.Switch(a.g.autoFetch, "")
		})
		rowInline(tr("Hours"), func() { a.numberInput(a.g.hours, 0, 23) })
		rowInline(tr("Minutes"), func() { a.numberInput(a.g.minutes, 1, 59) })
		rowInline(tr("Fetch on startup"), func() {
			ui.Switch(a.g.fetchStartup, "")
		})
	})
	card(tr("Startup"), func() {
		rowInline(tr("Start with Windows"), func() {
			ui.Switch(a.g.startWithWin, "")
		})
		rowInline(tr("Start minimized to tray"), func() {
			ui.Switch(a.g.startMin, "")
		})
	})
	card(tr("Appearance"), func() {
		rowInline(tr("Font size"), func() { a.numberInput(a.g.fontSize, 10, 24) })
		a.row(tr("Custom font family"), func() { a.field(glassInput(a.g.fontFamily), 320) })
	})
	card(tr("Notifications & Logs"), func() {
		rowInline(tr("Show notifications"), func() {
			ui.Switch(a.g.notify, "")
		})
		a.row(tr("Log level"), func() {
			names := []string{tr("Silent"), tr("Error"), tr("Warn"), tr("Info"), tr("Debug")}
			levels := make([]int, len(names))
			for i := range names {
				levels[i] = i
			}
			a.field(glassSelect(a.g.logLevel, levels, func(i int) string { return names[i] }), 220)
		})
		a.row(tr("Language"), func() {
			a.field(glassSelect(a.g.language, []string{"auto", "en", "zh-CN", "de"}, func(s string) string { return s }), 220)
		})
	})
	card(tr("About"), func() {
		a.row(tr("Version"), func() {
			ui.Text("v" + version).Style(style.TextColor(cGray))
			glassButton(tr("Check for updates")).Disabled(a.checking).OnClick(func() {
				a.spawnUpdateCheck()
			})
			ui.Show(func() bool { return a.releaseURL.Get() != "" }, func() {
				glassButton(tr("Open release page")).OnClick(func() {
					openPath(a.releaseURL.Peek())
				})
			})
		})
		a.row(tr("Data folder"), func() {
			d := portableDataDir()
			if d == "" {
				d = filepath.Dir(storePath())
			}
			ui.Text(d).Style(style.FontSize(13), style.TextColor(cGray))
		})
		ui.Show(func() bool { return a.updateMsg.Get() != "" }, func() {
			ui.Text(a.updateMsg).Style(style.FontSize(13), style.TextColor(cGray))
		})
	})
}

// srcEnabled is the switch state of the source with ID id, kept per ID so it survives its row being made anew.
func (a *app) srcEnabled(id string, on bool) *ui.Signal[bool] {
	if sig, ok := a.srcOn[id]; ok {
		return sig
	}
	sig := ui.NewSignal(on)
	a.srcOn[id] = sig
	return sig
}

// syncSources copies the sources' switch states into the state; it runs as the user turns one.
func (a *app) syncSources() {
	list := append([]SourceMeta(nil), a.sources.Peek()...)
	for i := range list {
		if sig, ok := a.srcOn[list[i].ID]; ok {
			list[i].Enabled = sig.Peek()
		}
	}
	a.sources.Set(list)
	a.state.Sources = list
	a.maybeSave()
}

// addSource saves the edited source into the list, replacing the one of the same ID.
func (a *app) addSource(d SourceMeta) {
	list := append([]SourceMeta(nil), a.sources.Peek()...)
	found := false
	for i := range list {
		if list[i].ID == d.ID {
			list[i] = d
			found = true
		}
	}
	if !found {
		list = append(list, d)
	}
	a.sources.Set(list)
	a.state.Sources = list
	if sig, ok := a.srcOn[d.ID]; ok {
		sig.Set(d.Enabled)
	}
	a.maybeSave()
}

// deleteSource removes the source with ID id.
func (a *app) deleteSource(id string) {
	var list []SourceMeta
	for _, s := range a.sources.Peek() {
		if s.ID != id {
			list = append(list, s)
		}
	}
	a.sources.Set(list)
	a.state.Sources = list
	delete(a.srcOn, id)
	a.maybeSave()
}

func sourceTypeLabels() []string {
	types := AllSourceTypes()
	labels := make([]string, len(types))
	for i, t := range types {
		labels[i] = t.Label()
	}
	return labels
}

func sourceTypeByLabel(label string) SourceType {
	for _, t := range AllSourceTypes() {
		if t.Label() == label {
			return t
		}
	}
	return SrcUnsplash
}

func (a *app) sourcesPage() {
	ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
		glassSelect(a.newType, sourceTypeLabels(), func(l string) string { return l }).Style(style.Grow(1))
		glassPrimary(tr("Add Source")).OnClick(func() {
			a.editing.Set(&SourceMeta{
				ID: fmt.Sprint(time.Now().UnixMilli()), Type: sourceTypeByLabel(a.newType.Peek()),
				Enabled: true, Config: map[string]interface{}{},
			})
		})
	})
	ui.Show(func() bool { return len(a.sources.Get()) == 0 && a.editing.Get() == nil }, func() {
		ui.Text(tr("No sources configured yet.")).Style(style.TextColor(cGray))
	})
	ui.For(a.sources, func(s SourceMeta) string { return s.ID }, func(s SourceMeta) {
		ui.Row().Style(style.Padding(12, 16), style.Gap(12), style.Align(style.Center), style.Radius(12)).Material(glassPane).Children(func() {
			ui.Switch(a.srcEnabled(s.ID, s.Enabled), "").OnChange(func() { a.syncSources() })
			ui.Column().Style(style.Grow(1), style.Gap(2)).Children(func() {
				ui.Text(s.Type.Label()).Style(style.FontSize(15), style.FontWeight(style.Bold), style.TextColor(cInk))
				sub := s.Name
				if sub == "" {
					sub = s.Type.Label()
				}
				ui.Text(sub).Style(style.FontSize(13), style.TextColor(cGray))
			})
			glassButton(tr("Edit")).OnClick(func() {
				cp := s
				cp.Enabled = a.srcEnabled(s.ID, s.Enabled).Peek()
				a.editing.Set(&cp)
			})
			glassButton(tr("Delete")).Style(style.TextColor(cRed)).OnClick(func() {
				a.deleteSource(s.ID)
			})
		})
	})
}

// editorDialog is the source editor, a dialog for the source being edited, while it is not nil.
func (a *app) editorDialog() {
	ui.DialogFor(a.editing, func(d *SourceMeta, panel ui.Element) {
		panel.Style(
			style.Padding(20), style.Gap(12), style.Radius(12),
			style.Background(style.RGBA(0, 0, 0, 0)), style.BorderWidth(0),
			style.MaxWidth(func() float32 { return a.size.Get().Width - 40 }),
			style.MaxHeight(func() float32 { return a.size.Get().Height - 40 }),
			style.Shadow(style.BoxShadow{Y: 12, Blur: 32, Color: style.RGBA(0, 0, 0, 0.18)}),
		).Material(glassModal)
		a.sourceEditor(d)
	})
}

func (a *app) sourceEditor(d *SourceMeta) {
	if d.Config == nil {
		d.Config = map[string]interface{}{}
	}
	name := ui.NewSignal(d.Name)
	typeLabel := ui.NewSignal(d.Type.Label())
	enabled := ui.NewSignal(d.Enabled)
	blocked := ui.NewSignal(joinStrings(d.BlockedImages, ", "))
	cfg := map[string]*ui.Signal[string]{}
	ui.Text(tr("Edit")).Style(style.FontSize(13), style.FontWeight(style.Bold), style.TextColor(cGray))
	a.row(tr("Name"), func() { a.field(glassInput(name), 320) })
	a.row(tr("Type"), func() {
		a.field(glassSelect(typeLabel, sourceTypeLabels(), func(l string) string { return l }), 220)
	})
	rowInline(tr("Enabled"), func() {
		ui.Switch(enabled, "")
	})
	ui.DynamicOn(typeLabel.Get, func(label string) {
		a.configEditor(d, sourceTypeByLabel(label), cfg)
	})
	a.row("Blocked images", func() { a.field(glassInput(blocked), 320) })
	ui.Row().Style(style.Justify(style.End), style.Gap(8)).Children(func() {
		glassButton(tr("Delete")).Style(style.TextColor(cRed)).OnClick(func() {
			a.deleteSource(d.ID)
			a.editing.Set(nil)
		})
		glassPrimary(tr("Save")).OnClick(func() {
			d2 := *d
			d2.Name = name.Peek()
			d2.Type = sourceTypeByLabel(typeLabel.Peek())
			d2.Enabled = enabled.Peek()
			conf := map[string]interface{}{}
			for k, v := range d.Config {
				conf[k] = v
			}
			for k, sig := range cfg {
				conf[k] = sig.Peek()
			}
			d2.Config = conf
			d2.BlockedImages = splitTrim(blocked.Peek())
			a.addSource(d2)
			a.editing.Set(nil)
		})
	})
}

// configEditor makes the fields of what the source type asks, each edited in a signal keyed by the config key.
func (a *app) configEditor(d *SourceMeta, t SourceType, sigs map[string]*ui.Signal[string]) {
	text := func(key, label, def string) *ui.Signal[string] {
		sig, ok := sigs[key]
		if !ok {
			sig = ui.NewSignal(cfgStr(d.Config, key, def))
			sigs[key] = sig
		}
		a.row(label, func() { a.field(glassInput(sig), 320) })
		return sig
	}
	switch t {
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
		folder := text("folder", "Folder", "")
		glassButton(tr("Browse")).OnClick(func() {
			if p, err := pickFolder(); err == nil && p != "" {
				folder.Set(p)
			}
		})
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
}

func (a *app) historyPage() {
	ui.Show(func() bool { return len(a.history.Get()) == 0 }, func() {
		ui.Text(tr("No wallpapers in the history yet.")).Style(style.TextColor(cGray))
	}, func() {
		// One card per row on phones: three columns leave the buttons no room.
		// The grid sits in the page's own scroll
		//  — an inner one would swallow the finger's drags
		//  — and on the desktop a drag over a card's image pans the page too, its release clicking nothing.
		ui.Box().Style(
			style.Gap(8),
			style.Columns(func() style.TrackList {
				cols := 3
				if a.size.Get().Width < 560 {
					cols = 1
				}
				return style.Repeat(cols, style.Fr(1))
			}),
		).Children(func() {
			ui.For(a.history, func(e HistoryEntry) string { return e.Path }, func(e HistoryEntry) {
				a.historyCard(e)
			})
		})
	})
}

func (a *app) historyCard(e HistoryEntry) {
	const imgAspect = 1 / 0.62
	bmSig := a.bm(e.Path, 480)
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Radius(12), style.Overflow(style.Clip)).Material(glassPane).Children(func() {
		img := ui.Box().Style(style.Width(style.Fill), style.AspectRatio(imgAspect), style.Overflow(style.Clip), style.Cursor(style.CursorPointer))
		// The image takes the press, as it is clickable: a drag over it pans the page, and its release clicks nothing then.
		img.OnClick(func() {
			if a.dragged() {
				return
			}
			a.previewZoom.Set(1)
			a.previewOff.Set(ui.Point{})
			a.preview.Set(&previewState{Path: e.Path})
		})
		img.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				a.panStart(ev)
			case ui.PointerMove:
				a.panMove(ev)
			case ui.PointerRelease, ui.PointerCancel:
				a.panStop()
			}
		})
		img.Children(func() {
			ui.Show(func() bool { return bmSig.Get() != nil }, func() {
				ui.Image(bmSig.Peek()).Fit(ui.Cover).Style(style.Width(style.Fill), style.Height(style.Fill))
			}, func() {
				ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(cCanvas))
			})
		})
		ui.Column().Style(style.Padding(12), style.Gap(2)).Children(func() {
			src := ""
			if e.Source.Source != nil {
				src = *e.Source.Source
			}
			ui.Text(src).Style(style.FontSize(16), style.FontWeight(style.Bold), style.TextColor(cInk))
			ui.Text(time.UnixMilli(e.Timestamp).Format("2006/01/02 15:04:05")).Style(style.FontSize(13), style.TextColor(cGray))
			if e.Source.Author != nil {
				ui.Text("by "+*e.Source.Author).Style(style.FontSize(13), style.TextColor(cGray))
			}
			ui.Column().Style(style.Gap(6), style.Padding(8, 0, 0)).Children(func() {
				ui.Row().Style(style.Gap(6)).Children(func() {
					glassPrimary(tr("Set as wallpaper")).Style(style.Grow(1)).OnClick(func() {
						mode := a.g.scaling.Peek()
						_ = SetWallpaperAll(e.Path, mode)
						_ = SetPosition(mode)
						a.refreshBackdrop()
					})
					if CanCropWallpaper() {
						glassButton(tr("Crop")).OnClick(func() {
							if err := CropAndSetWallpaper(e.Path); err != nil {
								a.status.Set(tr("Failed") + ": " + err.Error())
								return
							}
							a.refreshBackdrop()
						})
					}
				})
				ui.Row().Style(style.Gap(6)).Children(func() {
					glassButton(tr("Save")).Style(style.Grow(1)).OnClick(func() {
						a.saveFavorite(e)
					})
					glassButton(tr("Open Link")).Style(style.Grow(1)).OnClick(func() {
						if u := e.Source.ImageLinkURL; u != nil {
							openPath(*u)
						}
					})
				})
			})
		})
	})
}

// saveFavorite copies a history image into the save-for-later folder.
func (a *app) saveFavorite(e HistoryEntry) {
	dir := a.g.favFolder.Peek()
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

// previewDialog shows the wallpaper full size, over the page.
func (a *app) previewDialog() {
	ui.DialogFor(a.preview, func(p *previewState, panel ui.Element) {
		bmSig := a.bm(p.Path, 2560)
		panel.Style(
			style.Padding(1), style.Radius(10), style.Background(cCard),
			// DialogFor's look caps panels at 560 wide; the preview viewport
			// needs the window's width.
			style.MaxWidth(style.Percent(100)),
			style.Shadow(style.BoxShadow{Y: 12, Blur: 32, Color: style.RGBA(0, 0, 0, 0.16)}),
		)
		ui.Show(func() bool { return bmSig.Get() != nil }, func() {
			a.previewView(bmSig.Peek())
		}, func() {
			ui.Column().Style(style.Align(style.Center)).Children(func() {
				ui.Text(tr("Fetching…")).Style(style.TextColor(cGray), style.Padding(60, 120))
				glassButton(tr("Close")).OnClick(func() {
					a.preview.Set(nil)
				})
			})
		})
	})
}

// previewView draws the decoded preview, with pinch or buttons zooming
// and a drag panning; the image grows over a fixed viewport that clips it.
func (a *app) previewView(bm *ui.Bitmap) {
	w, h := bm.Size()
	zoom := a.previewZoom
	off := a.previewOff
	// In portrait the preview takes the screen's own shape, like the wallpaper will; cover crops what does not fit, and pan and zoom reveal the rest.
	viewport := func() (vw, vh, fit float32) {
		s := a.size.Get()
		if s.Height > s.Width {
			vw, vh = s.Width*0.92, s.Height*0.92
			return vw, vh, max(vw/float32(w), vh/float32(h))
		}
		k := min(s.Width*0.86/float32(w), s.Height*0.82/float32(h), 1)
		return float32(w) * k, float32(h) * k, k
	}
	clampOff := func() {
		vw, vh, fit := viewport()
		iw, ih := float32(w)*fit*zoom.Peek(), float32(h)*fit*zoom.Peek()
		maxX, maxY := max(0, (iw-vw)/2), max(0, (ih-vh)/2)
		o := off.Peek()
		o.X = clampF(o.X, -maxX, maxX)
		o.Y = clampF(o.Y, -maxY, maxY)
		off.Set(o)
	}
	zoomBy := func(f float32) {
		zoom.Set(clampF(zoom.Peek()*f, 1, 6))
		clampOff()
	}
	view := ui.Box().Style(
		style.Width(func() style.Length { vw, _, _ := viewport(); return style.Px(vw) }),
		style.Height(func() style.Length { _, vh, _ := viewport(); return style.Px(vh) }),
		style.Radius(9), style.Overflow(style.Clip),
	)
	var last ui.Point
	pressed := false
	view.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			pressed = ev.Button == 0
			last = ui.Point{X: ev.X, Y: ev.Y}
		case ui.PointerMove:
			if !pressed {
				return
			}
			o := off.Peek()
			o.X += ev.X - last.X
			o.Y += ev.Y - last.Y
			last = ui.Point{X: ev.X, Y: ev.Y}
			off.Set(o)
			clampOff()
		case ui.PointerRelease, ui.PointerCancel:
			pressed = false
		}
	})
	view.OnPinch(func(pn ui.Pinch) {
		if pn.Scale > 0 {
			zoomBy(pn.Scale)
		}
	})
	view.Children(func() {
		ui.Watch(func() ui.Size { return a.size.Get() }, func(_, _ ui.Size) { clampOff() })
		ui.Image(bm).Fit(ui.Contain).Style(
			style.Width(func() float32 { _, _, f := viewport(); return float32(w) * f * zoom.Get() }),
			style.Height(func() float32 { _, _, f := viewport(); return float32(h) * f * zoom.Get() }),
			style.Position(style.Absolute),
			style.Left(func() float32 { vw, _, f := viewport(); return (vw-float32(w)*f*zoom.Get())/2 + off.Get().X }),
			style.Top(func() float32 { _, vh, f := viewport(); return (vh-float32(h)*f*zoom.Get())/2 + off.Get().Y }),
		)
		ui.Row().Style(style.Position(style.Absolute), style.Left(0), style.Right(0), style.Bottom(14), style.Justify(style.Center), style.Gap(8)).Children(func() {
			shade := style.RGBA(0, 0, 0, 0.25)
			sh := style.Shadow(style.BoxShadow{Y: 4, Blur: 12, Color: shade})
			glassButton("−").Style(sh).OnClick(func() { zoomBy(1 / 1.5) })
			glassButton("+").Style(sh).OnClick(func() { zoomBy(1.5) })
			glassButton(tr("Close")).Style(sh).OnClick(func() { a.preview.Set(nil) })
		})
	})
}

// bgPath is the image behind the glass:
//
//	the system wallpaper when it can be read, else the newest wallpaper the app itself applied.
func (a *app) bgPath() string {
	if p := systemWallpaperPath(); p != "" {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	if list := a.history.Peek(); len(list) > 0 {
		if p := list[0].Path; p != "" {
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
	}
	return ""
}

func readBitmap(path string, maxSide int) (*ui.Bitmap, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ui.DecodeBitmapScaled(data, maxSide)
}

// refreshBackdrop re-reads the wallpaper behind the glass. Unlike bm, the cache is keyed by file identity (path, size, mtime),
// since a wallpaper path can be rewritten in place: slideshows keep rewriting TranscodedWallpaper. The previous image stays up while the new one decodes.
func (a *app) refreshBackdrop() {
	path := a.bgPath()
	if path == "" {
		return
	}
	st, err := os.Stat(path)
	if err != nil {
		return
	}
	key := fmt.Sprintf("1920:%s:%d:%d", path, st.Size(), st.ModTime().UnixNano())
	if key == a.bgKey || key == a.bgWant || key == a.bgBad {
		return
	}
	a.bgWant = key
	go func() {
		bm, err := readBitmap(path, 1920)
		a.win.Update(func() {
			if a.bgWant == key {
				a.bgWant = ""
			}
			if err != nil {
				a.bgBad = key
				return
			}
			a.bgKey = key
			a.bg.Set(bm)
		})
	}()
}

// bm decodes the image off the UI thread at the given max side, caching by (path, maxSide) so preview (2560) and thumbs (480) do not clash; the signal wakes as it is ready.
func (a *app) bm(path string, maxSide int) *ui.Signal[*ui.Bitmap] {
	key := fmt.Sprintf("%d:%s", maxSide, path)
	if sig, ok := a.bms[key]; ok {
		return sig
	}
	sig := ui.NewSignal[*ui.Bitmap](nil)
	a.bms[key] = sig
	go func() {
		bm, err := readBitmap(path, maxSide)
		if err != nil {
			logWarn("ui", "decode %s: %v", path, err)
			return
		}
		a.win.Update(func() { sig.Set(bm) })
	}()
	return sig
}
