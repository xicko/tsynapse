package expo.modules.tsynapsenative.tags

import android.nfc.FormatException
import android.nfc.NdefMessage
import android.nfc.NdefRecord
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.io.IOException

private const val APP = "dev.example.tsynapse"

@RunWith(RobolectricTestRunner::class)
class StickerTest {
  private val message = messageOf(CODE, APP)
  private val link = NdefMessage(NdefRecord.createUri("https://example.com"))

  private fun put(sticker: FakeSticker, overwrite: Boolean = false): Written {
    val written = writeOn({ sticker }, message, overwrite)
    assertTrue("the sticker is closed", sticker.isClosed)
    return written
  }

  @Test
  fun `an empty sticker is written and read again`() {
    for (content in listOf(null, NdefMessage(NdefRecord(NdefRecord.TNF_EMPTY, null, null, null)))) {
      val sticker = FakeSticker(content)
      assertEquals(Written.DONE, put(sticker))
      assertEquals(CODE, codeIn(sticker.content))
    }
  }

  @Test
  fun `what is on a sticker goes only after a yes`() {
    for ((content, answer) in listOf(link to Written.HOLDS_OTHER, messageOf(OTHER_CODE, APP) to Written.HOLDS_TAG)) {
      val sticker = FakeSticker(content)
      assertEquals(answer, put(sticker))
      assertEquals(0, sticker.writes)
      assertEquals(content, sticker.content)
      assertEquals(Written.DONE, put(sticker, overwrite = true))
      assertEquals(message, sticker.content)
    }
  }

  @Test
  fun `a sticker that has the code already is done`() {
    val sticker = FakeSticker(message, canBeWritten = false)
    assertEquals(Written.DONE, put(sticker))
    assertEquals(0, sticker.writes)
  }

  @Test
  fun `a sticker that cannot take the code is left alone`() {
    val answers = mapOf(
      FakeSticker(link, canBeWritten = false) to Written.READ_ONLY,
      FakeSticker(room = message.byteArrayLength - 1) to Written.TOO_SMALL,
    )
    for ((sticker, answer) in answers) {
      assertEquals(answer, put(sticker, overwrite = true))
      assertEquals(0, sticker.writes)
    }
    assertEquals(Written.UNUSABLE, writeOn({ null }, message, overwrite = true))
  }

  @Test
  fun `a sticker that was lifted too early can be tried again`() {
    assertEquals(Written.MOVED, put(FakeSticker(isLiftedWhileWriting = true)))
    assertEquals(Written.MOVED, writeOn({ throw IOException("too far away") }, message, overwrite = false))
    assertEquals(Written.MOVED, writeOn({ throw FormatException("half a message") }, message, overwrite = false))
  }
}
