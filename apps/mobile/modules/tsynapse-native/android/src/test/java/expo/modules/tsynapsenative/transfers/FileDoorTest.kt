package expo.modules.tsynapsenative.transfers

import expo.modules.tsynapsenative.testing.waitUntil
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.io.IOException
import java.net.InetAddress
import java.net.Socket
import java.net.SocketTimeoutException
import java.util.concurrent.CopyOnWriteArrayList

private const val MOST = 6

@RunWith(RobolectricTestRunner::class)
class FileDoorTest {
  private val here = InetAddress.getLoopbackAddress()
  private val sockets = CopyOnWriteArrayList<Socket>()
  private var door = doorWith(headTimeout = 60_000)

  private fun doorWith(headTimeout: Int) = FileDoor(listenAt(here), mayEnter = { true }, headTimeout) { _, _, _ -> }

  @After
  fun close() {
    sockets.forEach(Socket::close)
    door.close()
  }

  private fun knock() = Socket(here, door.port).also {
    it.soTimeout = 200
    sockets += it
  }

  private fun Socket.isHungUp(): Boolean = try {
    getInputStream().read() == -1
  } catch (_: SocketTimeoutException) {
    false
  } catch (_: IOException) {
    true
  }

  @Test
  fun `one phone cannot take the room of the others`() {
    val visitors = List(MOST) { knock() }
    assertEquals(0, visitors.count { it.isHungUp() })
    waitUntil("one more is sent away") { knock().isHungUp() }
    visitors.first().close()
    waitUntil("there is room again") { !knock().isHungUp() }
  }

  @Test
  fun `hangs up on a phone that says its words too slowly`() {
    door.close()
    door = doorWith(headTimeout = 500)
    val slow = knock()
    waitUntil("it is hung up") {
      runCatching { slow.getOutputStream().write('a'.code) }
      slow.isHungUp()
    }
  }
}
