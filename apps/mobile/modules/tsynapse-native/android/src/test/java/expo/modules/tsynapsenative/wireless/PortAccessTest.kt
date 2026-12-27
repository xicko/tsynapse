package expo.modules.tsynapsenative.wireless

import org.junit.Assert.assertEquals
import org.junit.Test
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.ServerSocket
import java.net.Socket

class PortAccessTest {
  private val thisComputer = InetAddress.getByAddress(byteArrayOf(127, 0, 0, 1))
  private val thisComputerOverIpv6 = InetAddress.getByAddress(ByteArray(15) + 1)

  @Test
  fun `a port that answers an app is open to everyone`() {
    ServerSocket(0, 50, thisComputer).use { assertEquals(PortAccess.EVERYWHERE, PortAccess.of(it.localPort)) }
  }

  @Test
  fun `a port that refuses is closed`() {
    Socket().use { held ->
      held.bind(InetSocketAddress(0))
      assertEquals(PortAccess.CLOSED, PortAccess.of(held.localPort))
    }
  }

  @Test
  fun `a port that does not even refuse is behind the limit`() {
    withSilentPort { port -> assertEquals(PortAccess.TAILNET, PortAccess.of(port, patienceMillis = 200)) }
  }

  @Test
  fun `a limit for IPv4 alone leaves the port open to everyone`() {
    withSilentPort { port ->
      ServerSocket(port, 50, thisComputerOverIpv6).use {
        assertEquals(PortAccess.EVERYWHERE, PortAccess.of(port, patienceMillis = 200))
      }
    }
  }

  private fun withSilentPort(check: (Int) -> Unit) {
    ServerSocket(0, 1, thisComputer).use { server ->
      val waiting = List(200) {
        Socket().also { socket -> runCatching { socket.connect(InetSocketAddress(thisComputer, server.localPort), 20) } }
      }
      check(server.localPort)
      waiting.forEach(Socket::close)
    }
  }
}
