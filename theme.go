package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/egoist/mygo/ui"
)

// applyTheme wires the user's font family / size into the MyGo theme.
func (a *app) applyTheme(c *ui.Context) {
	t := *c.Theme()
	t.FontSize = float32(a.state.General.FontSize)
	fam := strings.Trim(strings.TrimSpace(a.state.General.FontFamily), "'\"")
	if fam != "" {
		if !a.fonts[fam] {
			if data := loadSystemFont(fam); data != nil {
				if err := ui.RegisterFont(data, fam); err == nil {
					a.fonts[fam] = true
				}
			}
		}
		if a.fonts[fam] {
			t.Font = fam
		}
	} else {
		t.Font = ""
	}
	c.SetTheme(&t)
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
