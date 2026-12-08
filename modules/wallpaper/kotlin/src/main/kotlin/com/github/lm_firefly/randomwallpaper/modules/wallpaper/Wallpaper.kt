package com.github.lm_firefly.randomwallpaper.modules.wallpaper

import android.app.WallpaperManager
import android.content.ContentProvider
import android.content.ContentValues
import android.content.Intent
import android.database.Cursor
import android.graphics.BitmapFactory
import android.graphics.Rect
import android.net.Uri
import android.os.Handler
import android.os.Looper
import android.os.ParcelFileDescriptor
import dev.mygo.Native
import dev.mygo.NativeUnsupportedException
import java.io.File
import java.io.FileNotFoundException
import java.util.concurrent.CountDownLatch

// The implementation of package wallpaper on Android: the image at path is applied with WallpaperManager.

fun makeSystemWallpaper(): SystemWallpaper = AndroidSystemWallpaper()

private class AndroidSystemWallpaper : SystemWallpaper {
    override fun setWallpaper(path: String, mode: String) {
        val bitmap = BitmapFactory.decodeFile(path)
            ?: throw IllegalArgumentException("cannot decode image: $path")
        val wm = WallpaperManager.getInstance(Native.context)
        if (mode == "scroll") {
            // Declaring the whole image visible keeps its full width in the wallpaper,
            // so the launcher pans it as the home screen scrolls.
            wm.setBitmap(bitmap, Rect(0, 0, bitmap.width, bitmap.height), true, WallpaperManager.FLAG_SYSTEM)
        } else {
            wm.setBitmap(bitmap)
        }
    }

    override fun cropAndSetWallpaper(path: String) {
        val ctx = Native.context
        val file = File(path)
        if (!file.isFile) throw IllegalArgumentException("no such image: $path")
        val uri = Uri.Builder()
            .scheme("content")
            .authority(ctx.packageName + ".wallpaperprovider")
            .appendPath("image")
            .appendQueryParameter("path", file.absolutePath)
            .build()
        val intent = WallpaperManager.getInstance(ctx).getCropAndSetWallpaperIntent(uri)
        intent.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
        if (intent.resolveActivity(ctx.packageManager) == null) {
            throw NativeUnsupportedException("no crop-and-set wallpaper activity")
        }
        // The cropper is an activity, which starts on the main thread; the error of a failed start still reaches Go.
        val started = CountDownLatch(1)
        var failure: Throwable? = null
        Handler(Looper.getMainLooper()).post {
            try {
                ctx.startActivity(intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
            } catch (t: Throwable) {
                failure = t
            } finally {
                started.countDown()
            }
        }
        started.await()
        failure?.let { throw it }
    }
}

/** Serves an image file of this app to the system's wallpaper cropper. */
class WallpaperImageProvider : ContentProvider() {
    override fun openFile(uri: Uri, mode: String): ParcelFileDescriptor {
        val path = uri.getQueryParameter("path") ?: throw FileNotFoundException(uri.toString())
        return ParcelFileDescriptor.open(File(path), ParcelFileDescriptor.MODE_READ_ONLY)
    }

    override fun getType(uri: Uri): String = "image/*"

    override fun onCreate(): Boolean = true

    override fun query(uri: Uri, projection: Array<out String>?, selection: String?, selectionArgs: Array<out String>?, sortOrder: String?): Cursor? = null

    override fun insert(uri: Uri, values: ContentValues?): Uri? = null

    override fun delete(uri: Uri, selection: String?, selectionArgs: Array<out String>?): Int = 0

    override fun update(uri: Uri, values: ContentValues?, selection: String?, selectionArgs: Array<out String>?): Int = 0
}
