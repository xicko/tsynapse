package expo.modules.tsynapsenative.neighbours

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class NeighbourTableTest {
  private val table = NeighbourTable.read(
    listOf(
      "direct",
      "192.168.0.1 lladdr 00:00:5e:00:53:ff REACHABLE",
      "192.168.0.40 lladdr 00:00:5e:00:53:09 STALE",
      "192.168.0.41 INCOMPLETE",
      "192.168.0.42 lladdr FAILED",
      "192.168.0.50 lladdr 00:00:5e:00:53:10 DELAY",
      "192.168.0.51 lladdr 00:00:5e:00:53:10 DELAY",
      "",
    ),
  )

  @Test
  fun `finds the card at an address`() {
    assertEquals("00:00:5e:00:53:09", table.cardAt("192.168.0.40"))
    for (unknown in listOf("192.168.0.41", "192.168.0.42", "192.168.0.43", "")) assertNull(table.cardAt(unknown))
  }

  @Test
  fun `does not trust a card that answers for several addresses`() {
    assertNull(table.cardAt("192.168.0.50"))
    assertNull(table.cardAt("192.168.0.51"))
  }

  @Test
  fun `knows the router`() {
    assertEquals("00:00:5e:00:53:ff", table.routerAt("192.168.0.1"))
    assertNull(table.routerAt(null))
  }

  @Test
  fun `a network holds the addresses of its own size`() {
    val network = LocalNetwork("wlan0", "192.168.4.20", 22, "192.168.4.1")
    for (inside in listOf("192.168.4.1", "192.168.7.254")) assertTrue(inside, network.holds(inside))
    for (outside in listOf("192.168.8.1", "192.168.4.20", "10.0.0.1", "", "192.168.4", "a.b.c.d")) {
      assertFalse(outside, network.holds(outside))
    }
  }
}
