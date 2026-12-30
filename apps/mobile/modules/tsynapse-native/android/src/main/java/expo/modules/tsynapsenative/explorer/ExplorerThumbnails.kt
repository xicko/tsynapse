package expo.modules.tsynapsenative.explorer

import android.content.ContentResolver
import android.content.ContentUris
import android.net.Uri
import android.provider.MediaStore
import android.provider.MediaStore.MediaColumns
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.transfers.PhoneArtist
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.sync.Semaphore
import kotlinx.coroutines.sync.withPermit
import kotlinx.coroutines.withContext
import java.nio.file.Path

private const val AT_ONCE = 4

internal class ExplorerThumbnails(private val resolver: ContentResolver) {
  private val artist = PhoneArtist(resolver)
  private val turns = Semaphore(AT_ONCE)

  suspend fun draw(file: Path, mediaType: String): ByteArray? = turns.withPermit {
    val known = withContext(Dispatchers.IO) { inMediaStore(file, mediaType) }?.let { artist.draw(it, mediaType) }
    known ?: artist.draw(Uri.fromFile(file.toFile()), mediaType)
  }

  suspend fun draw(content: ByteArray): ByteArray? = turns.withPermit { artist.draw(content) }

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
