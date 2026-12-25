package expo.modules.tsynapsenative.tags

import android.nfc.NdefMessage
import android.nfc.NdefRecord
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertThrows
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

private const val ROOM_ON_THE_SMALLEST_USUAL_STICKER = 137

@RunWith(RobolectricTestRunner::class)
class TagRecordTest {
  @Test
  fun `a sticker holds the code and the app and nothing else`() {
    val message = messageOf(CODE, "dev.example.tsynapse")
    assertEquals(listOf(CODE, "dev.example.tsynapse"), message.records.map { String(it.payload) })
    assertEquals(CODE, codeIn(NdefMessage(message.toByteArray())))
    assertTrue(message.byteArrayLength <= ROOM_ON_THE_SMALLEST_USUAL_STICKER)
  }

  @Test
  fun `other stickers have no code`() {
    assertNull(codeIn(null))
    assertNull(codeIn(NdefMessage(NdefRecord.createUri("https://example.com/$CODE"))))
    assertNull(codeIn(NdefMessage(NdefRecord.createMime("application/vnd.tsynapse.tag", "$CODE!".toByteArray()))))
    assertNull(codeIn(NdefMessage(NdefRecord.createMime("text/plain", CODE.toByteArray()))))
  }

  @Test
  fun `only a code can be written`() {
    assertThrows(IllegalArgumentException::class.java) { messageOf("short", "dev.example.tsynapse") }
  }
}
