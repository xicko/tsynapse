package expo.modules.tsynapsenative.clipboard

import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context

internal const val IS_SENSITIVE = "android.content.extra.IS_SENSITIVE"

internal data class Copied(val text: String, val isSensitive: Boolean, val isCut: Boolean) {
  companion object {
    fun of(text: CharSequence?, isSensitive: Boolean = false, isCut: Boolean = false): Copied? =
      text?.toString()?.takeIf { it.isNotBlank() }?.let { Copied(it, isSensitive, isCut) }
  }
}

internal fun readCopied(context: Context): Copied? {
  val clip = context.getSystemService(ClipboardManager::class.java).primaryClip ?: return null
  return Copied.of(textOf(clip), clip.description.extras?.getBoolean(IS_SENSITIVE) == true)
}

private fun textOf(clip: ClipData): String =
  List(clip.itemCount) { clip.getItemAt(it).text }.filterNotNull().joinToString("\n")
