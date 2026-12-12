package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/egoist/mygo/ui"
)

// themeKey is what the theme depends on: compare by value so the Watch only reapplies when the font settings really change.
type themeKey struct {
	size int
	fam  string
}

// applyThemeEffect wires the user's font family / size into the MyGo theme, following the settings as they change.
// SetThemes keeps the window on the system's light/dark appearance; SetTheme would pin it.
func (a *app) applyThemeEffect() {
	ui.Watch(func() themeKey {
		return themeKey{
			size: a.g.fontSize.Get(),
			fam:  strings.Trim(strings.TrimSpace(a.g.fontFamily.Get()), "'\""),
		}
	}, func(k, _ themeKey) {
		c := ui.Current()
		if k.fam != "" && !a.fonts[k.fam] {
			if data := loadSystemFont(k.fam); data != nil {
				if err := ui.RegisterFont(data, k.fam); err == nil {
					a.fonts[k.fam] = true
				}
			}
		}
		light := *ui.LightTheme()
		dark := *ui.DarkTheme()
		for _, t := range []*ui.Theme{&light, &dark} {
			t.FontSize = float32(k.size)
			t.Font = ""
			if k.fam != "" && a.fonts[k.fam] {
				t.Font = k.fam
			}
		}
		c.SetThemes(&light, &dark)
	})
}

func loadSystemFont(name string) []byte {
	stems := []string{name, strings.ReplaceAll(name, " ", ""), strings.ReplaceAll(name, " ", "-")}
	var bases []string
	switch runtime.GOOS {
	case "windows":
		bases = []string{`C:\Windows\Fonts`}
		if home, err := os.UserHomeDir(); err == nil {
			bases = append(bases, filepath.Join(home, "AppData", "Local", "Microsoft", "Windows", "Fonts"))
		}
	case "android":
		bases = []string{"/system/fonts", "/system/font"}
	default:
		bases = []string{"/usr/share/fonts", "/usr/local/share/fonts"}
		if home, err := os.UserHomeDir(); err == nil {
			bases = append(bases, filepath.Join(home, ".local", "share", "fonts"))
		}
	}
	for _, stem := range stems {
		for _, ext := range []string{".ttf", ".ttc", ".otf"} {
			for _, base := range bases {
				if data, err := os.ReadFile(filepath.Join(base, stem+ext)); err == nil {
					return data
				}
			}
		}
	}
	return nil
}
