package expo.modules.tsynapsenative.explorer

import android.content.ContentResolver
import android.content.ContentUris
import android.net.Uri
import android.provider.MediaStore
import android.provider.MediaStore.MediaColumns
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.transfers.PhoneArtist
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import java.nio.file.Path

private const val AT_ONCE = 4
private val sizes = listOf(128, 256, 512)

internal class ExplorerThumbnails(private val resolver: ContentResolver) {
  private val artist = PhoneArtist(resolver)
  private val turns = Dispatchers.IO.limitedParallelism(AT_ONCE)

  suspend fun draw(file: Path, mediaType: String, size: Int): ByteArray? = withContext(turns) {
    val longestSide = sizes.firstOrNull { it >= size } ?: sizes.last()
    val known = inMediaStore(file, mediaType)?.let { artist.draw(it, mediaType, longestSide) }
    known ?: artist.draw(Uri.fromFile(file.toFile()), mediaType, longestSide)
  }

  private fun inMediaStore(file: Path, mediaType: String): Uri? {
    val collection = if (mediaType.startsWith("video/")) {
      MediaStore.Video.Media.EXTERNAL_CONTENT_URI
    } else {
      MediaStore.Images.Media.EXTERNAL_CONTENT_URI
    }
    return try {
      resolver.query(collection, arrayOf(MediaColumns._ID), "${MediaColumns.DATA} = ?", arrayOf(file.toString()), null)
        ?.use { if (it.moveToFirst()) ContentUris.withAppendedId(collection, it.getLong(0)) else null }
    } catch (failure: RuntimeException) {
      logFailure("looking for a picture in the library", failure)
      null
    }
  }
}
