package expo.modules.tsynapsenative.transfers

import expo.modules.tsynapsenative.documents.ContentReader
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.RequestBody
import okio.BufferedSink
import java.io.IOException

private const val PIECE_BUFFER = 256 shl 10

internal val chunkType = "application/offset+octet-stream".toMediaType()

internal class PieceBody(
  private val content: ContentReader,
  private val offset: Long,
  private val length: Long,
  private val written: (Long) -> Unit,
) : RequestBody() {
  @Volatile
  var problemOfFile: IOException? = null
    private set

  override fun contentType() = chunkType

  override fun contentLength() = length

  override fun isOneShot() = true

  override fun writeTo(sink: BufferedSink) {
    val buffer = ByteArray(minOf(length, PIECE_BUFFER.toLong()).toInt())
    var sent = 0L
    while (sent < length) {
      val wanted = minOf(length - sent, buffer.size.toLong()).toInt()
      if (read(offset + sent, buffer, wanted) != wanted) throw keep(ChangedFileException())
      sink.write(buffer, 0, wanted)
      sent += wanted
      written(offset + sent)
    }
  }

  private fun read(at: Long, buffer: ByteArray, wanted: Int): Int = try {
    content.read(at, buffer, wanted)
  } catch (failure: IOException) {
    throw keep(UnreadableFileException(failure))
  }

  private fun keep(problem: IOException): IOException = problem.also { problemOfFile = it }
}
