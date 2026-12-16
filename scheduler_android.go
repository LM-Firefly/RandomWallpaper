//go:build android

package main

import (
	"context"
	"errors"
	"time"

	"github.com/egoist/mygo/plugins/background"
	alarmmod "github.com/lmfirefly/randomwallpaper/modules/alarm"
)

// registerBackgroundFetch teaches the system what a scheduled fetch does. The
// system may start the process just for it, with no window to show, so the
// handler is registered before App.Run.
func (a *app) registerBackgroundFetch() {
	background.Handle("fetch", a.runScheduledFetch)
}

// syncBackgroundFetch keeps the system's scheduled work in step with the
// settings: a periodic fetch while AutoFetch is on, none otherwise. Options
// that didn't change leave the work where it is, so calling it on every launch
// and settings change is cheap.
func syncBackgroundFetch(g GeneralSettings) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if !g.AutoFetch {
		_ = background.Cancel(ctx, "fetch")
		syncAlarm(0)
		logInfo("background", "scheduled fetch off; system task cancelled")
		return
	}
	every := time.Duration(max(1, g.Hours*60+g.Minutes)) * time.Minute
	// WorkManager's shortest period; the system still picks the actual moment.
	if every < 15*time.Minute {
		every = 15 * time.Minute
	}
	syncAlarm(every)
	if err := background.Schedule(ctx, "fetch", background.Options{Every: every, Network: true}); err != nil {
		logWarn("background", "schedule: %v", err)
		return
	}
	logInfo("background", "system task set for every %s", every)
}

// syncAlarm sets the wakeup that runs a fetch on time even while the device
// sleeps. WorkManager alone is not that: the system defers its work to save
// power, and batches it with other wakeups, while an allow-while-idle alarm is
// allowed in Doze. The alarm starts the app without a window, and the fetch
// loop turns that into a fetch through consumeAlarmTrigger; every of 0 cancels.
func syncAlarm(every time.Duration) {
	a, err := alarmmod.NewAlarm()
	if err != nil {
		logWarn("background", "alarm module: %v", err)
		return
	}
	if every <= 0 {
		if err := a.Cancel(); err != nil {
			logWarn("background", "alarm cancel: %v", err)
		}
		return
	}
	if err := a.Schedule(int(every / time.Minute)); err != nil {
		logWarn("background", "alarm schedule: %v", err)
	}
}

// consumeAlarmTrigger reports whether the wakeup alarm fired since the last
// check: its receiver started this process for it, or marked it while it ran.
func consumeAlarmTrigger() bool {
	a, err := alarmmod.NewAlarm()
	if err != nil {
		return false
	}
	fired, err := a.ConsumeTrigger()
	if err != nil {
		return false
	}
	return fired
}

// runScheduledFetch is the system-started fetch. Its handler runs on a
// goroutine of its own, so it reads and writes UI state through win.Update, and
// it shares the app's single flight with spawnFetch: whichever starts first
// fetches, the other skips. ctx ends when the system's time for the run is up;
// the waits honor it, so a run the system stops neither hangs until its clock
// runs out nor reports a fetch that never happened.
func (a *app) runScheduledFetch(ctx context.Context) error {
	logInfo("background", "scheduled fetch: begin")
	// The window is created in WhenReady, before the host flushes what started
	// the process; a fetch reported done with no window would never come back.
	if a.win == nil {
		logError("background", "scheduled fetch: app not ready")
		return errors.New("app not ready")
	}
	var sources []SourceMeta
	started := make(chan struct{})
	a.win.Update(func() {
		defer close(started)
		// An idle system may run work scheduled before the switch went off.
		if !a.state.General.AutoFetch {
			return
		}
		// The wakeup alarm is the timely driver and this work the fallback, so
		// a fetch already applied within the interval leaves nothing to do.
		g := a.state.General
		interval := time.Duration(max(1, g.Hours*60+g.Minutes)) * time.Minute
		if !a.lastApplied.IsZero() && time.Since(a.lastApplied) < interval {
			logInfo("background", "scheduled fetch: skipped, one applied %s ago", time.Since(a.lastApplied).Round(time.Second))
			return
		}
		sources = a.startFetch()
	})
	select {
	case <-started:
	case <-ctx.Done():
		logWarn("background", "scheduled fetch: %v before the UI thread answered", ctx.Err())
		return ctx.Err()
	}
	if sources == nil {
		logInfo("background", "scheduled fetch: nothing to do (auto-fetch off or one already running)")
		return nil
	}
	entries, err := a.fetchAll(sources)
	finished := make(chan struct{})
	a.win.Update(func() {
		defer close(finished)
		a.finishFetch(entries, err)
	})
	select {
	case <-finished:
	case <-ctx.Done():
		logWarn("background", "scheduled fetch: %v before the UI thread answered", ctx.Err())
		return ctx.Err()
	}
	logInfo("background", "scheduled fetch: done, %d new (%v)", len(entries), err)
	return err
}
