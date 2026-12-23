package expo.modules.tsynapsenative.transfers

import android.content.ContentValues
import android.content.Context
import android.net.Uri
import android.os.Build
import android.os.Environment
import android.os.ParcelFileDescriptor
import android.provider.MediaStore
import android.provider.MediaStore.MediaColumns
import android.webkit.MimeTypeMap
import androidx.annotation.RequiresApi
import expo.modules.tsynapsenative.logFailure
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.ensureActive
import java.io.File
import java.io.FileNotFoundException
import java.text.SimpleDateFormat
import java.util.Date
import java.util.Locale

private const val COPY_BUFFER = 1 shl 20
private const val ANY_TYPE = "application/octet-stream"
private const val OWN_FOLDER = "tsynapse"

internal class PhoneFolders(
  context: Context,
  val areThere: Boolean = Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q,
) {
  private class Place(val collection: Uri, val folder: String, val kind: String?)

  private val resolver = context.contentResolver

  @RequiresApi(Build.VERSION_CODES.Q)
  suspend fun store(file: File, mediaType: String?, copied: (Long) -> Unit): Uri? {
    val entry = createEntry(file.name, mediaType) ?: return null
    var isComplete = false
    try {
      copy(file, entry, copied)
      isComplete = true
    } finally {
      if (!isComplete) remove(entry)
    }
    return entry
  }

  @RequiresApi(Build.VERSION_CODES.Q)
  fun show(entry: Uri): Boolean = try {
    resolver.update(entry, ContentValues().apply { put(MediaColumns.IS_PENDING, 0) }, null, null) > 0
  } catch (failure: RuntimeException) {
    logFailure("showing a file in its folder", failure)
    false
  }

  fun has(entry: Uri): Boolean = try {
    resolver.query(entry, arrayOf(MediaColumns._ID), null, null, null)?.use { it.moveToFirst() } == true
  } catch (failure: RuntimeException) {
    logFailure("looking for a saved file", failure)
    false
  }

  @RequiresApi(Build.VERSION_CODES.Q)
  private fun createEntry(fileName: String, mediaType: String?): Uri? {
    val declared = mediaType?.substringBefore(';')?.trim()?.lowercase()?.takeUnless { it.isEmpty() || it == ANY_TYPE }
    val place = placeFor(declared ?: typeByName(fileName) ?: ANY_TYPE)
    val type = typeToWrite(place, fileName, declared)
    return insert(place, fileName, type) ?: insert(place, withTime(fileName), type)
  }

  @RequiresApi(Build.VERSION_CODES.Q)
  private fun placeFor(type: String): Place = when (type.substringBefore('/')) {
    "image" -> Place(MediaStore.Images.Media.getContentUri(volume), Environment.DIRECTORY_PICTURES, "image/")
    "video" -> Place(MediaStore.Video.Media.getContentUri(volume), Environment.DIRECTORY_MOVIES, "video/")
    else -> Place(MediaStore.Downloads.getContentUri(volume), Environment.DIRECTORY_DOWNLOADS, null)
  }

  private fun typeToWrite(place: Place, fileName: String, declared: String?): String {
    val named = typeByName(fileName)
    if (place.kind != null) return named?.takeIf { it.startsWith(place.kind) } ?: declared ?: ANY_TYPE
    return named ?: declared?.takeIf { '.' !in fileName } ?: ANY_TYPE
  }

  private fun typeByName(fileName: String): String? =
    MimeTypeMap.getSingleton().getMimeTypeFromExtension(fileName.substringAfterLast('.', "").lowercase())

  @RequiresApi(Build.VERSION_CODES.Q)
  private fun insert(place: Place, fileName: String, type: String): Uri? = try {
    val entry = ContentValues().apply {
      put(MediaColumns.DISPLAY_NAME, fileName)
      put(MediaColumns.MIME_TYPE, type)
      put(MediaColumns.RELATIVE_PATH, "${place.folder}/$OWN_FOLDER")
      put(MediaColumns.IS_PENDING, 1)
    }
    resolver.insert(place.collection, entry)
  } catch (failure: RuntimeException) {
    logFailure("making room for a file in its folder", failure)
    null
  }

  private fun withTime(fileName: String): String {
    val time = SimpleDateFormat("yyyyMMdd-HHmmss", Locale.ROOT).format(Date())
    val extension = fileName.substringAfterLast('.', "")
    if (extension.isEmpty()) return "$fileName $time"
    return "${fileName.removeSuffix(".$extension")} $time.$extension"
  }

  private suspend fun copy(file: File, entry: Uri, copied: (Long) -> Unit) {
    val target = resolver.openFileDescriptor(entry, "w") ?: throw FileNotFoundException("the new file is gone")
    ParcelFileDescriptor.AutoCloseOutputStream(target).use { output ->
      file.inputStream().use { input ->
        val buffer = ByteArray(COPY_BUFFER)
        var done = 0L
        while (true) {
          currentCoroutineContext().ensureActive()
          val read = input.read(buffer)
          if (read < 0) break
          output.write(buffer, 0, read)
          done += read
          copied(done)
        }
      }
      output.fd.sync()
    }
  }

  private fun remove(entry: Uri) {
    try {
      resolver.delete(entry, null, null)
    } catch (failure: RuntimeException) {
      logFailure("removing an unfinished file", failure)
    }
  }

  companion object {
    @get:RequiresApi(Build.VERSION_CODES.Q)
    private val volume: String
      get() = MediaStore.VOLUME_EXTERNAL_PRIMARY

    fun nameOf(entry: Uri): String {
      val folder = when (entry.pathSegments.getOrNull(1)) {
        "images" -> Environment.DIRECTORY_PICTURES
        "video" -> Environment.DIRECTORY_MOVIES
        else -> Environment.DIRECTORY_DOWNLOADS
      }
      return "$folder/$OWN_FOLDER"
    }
  }
}
