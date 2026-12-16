package com.github.lmfirefly.randomwallpaper.modules.documents

import android.database.Cursor
import android.database.MatrixCursor
import android.os.CancellationSignal
import android.os.ParcelFileDescriptor
import android.provider.DocumentsContract.Document
import android.provider.DocumentsContract.Root
import android.provider.DocumentsProvider
import dev.mygo.Native
import java.io.File
import java.io.FileNotFoundException

// Android's implementation of documents: a DocumentsProvider that shows the
// app's files and cache directories in the system's file manager, so its log
// and cached wallpapers can be browsed and copied out without root or adb.

fun makeDocuments(): Documents = AndroidDocuments()

private class AndroidDocuments : Documents {
    override fun roots(): List<String> = listOf(
        Native.context.filesDir.absolutePath,
        Native.context.cacheDir.absolutePath,
    )
}

/**
 * RandomWallpaperDocumentsProvider is the app's one root in the system's file
 * manager: the app's files (the log and the settings) and its cache (the
 * wallpapers) as two folders under it. This module's AndroidManifest declares
 * it with MANAGE_DOCUMENTS, a permission only the system's file manager holds,
 * so no other app reads it.
 */
class RandomWallpaperDocumentsProvider : DocumentsProvider() {
    override fun onCreate(): Boolean = true

    override fun queryRoots(projection: Array<out String>?): Cursor {
        val cursor = MatrixCursor(projection ?: DEFAULT_ROOT_PROJECTION)
        cursor.addRow(
            mapOf(
                Root.COLUMN_ROOT_ID to ROOT,
                Root.COLUMN_DOCUMENT_ID to ROOT,
                Root.COLUMN_TITLE to appLabel(),
                Root.COLUMN_SUMMARY to "Log and wallpapers",
                Root.COLUMN_FLAGS to (Root.FLAG_LOCAL_ONLY or Root.FLAG_SUPPORTS_IS_CHILD),
                Root.COLUMN_MIME_TYPES to "*/*",
                Root.COLUMN_ICON to context?.applicationInfo?.icon,
            ),
        )
        return cursor
    }

    override fun queryDocument(documentId: String, projection: Array<out String>?): Cursor {
        val cursor = MatrixCursor(projection ?: DEFAULT_DOCUMENT_PROJECTION)
        if (documentId == ROOT) {
            cursor.addRow(folderValues(ROOT, appLabel()))
            return cursor
        }
        val file = fileFor(documentId) ?: throw FileNotFoundException(documentId)
        cursor.addRow(fileValues(documentId, file))
        return cursor
    }

    override fun queryChildDocuments(
        parentDocumentId: String,
        projection: Array<out String>?,
        sortOrder: String?,
    ): Cursor {
        val cursor = MatrixCursor(projection ?: DEFAULT_DOCUMENT_PROJECTION)
        if (parentDocumentId == ROOT) {
            cursor.addRow(folderValues("$ROOT/files", "Log and settings"))
            cursor.addRow(folderValues("$ROOT/cache", "Wallpapers"))
            return cursor
        }
        val prefix = prefixOf(parentDocumentId) ?: throw FileNotFoundException(parentDocumentId)
        val base = baseDir(prefix) ?: throw FileNotFoundException(parentDocumentId)
        val parent = fileFor(parentDocumentId) ?: throw FileNotFoundException(parentDocumentId)
        val children = parent.listFiles() ?: throw FileNotFoundException(parentDocumentId)
        for (child in children.sortedBy { it.name }) {
            cursor.addRow(fileValues(documentId(prefix, base, child), child))
        }
        return cursor
    }

    override fun openDocument(documentId: String, mode: String, signal: CancellationSignal?): ParcelFileDescriptor {
        val file = fileFor(documentId) ?: throw FileNotFoundException(documentId)
        return ParcelFileDescriptor.open(file, ParcelFileDescriptor.parseMode(mode))
    }

    override fun isChildDocument(parentDocumentId: String, documentId: String): Boolean =
        documentId == parentDocumentId || documentId.startsWith(parentDocumentId + "/")

    private fun appLabel(): String =
        context?.applicationInfo?.loadLabel(context!!.packageManager)?.toString() ?: "RandomWallpaper"

    private fun baseDir(prefix: String): File? = when (prefix) {
        "$ROOT/files" -> context?.filesDir
        "$ROOT/cache" -> context?.cacheDir
        else -> null
    }

    /** The folder prefix a document id belongs to, e.g. root/files. */
    private fun prefixOf(documentId: String): String? = when {
        documentId == "$ROOT/files" || documentId.startsWith("$ROOT/files/") -> "$ROOT/files"
        documentId == "$ROOT/cache" || documentId.startsWith("$ROOT/cache/") -> "$ROOT/cache"
        else -> null
    }

    /** The file a document id names, or null when it leaves its folder. */
    private fun fileFor(documentId: String): File? {
        val prefix = prefixOf(documentId) ?: return null
        val base = baseDir(prefix) ?: return null
        val relative = documentId.removePrefix(prefix).trimStart('/')
        val file = if (relative.isEmpty()) base else File(base, relative)
        if (!file.canonicalPath.startsWith(base.canonicalPath)) return null
        return file
    }

    private fun documentId(prefix: String, base: File, file: File): String {
        val relative = file.canonicalPath.removePrefix(base.canonicalPath).trimStart('/')
        return if (relative.isEmpty()) prefix else "$prefix/$relative"
    }

    private fun folderValues(documentId: String, name: String): Map<String, Any?> = mapOf(
        Document.COLUMN_DOCUMENT_ID to documentId,
        Document.COLUMN_DISPLAY_NAME to name,
        Document.COLUMN_MIME_TYPE to Document.MIME_TYPE_DIR,
        Document.COLUMN_FLAGS to 0,
    )

    private fun fileValues(documentId: String, file: File): Map<String, Any?> = mapOf(
        Document.COLUMN_DOCUMENT_ID to documentId,
        Document.COLUMN_DISPLAY_NAME to file.name,
        Document.COLUMN_MIME_TYPE to mimeType(file),
        Document.COLUMN_SIZE to if (file.isDirectory) null else file.length(),
        Document.COLUMN_LAST_MODIFIED to file.lastModified(),
        Document.COLUMN_FLAGS to 0,
    )
}

private const val ROOT = "root"

private val DEFAULT_ROOT_PROJECTION = arrayOf(
    Root.COLUMN_ROOT_ID, Root.COLUMN_DOCUMENT_ID, Root.COLUMN_TITLE, Root.COLUMN_SUMMARY,
    Root.COLUMN_FLAGS, Root.COLUMN_MIME_TYPES, Root.COLUMN_ICON,
)

private val DEFAULT_DOCUMENT_PROJECTION = arrayOf(
    Document.COLUMN_DOCUMENT_ID, Document.COLUMN_DISPLAY_NAME, Document.COLUMN_MIME_TYPE,
    Document.COLUMN_SIZE, Document.COLUMN_LAST_MODIFIED, Document.COLUMN_FLAGS,
)

/** Adds a row with only the columns the caller asked for. */
private fun MatrixCursor.addRow(values: Map<String, Any?>) {
    val row = newRow()
    for (column in columnNames) {
        if (values.containsKey(column)) row.add(column, values[column])
    }
}

private fun mimeType(file: File): String {
    if (file.isDirectory) return Document.MIME_TYPE_DIR
    return when (file.extension.lowercase()) {
        "log", "json", "txt", "md" -> "text/plain"
        "png" -> "image/png"
        "jpg", "jpeg" -> "image/jpeg"
        "webp" -> "image/webp"
        "gif" -> "image/gif"
        "bmp" -> "image/bmp"
        else -> "application/octet-stream"
    }
}
