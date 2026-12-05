package com.github.lm_firefly.randomwallpaper.modules.wallpaper

import android.app.WallpaperManager
import android.graphics.BitmapFactory
import dev.mygo.Native

// The implementation of package wallpaper on Android: the image at path is
// applied with WallpaperManager.

fun makeSystemWallpaper(): SystemWallpaper = AndroidSystemWallpaper()

private class AndroidSystemWallpaper : SystemWallpaper {
    override fun setWallpaper(path: String) {
        val bitmap = BitmapFactory.decodeFile(path)
            ?: throw IllegalArgumentException("cannot decode image: $path")
        val wm = WallpaperManager.getInstance(Native.context)
        wm.setBitmap(bitmap)
    }
}
