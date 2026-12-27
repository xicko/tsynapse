package expo.modules.tsynapsenative.transfers

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class ReachTest {
  private val reach = Reach()

  private fun fetch(from: Long, to: Long): Boolean {
    reach.beginAt(from)
    return reach.moveTo(to)
  }

  @Test
  fun `a phone that begins again counts as moving three times`() {
    assertTrue(fetch(0, 1_000))
    repeat(3) { assertTrue(fetch(0, 400)) }
    assertEquals(400, reach.now)
    assertFalse(fetch(0, 500))
    assertEquals(400, reach.now)
  }

  @Test
  fun `a new byte lets it begin again as often as before`() {
    assertTrue(fetch(0, 1_000))
    repeat(10) { turn ->
      repeat(3) { assertTrue(fetch(900, 950)) }
      assertTrue(fetch(900, 1_001L + turn))
    }
  }
}
