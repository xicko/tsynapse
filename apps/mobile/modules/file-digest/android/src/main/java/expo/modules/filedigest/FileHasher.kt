package expo.modules.filedigest

import java.io.Closeable
import java.io.File
import java.security.MessageDigest

private const val BUFFER_SIZE = 1 shl 20

internal class FileHasher(file: File) : Closeable {
  private val input = file.inputStream()
  private val digest = MessageDigest.getInstance("SHA-256")
  private val buffer by lazy { ByteArray(BUFFER_SIZE) }
  private var hashed = 0L

  fun next(length: Long): Long {
    var remaining = length
    while (remaining > 0) {
      val read = input.read(buffer, 0, minOf(remaining, BUFFER_SIZE.toLong()).toInt())
      if (read < 0) break
      digest.update(buffer, 0, read)
      remaining -= read
      hashed += read
    }
    return hashed
  }

  fun finish(): String = digest.digest().joinToString("") { byte -> "%02x".format(byte) }

  override fun close() = input.close()
}
