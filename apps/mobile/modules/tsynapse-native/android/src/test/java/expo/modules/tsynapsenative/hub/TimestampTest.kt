package expo.modules.tsynapsenative.hub

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class TimestampTest {
  @Test
  fun `reads what the hub writes, to the second`() {
    val moment = 1_767_323_045_000
    assertEquals(moment, readTimestamp(timestamp(moment)))
    assertEquals(moment, readTimestamp("2026-01-02T03:04:05Z"))
    assertEquals(moment, readTimestamp("2026-01-02T03:04:05.123456789Z"))
  }

  @Test
  fun `takes nothing that is not a time in UTC`() {
    for (text in listOf("", "soon", "2026-01-02T03:04:05+02:00")) assertNull(readTimestamp(text))
  }
}
