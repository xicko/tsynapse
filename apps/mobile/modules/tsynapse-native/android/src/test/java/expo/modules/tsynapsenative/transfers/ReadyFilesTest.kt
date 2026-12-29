package expo.modules.tsynapsenative.transfers

import expo.modules.tsynapsenative.testing.waitUntil
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.net.InetAddress
import java.net.ServerSocket
import java.net.Socket
import java.net.SocketException

private class DeafListener(address: InetAddress) : ServerSocket(0, 1, address) {
  override fun accept(): Socket = throw SocketException("Software caused connection abort")
}

@RunWith(RobolectricTestRunner::class)
class ReadyFilesTest {
  private val here = InetAddress.getLoopbackAddress()

  @Test
  fun `opens another door when nobody listens at the first one any more`() {
    val listeners = ArrayDeque(listOf(DeafListener(here), listenAt(here)))
    val ready = ReadyFiles({ listeners.removeFirst() }) { here }
    val deaf = checkNotNull(ready.openDoor())
    waitUntil("the first door is given up") { !ready.isStillAt(deaf) }

    val next = checkNotNull(ready.openDoor())
    assertNotEquals(deaf.port, next.port)
    ready.leave(deaf)
    assertTrue(ready.isStillAt(next))
    assertEquals(next, ready.openDoor())

    ready.leave(next)
    assertTrue(ready.isStillAt(next))
    ready.leave(next)
    assertFalse(ready.isStillAt(next))
  }
}
