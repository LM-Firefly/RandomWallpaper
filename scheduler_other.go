//go:build !android

package main

// The desktop keeps its in-process timer; there is no system-scheduled work.
func (a *app) registerBackgroundFetch() {}

func syncBackgroundFetch(GeneralSettings) {}

// The desktop has no wakeup alarm to read a trigger from.
func consumeAlarmTrigger() bool { return false }
