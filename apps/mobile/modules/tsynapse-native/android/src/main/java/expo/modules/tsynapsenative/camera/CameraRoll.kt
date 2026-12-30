package expo.modules.tsynapsenative.camera

import android.content.ContentResolver
import android.content.ContentUris
import android.content.Context
import android.database.Cursor
import android.net.Uri
import android.os.Build
import android.provider.MediaStore
import android.provider.MediaStore.Files.FileColumns
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.shelves.Picture

private const val EXTERNAL = "external"
private const val TAKEN_AT = "datetaken"

private val hasFolders = Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q
private val place = if (hasFolders) FileColumns.RELATIVE_PATH else FileColumns.DATA
private val columns =
  arrayOf(FileColumns._ID, FileColumns.DISPLAY_NAME, FileColumns.SIZE, TAKEN_AT, FileColumns.DATE_MODIFIED, FileColumns.MEDIA_TYPE, place)
private val foldersOfCameras = Regex("""(^|/)DCIM/(Camera|OpenCamera|\d{3}\w{5})/""", RegexOption.IGNORE_CASE)

internal class CameraRoll(private val resolver: ContentResolver) {
  fun read(since: Long?): List<Picture> {
    val kinds = "${FileColumns.MEDIA_TYPE_IMAGE}, ${FileColumns.MEDIA_TYPE_VIDEO}"
    val isWanted = "${FileColumns.MEDIA_TYPE} IN ($kinds) AND ${FileColumns.SIZE} > 0"
    val isNew = if (since == null) "" else " AND ($TAKEN_AT >= $since OR $TAKEN_AT IS NULL)"
    return resolver.query(MediaStore.Files.getContentUri(EXTERNAL), columns, isWanted + isNew, null, null)?.use { rows ->
      buildList {
        while (rows.moveToNext()) rows.toPicture()?.takeIf { since == null || it.takenAt >= since }?.let(::add)
      }
    }.orEmpty()
  }

  fun uriOf(picture: Picture): Uri {
    val id = picture.id.substringAfter('/').toLong()
    val isVideo = picture.id.startsWith(VIDEO)
    val collection = if (isVideo) MediaStore.Video.Media.EXTERNAL_CONTENT_URI else MediaStore.Images.Media.EXTERNAL_CONTENT_URI
    val uri = ContentUris.withAppendedId(collection, id)
    return if (hasFolders) MediaStore.setRequireOriginal(uri) else uri
  }

  private fun Cursor.toPicture(): Picture? {
    val name = getString(1) ?: return null
    if (name.startsWith('.') || !foldersOfCameras.containsMatchIn(getString(6).orEmpty())) return null
    val kind = if (getInt(5) == FileColumns.MEDIA_TYPE_VIDEO) VIDEO else IMAGE
    val takenAt = getLong(3).takeIf { it > 0 } ?: (getLong(4) * 1000)
    return Picture("$kind/${getLong(0)}", name, size = getLong(2), takenAt = takenAt)
  }

  companion object {
    private const val VIDEO = "video"
    private const val IMAGE = "image"

    fun state(context: Context): String? = try {
      when {
        Build.VERSION.SDK_INT < Build.VERSION_CODES.R -> null
        else -> "${MediaStore.getVersion(context)} ${MediaStore.getGeneration(context, MediaStore.VOLUME_EXTERNAL)}"
      }
    } catch (failure: RuntimeException) {
      logFailure("asking whether there are new photos", failure)
      null
    }
  }
}
