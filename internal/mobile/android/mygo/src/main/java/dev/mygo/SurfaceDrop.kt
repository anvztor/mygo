// Drops of other apps on a window of native UI: words, links, pictures and
// files dragged in from the gallery, a browser or any app beside this one
// (split screen, a pop-up window, the taskbar). While the drag hovers, Go says
// whether the content takes what it carries there (DragOver); once it is let
// go, the host copies its files and pictures into the app's cache, off the UI
// thread, as the other app lends them only while the drop's permissions last,
// and gives Go the words and the copies' paths (Drop).

package dev.mygo

import android.content.ClipDescription
import android.content.Context
import android.net.Uri
import android.os.Handler
import android.os.Looper
import android.provider.OpenableColumns
import android.view.DragEvent
import android.view.View
import android.webkit.MimeTypeMap
import java.io.File
import java.util.UUID
import java.util.concurrent.Executors

internal class SurfaceDrops(private val context: Context, private val wid: Long) : View.OnDragListener {
    /** Whether the drag over the view now carries words, and files or pictures. */
    private var text = false
    private var files = false
    /** Whether Go heard of the drag hovering, so it hears of it ending. */
    private var hovering = false

    override fun onDrag(v: View, e: DragEvent): Boolean {
        val d = HostImpl.density.toDouble()
        when (e.action) {
            DragEvent.ACTION_DRAG_STARTED -> {
                val desc = e.clipDescription ?: return false
                text = carriesText(desc)
                files = carriesFiles(desc)
                return text || files
            }
            DragEvent.ACTION_DRAG_ENTERED, DragEvent.ACTION_DRAG_LOCATION -> {
                hovering = true
                Go.ask(Event.dragOver(wid, e.x / d, e.y / d, text, files))?.let { DragOverReply(it).taken }
            }
            DragEvent.ACTION_DRAG_EXITED -> leave()
            DragEvent.ACTION_DROP -> {
                hovering = false
                drop(e, e.x / d, e.y / d)
            }
            DragEvent.ACTION_DRAG_ENDED -> leave()
        }
        return true
    }

    private fun leave() {
        if (!hovering) return
        hovering = false
        Go.send(Event.dragLeave(wid))
    }

    /** Reads the drop off the UI thread and gives it to Go on it. */
    private fun drop(e: DragEvent, x: Double, y: Double) {
        val clip = e.clipData ?: return
        // The other app's content URIs are readable while these permissions are held.
        val perms = runCatching { HostImpl.activity?.requestDragAndDropPermissions(e) }.getOrNull()
        val items = (0 until clip.itemCount).map { clip.getItemAt(it) }
        reader.execute {
            val words = mutableListOf<String>()
            val paths = mutableListOf<String>()
            val dir by lazy { folder() }
            items.forEachIndexed { n, item ->
                val uri = item.uri
                if (uri != null && (uri.scheme == "content" || uri.scheme == "file")) {
                    copy(uri, n, dir)?.let { paths.add(it) }
                } else {
                    val s = item.text?.toString() ?: uri?.toString() ?: runCatching { item.coerceToText(context)?.toString() }.getOrNull()
                    if (!s.isNullOrEmpty()) words.add(s)
                }
            }
            runCatching { perms?.release() }
            if (words.isEmpty() && paths.isEmpty()) return@execute
            main.post { Go.send(Event.drop(wid, x, y, words.joinToString("\n"), paths)) }
        }
    }

    /** A copy of the file at uri in dir, named as the other app names it; null when it can't be read. */
    private fun copy(uri: Uri, n: Int, dir: File?): String? {
        dir ?: return null
        val r = context.contentResolver
        var name = runCatching {
            r.query(uri, arrayOf(OpenableColumns.DISPLAY_NAME), null, null, null)?.use { c ->
                if (c.moveToFirst()) c.getString(0) else null
            }
        }.getOrNull() ?: uri.lastPathSegment?.substringAfterLast('/')
        name = name?.replace('/', '-')?.takeIf { it.isNotBlank() } ?: "dropped-${n + 1}"
        if (!name.contains('.')) {
            val ext = r.getType(uri)?.let { MimeTypeMap.getSingleton().getExtensionFromMimeType(it) }
            if (ext != null) name = "$name.$ext"
        }
        var to = File(dir, name)
        var k = 1
        while (to.exists()) {
            k++
            to = File(dir, "${name.substringBeforeLast('.')}-$k" + (if (name.contains('.')) ".${name.substringAfterLast('.')}" else ""))
        }
        return runCatching {
            r.openInputStream(uri)?.use { input -> to.outputStream().use { input.copyTo(it) } } ?: return null
            to.absolutePath
        }.getOrNull()
    }

    /** A new folder for a drop's copies, those older than a day cleared first. */
    private fun folder(): File? {
        val root = File(context.cacheDir, "mygo-drops")
        val dayAgo = System.currentTimeMillis() - 86_400_000L
        root.listFiles()?.forEach { if (it.lastModified() < dayAgo) it.deleteRecursively() }
        val dir = File(root, UUID.randomUUID().toString())
        return if (dir.mkdirs()) dir else null
    }

    companion object {
        private val reader = Executors.newSingleThreadExecutor()
        private val main = Handler(Looper.getMainLooper())

        /** Words: plain text, a page's HTML, a link. */
        fun carriesText(d: ClipDescription): Boolean =
            d.hasMimeType(ClipDescription.MIMETYPE_TEXT_PLAIN) || d.hasMimeType(ClipDescription.MIMETYPE_TEXT_HTML) ||
                d.hasMimeType(ClipDescription.MIMETYPE_TEXT_URILIST)

        /** Files or pictures: any type but words. */
        fun carriesFiles(d: ClipDescription): Boolean = (0 until d.mimeTypeCount).any {
            val t = d.getMimeType(it)
            t != ClipDescription.MIMETYPE_TEXT_PLAIN && t != ClipDescription.MIMETYPE_TEXT_HTML &&
                t != ClipDescription.MIMETYPE_TEXT_URILIST && t != ClipDescription.MIMETYPE_TEXT_INTENT
        }
    }
}
