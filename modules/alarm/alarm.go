// Package alarm is a native module: it wakes the app on a schedule with the platform's alarm service,
// so a fetch runs on time even while the device sleeps.
package alarm

// Alarm schedules wakeups that start the app for a fetch, even in Doze.
//
//mygo:native
type Alarm interface {
	// Schedule sets a wakeup every minutes minutes from now, replacing the last one.
	// The same interval again leaves the pending wakeup where it is.
	Schedule(minutes int) error
	// Cancel stops the wakeups.
	Cancel() error
	// ConsumeTrigger reports whether a wakeup fired since the last call, and clears it.
	ConsumeTrigger() (bool, error)
}
