package expo.modules.tsynapsenative.clipboard

import android.content.ClipData
import android.content.ClipDescription
import android.content.ClipboardManager
import android.content.Context
import android.net.Uri
import android.os.PersistableBundle
import expo.modules.tsynapsenative.logFailure
import okio.buffer
import okio.source
import java.io.IOException

internal const val IS_SENSITIVE = "android.content.extra.IS_SENSITIVE"
private const val ARRIVED = "tsynapse.arrived"

internal data class Copied(val text: String, val isSensitive: Boolean, val isCut: Boolean) {
  companion object {
    fun of(text: CharSequence?, isSensitive: Boolean = false, isCut: Boolean = false): Copied? =
      text?.toString()?.takeIf { it.isNotBlank() }?.let { Copied(it, isSensitive, isCut) }
  }
}

internal data class CopiedPicture(val address: Uri, val isSensitive: Boolean)

internal fun readCopied(context: Context): Copied? = clipOf(context)?.let { Copied.of(textOf(it), it.isSensitive) }

internal fun findCopiedPicture(context: Context): CopiedPicture? {
  val clip = clipOf(context) ?: return null
  val address = clip.getItemAt(0).uri ?: return null
  return CopiedPicture(address, clip.isSensitive).takeIf { clip.description.hasMimeType("image/*") }
}

internal fun readPicture(context: Context, address: Uri): ByteArray? = try {
  context.contentResolver.openInputStream(address)?.source()?.buffer()?.use {
    it.request(LARGEST_PICTURE + 1)
    it.buffer.readByteArray()
  }
} catch (failure: IOException) {
  logFailure("reading a copied picture", failure)
  null
} catch (failure: SecurityException) {
  logFailure("reading a copied picture", failure)
  null
}

private fun clipOf(context: Context): ClipData? =
  context.getSystemService(ClipboardManager::class.java).primaryClip?.takeIf { it.itemCount > 0 }

private val ClipData.isSensitive: Boolean
  get() = description.isMarked(IS_SENSITIVE)

internal val ClipDescription.mayLeave: Boolean
  get() = !isMarked(IS_SENSITIVE) && !isMarked(ARRIVED)

internal fun ClipData.markAsArrived() = apply {
  description.extras = PersistableBundle().apply { putBoolean(ARRIVED, true) }
}

private fun ClipDescription.isMarked(mark: String): Boolean = extras?.getBoolean(mark) == true

internal fun textOf(clip: ClipData): String =
  List(clip.itemCount) { clip.getItemAt(it).text }.filterNotNull().joinToString("\n")
