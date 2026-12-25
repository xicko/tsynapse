package expo.modules.tsynapsenative.tags

import android.nfc.NdefMessage
import java.io.IOException

internal const val CODE = "AAECAwQFBgcICQoLDA0ODw"
internal const val OTHER_CODE = "Dw4NDAsKCQgHBgUEAwIBAA"

internal class FakeSticker(
  override var content: NdefMessage? = null,
  override val canBeWritten: Boolean = true,
  override val room: Int = 137,
  private val isLiftedWhileWriting: Boolean = false,
) : Sticker {
  var writes = 0
    private set
  var isClosed = false
    private set

  override fun write(message: NdefMessage) {
    writes++
    if (isLiftedWhileWriting) throw IOException("the sticker is gone")
    content = message
  }

  override fun read(): NdefMessage? = content

  override fun close() {
    isClosed = true
  }
}
