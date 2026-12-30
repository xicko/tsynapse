package expo.modules.tsynapsenative.transfers

import android.content.ContentResolver
import android.graphics.Bitmap
import android.graphics.ImageDecoder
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
import java.nio.ByteBuffer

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
    draw(Uri.parse(source.uri), mediaType)

  suspend fun draw(uri: Uri, mediaType: String): ByteArray? = drawn { picture(uri, mediaType, it) }

  suspend fun draw(content: ByteArray): ByteArray? = drawn { picture(content) }

  private suspend fun drawn(paint: (CancellationSignal) -> Bitmap?): ByteArray? = withContext(Dispatchers.IO) {
    val signal = CancellationSignal()
    val patience = launch {
      delay(PATIENCE)
      signal.cancel()
    }
    try {
      paint(signal)?.let(::encoded)
    } catch (_: IOException) {
      null
    } catch (_: RuntimeException) {
      null
    } finally {
      patience.cancel()
    }
  }

  private fun picture(uri: Uri, mediaType: String, signal: CancellationSignal): Bitmap? {
    if (Build.VERSION.SDK_INT < Build.VERSION_CODES.Q) return null
    val size = Size(LONGEST_SIDE, LONGEST_SIDE)
    if (uri.scheme == ContentResolver.SCHEME_CONTENT) return resolver.loadThumbnail(uri, size, signal)
    val file = File(uri.path.orEmpty())
    return if (mediaType.startsWith("video/", ignoreCase = true)) {
      ThumbnailUtils.createVideoThumbnail(file, size, signal)
    } else {
      ThumbnailUtils.createImageThumbnail(file, size, signal)
    }
  }

  private fun picture(content: ByteArray): Bitmap? {
    if (Build.VERSION.SDK_INT < Build.VERSION_CODES.P) return null
    return ImageDecoder.decodeBitmap(ImageDecoder.createSource(ByteBuffer.wrap(content))) { decoder, info, _ ->
      decoder.allocator = ImageDecoder.ALLOCATOR_SOFTWARE
      decoder.setTargetSampleSize(maxOf(maxOf(info.size.width, info.size.height) / LONGEST_SIDE, 1))
    }
  }

  private fun encoded(picture: Bitmap): ByteArray {
    val bytes = ByteArrayOutputStream()
    fitted(picture).compress(Bitmap.CompressFormat.JPEG, QUALITY, bytes)
    return bytes.toByteArray()
  }

  private fun fitted(picture: Bitmap): Bitmap {
    val longest = maxOf(picture.width, picture.height)
    if (longest <= LONGEST_SIDE) return picture
    val width = maxOf(picture.width * LONGEST_SIDE / longest, 1)
    val height = maxOf(picture.height * LONGEST_SIDE / longest, 1)
    return Bitmap.createScaledBitmap(picture, width, height, true)
  }
}
