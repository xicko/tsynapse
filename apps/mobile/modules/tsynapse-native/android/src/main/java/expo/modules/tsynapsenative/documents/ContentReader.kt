package expo.modules.tsynapsenative.documents

import java.io.Closeable
import java.io.FileInputStream
import java.io.IOException
import java.io.InputStream

private const val SKIP_BUFFER = 1 shl 16

internal class ContentReader(private val open: () -> InputStream) : Closeable {
  private var input: InputStream? = null
  private var position = 0L

  fun read(offset: Long, target: ByteArray, count: Int = target.size): Int = try {
    fill(at(offset), target, count)
  } catch (failure: IOException) {
    runCatching { close() }
    throw failure
  }

  override fun close() {
    val current = input
    input = null
    position = 0
    current?.close()
  }

  private fun fill(content: InputStream, target: ByteArray, count: Int): Int {
    var filled = 0
    while (filled < count) {
      val read = content.read(target, filled, count - filled)
      if (read < 0) break
      filled += read
      position += read
    }
    return filled
  }

  private fun at(offset: Long): InputStream {
    input?.let { if (offset == position) return it }
    if (input?.jumpsTo(offset) == true) return checkNotNull(input)
    if (offset < position) close()
    val content = input ?: open().also { input = it }
    if (offset == position || content.jumpsTo(offset)) return content
    skip(content, offset - position)
    return content
  }

  private fun InputStream.jumpsTo(offset: Long): Boolean {
    if (this !is FileInputStream) return false
    return try {
      channel.position(offset)
      position = offset
      true
    } catch (_: IOException) {
      false
    }
  }

  private fun skip(content: InputStream, count: Long) {
    val dropped = ByteArray(SKIP_BUFFER)
    var remaining = count
    while (remaining > 0) {
      val read = content.read(dropped, 0, minOf(remaining, SKIP_BUFFER.toLong()).toInt())
      if (read < 0) throw IOException("the content ends too early")
      remaining -= read
      position += read
    }
  }
}
