package expo.modules.tsynapsenative.transfers

import android.content.ContentResolver
import android.graphics.Bitmap
import android.media.ThumbnailUtils
import android.net.Uri
import android.os.Build
import android.os.CancellationSignal
import android.util.Size
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.io.ByteArrayOutputStream
import java.io.File
import java.io.IOException

private const val LONGEST_SIDE = 320
private const val QUALITY = 80
private const val PATIENCE = 5_000L

private val drawnByTheHub = setOf("image/gif", "image/jpeg", "image/png", "image/webp")

internal fun interface Artist {
  suspend fun draw(source: Source, mediaType: String): ByteArray?
}

internal fun needsArtist(mediaType: String?): Boolean {
  val type = mediaType?.lowercase() ?: return false
  return type.startsWith("video/") || (type.startsWith("image/") && type !in drawnByTheHub)
}

internal class PhoneArtist(private val resolver: ContentResolver) : Artist {
  override suspend fun draw(source: Source, mediaType: String): ByteArray? =
    draw(Uri.parse(source.uri), mediaType, LONGEST_SIDE)

  suspend fun draw(uri: Uri, mediaType: String, longestSide: Int): ByteArray? = withContext(Dispatchers.IO) {
    val signal = CancellationSignal()
    val patience = launch {
      delay(PATIENCE)
      signal.cancel()
    }
    try {
      picture(uri, mediaType, longestSide, signal)?.let { encoded(it, longestSide) }
    } catch (_: IOException) {
      null
    } catch (_: RuntimeException) {
      null
    } finally {
      patience.cancel()
    }
  }

  private fun picture(uri: Uri, mediaType: String, longestSide: Int, signal: CancellationSignal): Bitmap? {
    if (Build.VERSION.SDK_INT < Build.VERSION_CODES.Q) return null
    val size = Size(longestSide, longestSide)
    if (uri.scheme == ContentResolver.SCHEME_CONTENT) return resolver.loadThumbnail(uri, size, signal)
    val file = File(uri.path.orEmpty())
    return if (mediaType.startsWith("video/", ignoreCase = true)) {
      ThumbnailUtils.createVideoThumbnail(file, size, signal)
    } else {
      ThumbnailUtils.createImageThumbnail(file, size, signal)
    }
  }

  private fun encoded(picture: Bitmap, longestSide: Int): ByteArray {
    val bytes = ByteArrayOutputStream()
    fitted(picture, longestSide).compress(Bitmap.CompressFormat.JPEG, QUALITY, bytes)
    return bytes.toByteArray()
  }

  private fun fitted(picture: Bitmap, longestSide: Int): Bitmap {
    val longest = maxOf(picture.width, picture.height)
    if (longest <= longestSide) return picture
    val width = maxOf(picture.width * longestSide / longest, 1)
    val height = maxOf(picture.height * longestSide / longest, 1)
    return Bitmap.createScaledBitmap(picture, width, height, true)
  }
}
