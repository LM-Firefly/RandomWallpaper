package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Log levels, matching the settings' log-level value.
const (
	lvlSilent = 0
	lvlError  = 1
	lvlWarn   = 2
	lvlInfo   = 3
	lvlDebug  = 4
)

var (
	logMu    sync.Mutex
	logLevel = lvlWarn
	logFile  string
)

func setLogLevel(n int) {
	logMu.Lock()
	defer logMu.Unlock()
	if n < lvlSilent || n > lvlDebug {
		n = lvlWarn
	}
	logLevel = n
}

func logPath() string {
	if logFile == "" {
		logFile = filepath.Join(filepath.Dir(storePath()), "random-wallpaper.log")
	}
	return logFile
}

func logAt(level int, tag, format string, args ...interface{}) {
	logMu.Lock()
	defer logMu.Unlock()
	if logLevel == lvlSilent || level > logLevel {
		return
	}
	name := map[int]string{lvlError: "ERROR", lvlWarn: "WARN", lvlInfo: "INFO", lvlDebug: "DEBUG"}[level]
	line := fmt.Sprintf("%s [%s] %s: %s\n", time.Now().Format("2006-01-02 15:04:05"), name, tag, fmt.Sprintf(format, args...))
	p := logPath()
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	if st, err := os.Stat(p); err == nil && st.Size() > 2*1024*1024 {
		_ = os.WriteFile(p, nil, 0o644)
	}
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString(line)
}

func logError(tag, format string, args ...interface{}) { logAt(lvlError, tag, format, args...) }
func logWarn(tag, format string, args ...interface{})  { logAt(lvlWarn, tag, format, args...) }
func logInfo(tag, format string, args ...interface{})  { logAt(lvlInfo, tag, format, args...) }
func logDebug(tag, format string, args ...interface{}) { logAt(lvlDebug, tag, format, args...) }
