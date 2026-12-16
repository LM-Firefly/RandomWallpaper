package main

import (
	"strings"
)

var locale = "en"

func setLocale(pref string) {
	switch pref {
	case "en", "zh-CN", "de":
		locale = pref
	default:
		lang := strings.ToLower(osLang())
		switch {
		case strings.HasPrefix(lang, "zh"):
			locale = "zh-CN"
		case strings.HasPrefix(lang, "de"):
			locale = "de"
		default:
			locale = "en"
		}
	}
}

func tr(key string) string {
	if locale == "zh-CN" {
		if v, ok := zh[key]; ok {
			return v
		}
	}
	if locale == "de" {
		if v, ok := de[key]; ok {
			return v
		}
	}
	return key
}

var zh = map[string]string{
	"General": "常规", "Wallpaper Sources": "壁纸来源", "History": "历史",
	"Request New Wallpaper": "获取新壁纸", "Settings": "设置", "Quit": "退出",
	"Open Save Folder": "打开保存文件夹", "Clear History": "清空历史", "Browse": "浏览",
	"Add Source": "添加来源", "Edit": "编辑", "Delete": "删除", "Save": "保存",
	"Set as wallpaper": "设为壁纸", "Open Link": "打开链接", "Crop": "裁剪",
	"Drag or pinch to choose the visible area": "拖动或双指缩放，选择屏幕显示的范围",
	"Wallpaper": "壁纸", "Auto-Fetching": "自动获取", "Startup": "启动",
	"Notifications & Logs": "通知与日志", "Appearance": "外观", "About": "关于",
	"Scaling mode": "缩放模式", "Fill": "填充", "Fit": "适应", "Stretch": "拉伸",
	"Tile": "平铺", "Center": "居中", "Span across monitors": "跨屏显示",
	"Different wallpaper per monitor": "每个显示器使用不同壁纸",
	"Also set as lock screen wallpaper": "同时设为锁屏壁纸",
	"Post-apply command (PowerShell)":   "应用后命令（PowerShell）",
	"History length":                   "历史长度",
	"Save-for-later folder":            "收藏文件夹",
	"Auto-fetch enabled":               "启用自动获取",
	"Hours":                            "小时", "Minutes": "分钟",
	"Fetch on startup":                 "启动时获取",
	"Start with Windows":               "随 Windows 启动",
	"Start on boot":                    "开机自启",
	"Start minimized to tray":          "启动时最小化到托盘",
	"Show notifications":               "显示通知",
	"Log level":                        "日志级别",
	"Silent":                           "静默", "Error": "错误", "Warn": "警告", "Info": "信息", "Debug": "调试",
	"Language": "语言", "Auto (system)": "自动（系统）",
	"Font size": "字号", "Custom font family": "自定义字体",
	"Version": "版本", "Data folder": "数据文件夹",
	"Check for updates": "检查更新", "Checking…": "检查中…",
	"Up to date": "已是最新版本", "New version available": "发现新版本",
	"Prerelease": "预发布", "Open release page": "打开发布页",
	"Update check failed": "检查更新失败", "Failed": "失败",
	"History cleared.": "历史已清空。",
	"Delete all cached wallpapers?": "删除所有缓存的壁纸？",
	"No wallpapers in the history yet.": "历史里还没有壁纸。",
	"No sources configured yet.": "尚未配置壁纸来源。",
	"Enabled": "启用", "Name": "名称", "Type": "类型",
	"Idle": "空闲", "Fetching…": "获取中…",
	"Close": "关闭",
	"Increase": "增加", "Decrease": "减少",
	"Wallpaper set wider for scrolling": "壁纸已按屏幕加宽一档设置，支持滚动的桌面可左右滑动",
	"Background switching runs at most once every 15 minutes; the system may delay it to save power.": "后台切换最多每 15 分钟一次；系统可能为省电推迟执行。",
	"Allow this app to run in the background so switching happens on time.": "请允许本应用在后台运行，切换才能按时进行。",
	"Device": "设备", "Desktop": "电脑", "Phone": "手机",
}

var de = map[string]string{
	"General": "Allgemein", "Wallpaper Sources": "Hintergrundquellen", "History": "Verlauf",
	"Request New Wallpaper": "Neuen Hintergrund laden", "Quit": "Beenden",
	"Open Save Folder": "Speicherordner öffnen", "Clear History": "Verlauf löschen",
	"Browse": "Durchsuchen", "Add Source": "Quelle hinzufügen", "Edit": "Bearbeiten",
	"Delete": "Löschen", "Save": "Speichern", "Set as wallpaper": "Als Hintergrund setzen",
	"Open Link": "Link öffnen", "Crop": "Zuschneiden", "About": "Über", "Version": "Version",
	"Drag or pinch to choose the visible area": "Ziehen oder zoomen, um den sichtbaren Bereich zu wählen",
	"Data folder": "Datenordner", "Check for updates": "Nach Updates suchen",
	"Up to date": "Aktuell", "New version available": "Neue Version verfügbar",
	"Open release page": "Release-Seite öffnen", "Update check failed": "Update-Prüfung fehlgeschlagen",
	"Failed": "Fehlgeschlagen", "Language": "Sprache", "Auto (system)": "Automatisch (System)",
	"Start on boot": "Beim Systemstart starten",
	"Close": "Schließen",
	"Increase": "Erhöhen", "Decrease": "Verringern",
	"Wallpaper set wider for scrolling": "Hintergrund breiter für Scrollen eingestellt",
	"Background switching runs at most once every 15 minutes; the system may delay it to save power.": "Hintergrundwechsel läuft höchstens alle 15 Minuten; das System kann ihn zum Stromsparen verzögern.",
	"Allow this app to run in the background so switching happens on time.": "Erlauben Sie dieser App Hintergrundaktivität, damit der Wechsel pünktlich läuft.",
	"Device": "Gerät", "Desktop": "Desktop", "Phone": "Handy",
}
