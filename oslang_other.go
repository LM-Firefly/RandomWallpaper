//go:build !windows && !android

package main

import "os"

func osLang() string {
	for _, k := range []string{"LANG", "LC_ALL", "LC_MESSAGES"} {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return ""
}
