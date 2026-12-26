package expo.modules.sprite

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class PlaybackTest {
  @Test
  fun `sleeps until the next other cell`() {
    val playback = Playback(listOf(0, 0, 0, 1), beat = 100, start = 0)
    assertEquals(0, playback.cellAt(50))
    assertEquals(250L, playback.untilChange(50))
    assertEquals(1, playback.cellAt(300))
    assertEquals(100L, playback.untilChange(300))
    assertEquals(0, playback.cellAt(400))
  }

  @Test
  fun `another start moves it in the circle`() {
    assertEquals(9, Playback(listOf(8, 9, 10), beat = 100, start = 1).cellAt(0))
    assertEquals(10, Playback(listOf(8, 9, 10), beat = 100, start = -1).cellAt(0))
  }

  @Test
  fun `needs no turn for a picture that never changes`() {
    assertNull(Playback(listOf(3, 3), beat = 100, start = 5).untilChange(0))
    assertNull(Playback(emptyList(), beat = 100, start = 5).untilChange(0))
    assertEquals(0, Playback(emptyList(), beat = 100, start = 5).cellAt(0))
  }
}
