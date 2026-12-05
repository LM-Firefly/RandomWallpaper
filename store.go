package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const identifier = "firefly.randomwallpaper"

func exeDir() string {
	p, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(p)
}

// portableDataDir returns <exe>/data when present (portable mode).
func portableDataDir() string {
	d := filepath.Join(exeDir(), "data")
	if st, err := os.Stat(d); err == nil && st.IsDir() {
		return d
	}
	return ""
}

func storePath() string {
	if d := portableDataDir(); d != "" {
		return filepath.Join(d, "random-wallpaper.json")
	}
	base, err := os.UserConfigDir() // %APPDATA% on Windows
	if err != nil {
		base = "."
	}
	return filepath.Join(base, identifier, "random-wallpaper.json")
}

func cacheDir() string {
	root := portableDataDir()
	if root == "" {
		base, err := os.UserCacheDir() // %LOCALAPPDATA% on Windows
		if err != nil {
			base = "."
		}
		root = filepath.Join(base, identifier)
	}
	d := filepath.Join(root, "wallpapers")
	_ = os.MkdirAll(d, 0o755)
	return d
}

func defaultFavoritesDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, "Pictures", "RandomWallpaper")
}

func loadState() PersistedState {
	st := PersistedState{General: DefaultGeneral()}
	data, err := os.ReadFile(storePath())
	if err != nil {
		return st
	}
	var wrap struct {
		State PersistedState `json:"state"`
	}
	if err := json.Unmarshal(data, &wrap); err != nil {
		return st
	}
	s := wrap.State
	if s.General.ScalingMode == "" {
		s.General = DefaultGeneral()
	}
	if s.General.HistoryLength == 0 {
		s.General.HistoryLength = 5
	}
	if s.General.FontSize == 0 {
		s.General.FontSize = 14
	}
	if s.General.Language == "" {
		s.General.Language = "auto"
	}
	return s
}

func saveState(s PersistedState) error {
	p := storePath()
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	data, err := json.MarshalIndent(struct {
		State PersistedState `json:"state"`
	}{s}, "", "  ")
	if err != nil {
		logWarn("store", "marshal: %v", err)
		return err
	}
	if err := os.WriteFile(p, data, 0o644); err != nil {
		logWarn("store", "write: %v", err)
		return err
	}
	return nil
}
