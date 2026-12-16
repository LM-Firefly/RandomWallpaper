package com.github.lmfirefly.randomwallpaper.modules.autostart

import android.app.ActivityOptions
import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.Service
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.pm.ServiceInfo
import android.net.Uri
import android.os.Build
import android.os.Handler
import android.os.IBinder
import android.os.Looper
import android.provider.Settings
import android.widget.Toast
import dev.mygo.Native

// Android's implementation of autostart: a SharedPreferences record that the
// BOOT_COMPLETED receiver reads to launch the app on boot.

private const val PREFS = "autostart"
private const val ENABLED = "enabled"
private const val CHANNEL = "autostart"
private const val NOTIFICATION_ID = 1

fun makeAutoStart(): AutoStart = AndroidAutoStart()

private class AndroidAutoStart : AutoStart {
    override fun setEnabled(enabled: Boolean) {
        val context = Native.context
        context.getSharedPreferences(PREFS, Context.MODE_PRIVATE)
            .edit().putBoolean(ENABLED, enabled).apply()
        // Launching at boot is a background activity launch, blocked from Android 10
        // on unless the app is exempt: the overlay grant ("Display over other apps")
        // is that exemption, so ask for it when missing. Toast and activity starts
        // must run on the main thread, and the module call arrives on a Go thread.
        if (enabled && Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q && !Settings.canDrawOverlays(context)) {
            Handler(Looper.getMainLooper()).post {
                Toast.makeText(context, "Allow \"Display over other apps\" so the app can start at boot", Toast.LENGTH_LONG).show()
                context.startActivity(
                    Intent(Settings.ACTION_MANAGE_OVERLAY_PERMISSION, Uri.parse("package:" + context.packageName))
                        .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
                )
            }
        }
    }
}

private fun autostartEnabled(context: Context) =
    context.getSharedPreferences(PREFS, Context.MODE_PRIVATE).getBoolean(ENABLED, false)

private fun launchIntent(context: Context): Intent? =
    context.packageManager.getLaunchIntentForPackage(context.packageName)
        ?.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)

/** Starts the app after the device boots, when autostart is enabled. */
class BootReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        if (intent.action != Intent.ACTION_BOOT_COMPLETED) return
        if (!autostartEnabled(context)) return
        context.startForegroundService(Intent(context, BootLaunchService::class.java))
    }
}

/**
 * Starts the app after boot. A boot receiver cannot start activities — background
 * activity launch is blocked since Android 10 unless the app is exempt, and the
 * overlay grant is the exemption this relies on — so the receiver starts this
 * foreground service, which outlives the receiver's short window, starts the app
 * and stops itself; on Android 14+ the start carries the BAL opt-in mode.
 */
class BootLaunchService : Service() {
    override fun onCreate() {
        super.onCreate()
        val channel = NotificationChannel(CHANNEL, "Autostart", NotificationManager.IMPORTANCE_MIN)
        getSystemService(NotificationManager::class.java).createNotificationChannel(channel)
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        val label = applicationInfo.loadLabel(packageManager)
        val notification = Notification.Builder(this, CHANNEL)
            .setSmallIcon(android.R.drawable.stat_notify_sync)
            .setContentTitle(label)
            .build()
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) {
            startForeground(NOTIFICATION_ID, notification, ServiceInfo.FOREGROUND_SERVICE_TYPE_SPECIAL_USE)
        } else {
            startForeground(NOTIFICATION_ID, notification)
        }
        launchIntent(this)?.let { launch ->
            val options = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) {
                ActivityOptions.makeBasic()
                    .setPendingIntentBackgroundActivityStartMode(ActivityOptions.MODE_BACKGROUND_ACTIVITY_START_ALLOWED)
                    .toBundle()
            } else {
                null
            }
            startActivity(launch, options)
        }
        stopSelf()
        return START_NOT_STICKY
    }

    override fun onBind(intent: Intent?): IBinder? = null
}
