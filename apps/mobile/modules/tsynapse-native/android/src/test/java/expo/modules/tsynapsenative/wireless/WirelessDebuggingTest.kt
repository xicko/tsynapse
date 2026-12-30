package expo.modules.tsynapsenative.wireless

import kotlinx.coroutines.awaitCancellation
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.flow.toList
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test
import java.net.InetAddress

class WirelessDebuggingTest {
  private val own = InetAddress.getByName("192.0.2.10")
  private val other = InetAddress.getByName("192.0.2.11")
  private var mayBeOn = true
  private var access = PortAccess.EVERYWHERE

  private fun announcing(vararg found: AnnouncedAdb): Flow<AnnouncedAdb> = flow {
    found.forEach { emit(it) }
    awaitCancellation()
  }

  private suspend fun portOf(announced: Flow<AnnouncedAdb>) =
    WirelessDebugging({ mayBeOn }, announced, { setOf(own) }, { access }).port()

  @Test
  fun `finds the port of this phone among others`() = runTest {
    val announced = announcing(AnnouncedAdb(listOf(other), 41_000), AnnouncedAdb(listOf(other, own), 40_123))
    assertEquals(40_123, portOf(announced))
  }

  @Test
  fun `does not guess when two apps announce ADB on this phone`() = runTest {
    assertNull(portOf(announcing(AnnouncedAdb(listOf(own), 40_123), AnnouncedAdb(listOf(own), 40_124))))
  }

  @Test
  fun `the same port announced twice is one port`() = runTest {
    assertEquals(40_123, portOf(announcing(AnnouncedAdb(listOf(own), 40_123), AnnouncedAdb(listOf(own), 40_123))))
  }

  @Test
  fun `an announcement without an answer does not hold up the others`() = runTest {
    val found = flowOf("silent", "gone", "this").answeredWithin(3_000) { name ->
      when (name) {
        "silent" -> awaitCancellation()
        "gone" -> null
        else -> AnnouncedAdb(listOf(own), 40_123)
      }
    }
    assertEquals(listOf(40_123), found.toList().map { it.port })
  }

  @Test
  fun `does not look while wireless debugging is off`() = runTest {
    mayBeOn = false
    assertNull(portOf(flow { error("nobody should look") }))
  }

  @Test
  fun `an announcement that is left over is not a port`() = runTest {
    access = PortAccess.CLOSED
    assertNull(portOf(announcing(AnnouncedAdb(listOf(own), 40_123))))
  }
}
