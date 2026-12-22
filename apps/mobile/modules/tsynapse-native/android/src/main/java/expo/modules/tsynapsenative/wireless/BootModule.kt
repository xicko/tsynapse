package expo.modules.tsynapsenative.wireless

import android.content.Context
import java.io.ByteArrayInputStream
import java.io.File
import java.security.MessageDigest
import java.util.zip.ZipInputStream

internal class BootModule(
  private val folder: File,
  private val read: () -> ByteArray,
) {
  constructor(context: Context) : this(
    context.noBackupFilesDir,
    { context.assets.open(NAME).use { it.readBytes() } },
  )

  fun script(): ByteArray? {
    val archive = verified() ?: return null
    return ZipInputStream(ByteArrayInputStream(archive)).use { files ->
      generateSequence { files.nextEntry }.find { it.name == SCRIPT }?.let { files.readBytes() }
    }
  }

  suspend fun <Answer> asFile(use: suspend (File) -> Answer): Answer? {
    val archive = verified() ?: return null
    val file = File(folder, NAME)
    return try {
      file.writeBytes(archive)
      use(file)
    } finally {
      file.delete()
    }
  }

  private fun verified(): ByteArray? = read().takeIf { sha256Of(it) == SHA256 }

  companion object {
    const val SHA256 = "32c6cf760f4739b38c154b1c463054eaa315bd513215651b1970e4108713386a"
    private const val NAME = "wireless-adb.zip"
    private const val SCRIPT = "wireless-adb.sh"

    fun sha256Of(bytes: ByteArray): String =
      MessageDigest.getInstance("SHA-256").digest(bytes).joinToString("") { "%02x".format(it) }
  }
}
