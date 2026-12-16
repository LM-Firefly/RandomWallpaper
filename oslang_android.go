//go:build android

package main

import "github.com/egoist/mygo"

// Android sets no LANG in an app's environment: the system's language comes
// from the host's locale list, which mygo reports.
func osLang() string {
	if langs := mygo.App.PreferredLanguages(); len(langs) > 0 {
		return langs[0]
	}
	return ""
}
