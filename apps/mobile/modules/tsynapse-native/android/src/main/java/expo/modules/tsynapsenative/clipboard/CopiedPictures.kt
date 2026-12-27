package expo.modules.tsynapsenative.clipboard

import android.content.ClipData
import android.content.Context
import androidx.core.content.FileProvider
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.hub.HubReply
import expo.modules.tsynapsenative.storage.fingerprint
import java.io.File
import java.io.IOException
import java.io.InputStream
import java.util.concurrent.TimeUnit

private const val FOLDER = "copied"
private const val LARGEST = 10L shl 20
private const val BETWEEN_LOOKS = 256 shl 10
private val keptFor = TimeUnit.HOURS.toMillis(1)
private val endings = mapOf("image/png" to "png", "image/jpeg" to "jpg")

internal class CopiedPictureProvider : FileProvider(R.xml.tsynapse_copied)

internal class CopiedPictures(
  private val context: Context,
  private val api: ClipApi,
  private val mayMove: () -> Boolean,
) {
  private val folder = File(context.cacheDir, FOLDER)

  suspend fun load(id: String, picture: ClipPicture): HubReply<ClipData>? {
    val ending = endings[picture.mediaType]
    if (ending == null || picture.sizeBytes > LARGEST || !mayMove()) return null
    folder.mkdirs()
    val file = File(folder, "${fingerprint(id)}.$ending")
    return when (val reply = api.picture(id, picture) { save(it, file) }) {
      is HubReply.Given -> HubReply.Given(clipOf(file))
      is HubReply.Refused -> reply
      HubReply.Away -> HubReply.Away.also { file.delete() }
    }
  }

  fun dropAllBut(id: String?) {
    val kept = id?.let(::fingerprint)
    drop { it.nameWithoutExtension != kept }
  }

  fun dropOld() = drop { System.currentTimeMillis() - it.lastModified() > keptFor }

  private fun drop(isGone: (File) -> Boolean) {
    folder.listFiles()?.filter(isGone)?.forEach(File::delete)
  }

  private fun clipOf(file: File): ClipData {
    val address = FileProvider.getUriForFile(context, "${context.packageName}.$FOLDER", file, "picture.${file.extension}")
    return ClipData.newUri(context.contentResolver, context.getString(R.string.tsynapse_arrival_label), address)
  }

  private fun save(content: InputStream, file: File) = file.outputStream().use { saved ->
    val piece = ByteArray(BETWEEN_LOOKS)
    while (true) {
      val length = content.read(piece)
      if (length < 0) return@use
      saved.write(piece, 0, length)
      if (!mayMove()) throw IOException("the network began to cost something")
    }
  }
}
