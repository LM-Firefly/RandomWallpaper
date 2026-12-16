//go:build android

package main

import doc "github.com/lmfirefly/randomwallpaper/modules/documents"

// documentsRoots lists the app directories the system file manager shows: the
// documents native module's DocumentsProvider serves them, so the log and the
// cached wallpapers can be read and copied out without adb.
func documentsRoots() []string {
	d, err := doc.NewDocuments()
	if err != nil {
		logWarn("documents", "android module: %v", err)
		return nil
	}
	roots, err := d.Roots()
	if err != nil {
		logWarn("documents", "roots: %v", err)
		return nil
	}
	return roots
}
