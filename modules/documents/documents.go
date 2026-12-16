// Package documents is a native module: it adds the app's private directories to the system's file manager,
// where its log and cached wallpapers can be browsed and copied out.
package documents

// Documents shows the app's directories to the system's file manager.
//
//mygo:native
type Documents interface {
	// Roots returns the directories the file manager shows, for the app to log where they are.
	Roots() ([]string, error)
}
