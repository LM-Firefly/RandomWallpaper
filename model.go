package main

// Data model, JSON-compatible with the previous store file.

type SourceType int

const (
	SrcUnsplash SourceType = iota
	SrcWallhaven
	SrcReddit
	SrcGenericJSON
	SrcLocalFolder
	SrcStaticURL
	SrcPalaceMuseum
	SrcWallHere
	SrcWallhalla
	SrcPexels
)

func (s SourceType) Label() string {
	return [...]string{"Unsplash", "Wallhaven", "Reddit", "Generic JSON", "Local Folder", "Static URL", "故宫博物院", "WallHere", "Wallhalla", "Pexels"}[s]
}

func AllSourceTypes() []SourceType {
	return []SourceType{SrcUnsplash, SrcWallhaven, SrcReddit, SrcGenericJSON, SrcLocalFolder, SrcStaticURL, SrcPalaceMuseum, SrcWallHere, SrcWallhalla, SrcPexels}
}

type SourceMeta struct {
	ID            string                 `json:"id"`
	Type          SourceType             `json:"type"`
	Name          string                 `json:"name"`
	Enabled       bool                   `json:"enabled"`
	BlockedImages []string               `json:"blockedImages"`
	Config        map[string]interface{} `json:"config"`
}

type SourceInfo struct {
	Author           *string `json:"author"`
	AuthorURL        *string `json:"authorUrl"`
	Source           *string `json:"source"`
	SourceURL        *string `json:"sourceUrl"`
	ImageDownloadURL string  `json:"imageDownloadUrl"`
	ImageLinkURL     *string `json:"imageLinkUrl"`
}

type HistoryEntry struct {
	Timestamp int64      `json:"timestamp"`
	ID        string     `json:"id"`
	Name      *string    `json:"name"`
	Path      string     `json:"path"`
	Source    SourceInfo `json:"source"`
}

type GeneralSettings struct {
	HistoryLength      int    `json:"history-length"`
	FetchOnStartup     bool   `json:"fetch-on-startup"`
	AutoFetch          bool   `json:"auto-fetch"`
	Minutes            int    `json:"minutes"`
	Hours              int    `json:"hours"`
	TimerLastTrigger   int64  `json:"timer-last-trigger"`
	ChangeType         int    `json:"change-type"`
	ScalingMode        string `json:"scaling-mode"`
	LogLevel           int    `json:"log-level"`
	ShowNotifications  bool   `json:"show-notifications"`
	FavoritesFolder    string `json:"favorites-folder"`
	GeneralPostCommand string `json:"general-post-command"`
	MultipleDisplays   bool   `json:"multiple-displays"`
	SyncLockScreen     bool   `json:"sync-lock-screen"`
	StartWithWindows   bool   `json:"start-with-windows"`
	StartMinimized     bool   `json:"start-minimized"`
	Language           string `json:"language"`
	FontFamily         string `json:"font-family"`
	FontSize           int    `json:"font-size"`
}

func DefaultGeneral() GeneralSettings {
	return GeneralSettings{
		HistoryLength: 5, Minutes: 30, Hours: 1, ScalingMode: "fill",
		LogLevel: 2, Language: "auto", FontSize: 14,
	}
}

type PersistedState struct {
	General GeneralSettings `json:"general"`
	Sources []SourceMeta    `json:"sources"`
	History []HistoryEntry  `json:"history"`
}

func cfgStr(cfg map[string]interface{}, key, def string) string {
	if v, ok := cfg[key].(string); ok && v != "" {
		return v
	}
	return def
}
func cfgBool(cfg map[string]interface{}, key string, def bool) bool {
	if v, ok := cfg[key].(bool); ok {
		return v
	}
	return def
}
func cfgInt(cfg map[string]interface{}, key string, def int) int {
	switch v := cfg[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	}
	return def
}
