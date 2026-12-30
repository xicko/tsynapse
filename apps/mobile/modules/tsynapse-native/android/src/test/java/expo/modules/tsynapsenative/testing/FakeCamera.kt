package expo.modules.tsynapsenative.testing

import android.content.ContentProvider
import android.content.ContentUris
import android.content.ContentValues
import android.content.res.AssetFileDescriptor
import android.database.Cursor
import android.database.MatrixCursor
import android.net.Uri
import android.os.Bundle
import android.os.ParcelFileDescriptor
import android.provider.MediaStore
import org.robolectric.Robolectric
import java.io.File
import java.io.FileNotFoundException

internal class FakeCamera : ContentProvider() {
  class Shot(val id: Long, val name: String, val folder: String, val takenAt: Long?, val file: File) {
    var isPending = false
    val isVideo = name.endsWith(".mp4")
  }

  val shots = mutableListOf<Shot>()
  val opened = mutableListOf<Uri>()

  fun take(name: String, content: ByteArray, takenAt: Long?, folder: String = "DCIM/Camera/", writtenAt: Long = takenAt ?: 0): Shot {
    val file = File.createTempFile("shot", null).apply {
      deleteOnExit()
      writeBytes(content)
      setLastModified(writtenAt)
    }
    return Shot(shots.size + 1L, name, folder, takenAt, file).also(shots::add)
  }

  override fun onCreate() = true

  override fun query(
    uri: Uri,
    projection: Array<out String>?,
    selection: String?,
    selectionArgs: Array<out String>?,
    sortOrder: String?,
  ): Cursor {
    val columns = projection ?: arrayOf(
      MediaStore.MediaColumns.DISPLAY_NAME,
      MediaStore.MediaColumns.SIZE,
      MediaStore.MediaColumns.DATE_MODIFIED,
    )
    val asked = if (projection == null) shots.filter { it.id == ContentUris.parseId(uri) } else shots
    return MatrixCursor(columns).apply {
      asked.filterNot { it.isPending }.forEach { shot -> addRow(columns.map { valueOf(shot, it) }) }
    }
  }

  private fun valueOf(shot: Shot, column: String): Any? = when (column) {
    "_id" -> shot.id
    "_display_name" -> shot.name
    "_size" -> shot.file.length()
    "datetaken" -> shot.takenAt
    "date_modified" -> shot.file.lastModified() / 1000
    "media_type" -> if (shot.isVideo) 3 else 1
    "relative_path" -> shot.folder
    else -> error("nobody asks for $column")
  }

  override fun openTypedAssetFile(uri: Uri, mimeTypeFilter: String, options: Bundle?): AssetFileDescriptor {
    check(options?.getBoolean(MediaStore.EXTRA_ACCEPT_ORIGINAL_MEDIA_FORMAT) == true) { "Android may convert the video" }
    return AssetFileDescriptor(openFile(uri, "r"), 0, AssetFileDescriptor.UNKNOWN_LENGTH)
  }

  override fun openFile(uri: Uri, mode: String): ParcelFileDescriptor {
    opened += uri
    val shot = shots.find { it.id == ContentUris.parseId(uri) } ?: throw FileNotFoundException()
    return ParcelFileDescriptor.open(shot.file, ParcelFileDescriptor.MODE_READ_ONLY)
  }

  override fun getType(uri: Uri) = "image/jpeg"

  override fun insert(uri: Uri, values: ContentValues?): Uri = error("the phone keeps its photos as they are")

  override fun delete(uri: Uri, selection: String?, selectionArgs: Array<out String>?): Int = error("nothing is deleted on the phone")

  override fun update(uri: Uri, values: ContentValues?, selection: String?, selectionArgs: Array<out String>?): Int =
    error("the phone keeps its photos as they are")

  companion object {
    fun install(): FakeCamera = Robolectric.setupContentProvider(FakeCamera::class.java, MediaStore.AUTHORITY)
  }
}
