//go:build !android

package main

// The desktop's folders are already open to a file manager.
func documentsRoots() []string { return nil }
