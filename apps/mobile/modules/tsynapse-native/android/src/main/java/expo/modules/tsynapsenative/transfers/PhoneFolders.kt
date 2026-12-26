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
import androidx.annotation.ChecksSdkIntAtLeast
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

internal data class Stored(val uri: Uri, val folder: String)

internal val Transfer.folderOnPhone: String?
  get() {
    val parts = listOf(group?.name ?: return null) + folder.orEmpty().split('/')
    return parts.filter(String::isNotBlank).joinToString("/", transform = ::safeFileName)
  }

internal class PhoneFolders(context: Context, areWanted: Boolean = true) {
  @get:ChecksSdkIntAtLeast(api = Build.VERSION_CODES.Q)
  val areThere: Boolean = areWanted && Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q

  private class Place(val collection: Uri, top: String, val kind: String?, inside: String? = null) {
    val folder = listOfNotNull(top, OWN_FOLDER, inside).joinToString("/")
  }

  private val resolver = context.contentResolver

  @RequiresApi(Build.VERSION_CODES.Q)
  suspend fun store(file: File, mediaType: String?, inside: String? = null, copied: (Long) -> Unit): Stored? {
    val entry = createEntry(file.name, mediaType, inside) ?: inside?.let { createEntry(file.name, mediaType) } ?: return null
    var isComplete = false
    try {
      copy(file, entry.uri, copied)
      isComplete = true
    } finally {
      if (!isComplete) remove(entry.uri)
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
  private fun createEntry(fileName: String, mediaType: String?, inside: String? = null): Stored? {
    val declared = mediaType?.substringBefore(';')?.trim()?.lowercase()?.takeUnless { it.isEmpty() || it == ANY_TYPE }
    val place = placeFor(declared ?: typeByName(fileName) ?: ANY_TYPE, inside)
    val type = typeToWrite(place, fileName, declared)
    val entry = insert(place, fileName, type) ?: insert(place, withTime(fileName), type)
    return entry?.let { Stored(it, place.folder) }
  }

  @RequiresApi(Build.VERSION_CODES.Q)
  private fun placeFor(type: String, inside: String?): Place = when (type.substringBefore('/')) {
    "image" -> Place(MediaStore.Images.Media.getContentUri(volume), Environment.DIRECTORY_PICTURES, "image/")
    "video" -> Place(MediaStore.Video.Media.getContentUri(volume), Environment.DIRECTORY_MOVIES, "video/")
    else -> Place(MediaStore.Downloads.getContentUri(volume), Environment.DIRECTORY_DOWNLOADS, null, inside)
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
      put(MediaColumns.RELATIVE_PATH, place.folder)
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

  private companion object {
    @get:RequiresApi(Build.VERSION_CODES.Q)
    val volume: String
      get() = MediaStore.VOLUME_EXTERNAL_PRIMARY
  }
}
