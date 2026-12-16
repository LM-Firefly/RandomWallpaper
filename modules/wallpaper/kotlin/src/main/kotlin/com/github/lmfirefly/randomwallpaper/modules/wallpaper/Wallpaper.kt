package com.github.lmfirefly.randomwallpaper.modules.wallpaper

import android.app.WallpaperManager
import android.graphics.BitmapFactory
import android.graphics.Rect
import dev.mygo.Native

// The implementation of package wallpaper on Android: the image at path is applied with WallpaperManager.

fun makeSystemWallpaper(): SystemWallpaper = AndroidSystemWallpaper()

private class AndroidSystemWallpaper : SystemWallpaper {
    override fun setWallpaper(path: String) {
        val bitmap = BitmapFactory.decodeFile(path)
            ?: throw IllegalArgumentException("cannot decode image: $path")
        WallpaperManager.getInstance(Native.context).setBitmap(bitmap)
    }

    override fun setWallpaperVisible(path: String, left: Double, top: Double, right: Double, bottom: Double) {
        val bitmap = BitmapFactory.decodeFile(path)
            ?: throw IllegalArgumentException("cannot decode image: $path")
        val w = bitmap.width
        val h = bitmap.height
        val l = (left * w).toInt().coerceIn(0, w - 1)
        val t = (top * h).toInt().coerceIn(0, h - 1)
        val r = (right * w).toInt().coerceIn(l + 1, w)
        val b = (bottom * h).toInt().coerceIn(t + 1, h)
        WallpaperManager.getInstance(Native.context)
            // Like the plain setBitmap: the lock screen follows the system wallpaper.
            .setBitmap(bitmap, Rect(l, t, r, b), true, WallpaperManager.FLAG_SYSTEM or WallpaperManager.FLAG_LOCK)
    }
}
