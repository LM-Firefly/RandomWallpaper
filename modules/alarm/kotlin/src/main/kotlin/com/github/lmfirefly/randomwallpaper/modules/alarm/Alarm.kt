package com.github.lmfirefly.randomwallpaper.modules.alarm

import android.app.AlarmManager
import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.os.PowerManager
import dev.mygo.HostImpl
import dev.mygo.Native

// Android's implementation of alarm: AlarmManager wakeups that start the Go
// host without an Activity, so a fetch runs while the device sleeps. The
// record in SharedPreferences outlives the process: the receiver re-arms the
// next wakeup itself, and after a reboot too.

private const val PREFS = "alarm"
private const val EVERY = "every"
private const val FIRED = "fired"
private const val REQUEST = 1
private const val WAKE_LOCK = "randomwallpaper:alarm"

fun makeAlarm(): Alarm = AndroidAlarm()

private fun prefs(context: Context) = context.getSharedPreferences(PREFS, Context.MODE_PRIVATE)

private fun pending(context: Context): PendingIntent = PendingIntent.getBroadcast(
    context, REQUEST, Intent(context, AlarmReceiver::class.java),
    PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
)

/** Sets the next wakeup every milliseconds from now; every of 0 or less cancels it. */
internal fun arm(context: Context, every: Long) {
    val manager = context.getSystemService(AlarmManager::class.java)
    if (every <= 0) {
        manager.cancel(pending(context))
        return
    }
    val at = System.currentTimeMillis() + every
    val intent = pending(context)
    // An exact alarm needs a permission Android 12+ only grants to some apps;
    // setAndAllowWhileIdle needs none and is allowed in Doze, if inexact.
    if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.S && manager.canScheduleExactAlarms()) {
        manager.setExactAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, at, intent)
    } else {
        manager.setAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, at, intent)
    }
}

private class AndroidAlarm : Alarm {
    override fun schedule(minutes: Long) {
        val context = Native.context
        val every = minutes * 60_000
        // Every launch asks again: the pending wakeup stands unless the
        // interval changed, or each launch would push it back.
        if (prefs(context).getLong(EVERY, 0) == every) return
        prefs(context).edit().putLong(EVERY, every).apply()
        arm(context, every)
    }

    override fun cancel() {
        val context = Native.context
        prefs(context).edit().putLong(EVERY, 0).apply()
        arm(context, 0)
    }

    override fun consumeTrigger(): Boolean {
        val p = prefs(Native.context)
        val fired = p.getBoolean(FIRED, false)
        if (fired) p.edit().putBoolean(FIRED, false).apply()
        return fired
    }
}

/**
 * Runs when the wakeup fires: records the trigger, sets the next wakeup and
 * starts the Go host without an Activity, which the app's fetch loop then reads
 * the trigger from. After a reboot the wakeups are gone, so it sets the next one
 * from the record.
 */
class AlarmReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        val p = prefs(context)
        if (intent.action == Intent.ACTION_BOOT_COMPLETED) {
            arm(context, p.getLong(EVERY, 0))
            return
        }
        val every = p.getLong(EVERY, 0)
        if (every <= 0) return
        p.edit().putBoolean(FIRED, true).apply()
        arm(context, every)
        // The receiver's window is short; a wake lock keeps the process up
        // until the fetch is done, and the Go host keeps running after it.
        context.getSystemService(PowerManager::class.java)
            .newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, WAKE_LOCK)
            .acquire(60_000L)
        HostImpl.startHeadless(context)
    }
}
