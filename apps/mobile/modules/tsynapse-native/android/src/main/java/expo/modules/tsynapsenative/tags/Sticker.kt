package expo.modules.tsynapsenative.tags

import android.nfc.FormatException
import android.nfc.NdefMessage
import android.nfc.NdefRecord
import android.nfc.Tag
import android.nfc.tech.Ndef
import android.nfc.tech.NdefFormatable
import java.io.Closeable
import java.io.IOException

internal enum class WriteResult(val word: String) {
  DONE("done"),
  HOLDS_TAG("holds-tag"),
  HOLDS_OTHER("holds-other"),
  READ_ONLY("read-only"),
  TOO_SMALL("too-small"),
  UNUSABLE("unusable"),
  MOVED("moved"),
}

internal interface Sticker : Closeable {
  val content: NdefMessage?
  val canBeWritten: Boolean
  val room: Int

  fun write(message: NdefMessage)

  fun read(): NdefMessage?
}

internal fun writeOn(open: () -> Sticker?, message: NdefMessage, overwrite: Boolean): WriteResult = try {
  open()?.use { write(it, message, overwrite) } ?: WriteResult.UNUSABLE
} catch (_: IOException) {
  WriteResult.MOVED
} catch (_: FormatException) {
  WriteResult.MOVED
}

private fun write(sticker: Sticker, message: NdefMessage, overwrite: Boolean): WriteResult {
  val content = sticker.content
  return when {
    content == message -> WriteResult.DONE

    !sticker.canBeWritten -> WriteResult.READ_ONLY

    sticker.room < message.byteArrayLength -> WriteResult.TOO_SMALL

    !overwrite && codeIn(content) != null -> WriteResult.HOLDS_TAG

    !overwrite && !isBlank(content) -> WriteResult.HOLDS_OTHER

    else -> {
      sticker.write(message)
      if (sticker.read() == message) WriteResult.DONE else WriteResult.MOVED
    }
  }
}

private fun isBlank(content: NdefMessage?) =
  content == null || content.records.all { it.tnf == NdefRecord.TNF_EMPTY }

internal fun stickerOf(tag: Tag): Sticker? =
  Ndef.get(tag)?.let(::UsedSticker) ?: NdefFormatable.get(tag)?.let(::NewSticker)

private class UsedSticker(private val technology: Ndef) : Sticker, Closeable by technology {
  init {
    technology.connect()
  }

  override val content: NdefMessage? = technology.cachedNdefMessage
  override val canBeWritten = technology.isWritable
  override val room = technology.maxSize

  override fun write(message: NdefMessage) = technology.writeNdefMessage(message)

  override fun read(): NdefMessage? = technology.ndefMessage
}

private class NewSticker(private val technology: NdefFormatable) : Sticker, Closeable by technology {
  init {
    technology.connect()
  }

  override var content: NdefMessage? = null
    private set
  override val canBeWritten = true
  override val room = Int.MAX_VALUE

  override fun write(message: NdefMessage) {
    technology.format(message)
    content = message
  }

  override fun read(): NdefMessage? = content
}
