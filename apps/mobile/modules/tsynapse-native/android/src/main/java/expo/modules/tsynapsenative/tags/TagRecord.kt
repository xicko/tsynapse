package expo.modules.tsynapsenative.tags

import android.nfc.NdefMessage
import android.nfc.NdefRecord

private const val TAG_TYPE = "application/vnd.tsynapse.tag"

private val codeShape = Regex("[0-9A-Za-z_-]{22}")

internal fun messageOf(code: String, packageName: String): NdefMessage {
  require(codeShape.matches(code)) { "this is not the code of a tag" }
  return NdefMessage(
    NdefRecord.createMime(TAG_TYPE, code.toByteArray(Charsets.US_ASCII)),
    NdefRecord.createApplicationRecord(packageName),
  )
}

internal fun codeIn(message: NdefMessage?): String? = message?.records
  ?.firstOrNull { it.toMimeType() == TAG_TYPE }
  ?.let { String(it.payload, Charsets.US_ASCII) }
  ?.takeIf(codeShape::matches)
