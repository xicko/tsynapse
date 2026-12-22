package expo.modules.tsynapsenative.wireless

import java.io.IOException
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.Socket
import java.net.SocketTimeoutException

internal enum class PortAccess(val value: String) {
  CLOSED("closed"),
  TAILNET("tailnet"),
  EVERYWHERE("everywhere");

  companion object {
    private val thisPhone = InetAddress.getByAddress(byteArrayOf(127, 0, 0, 1))

    fun of(port: Int, patienceMillis: Int = 500): PortAccess = try {
      Socket().use { it.connect(InetSocketAddress(thisPhone, port), patienceMillis) }
      EVERYWHERE
    } catch (_: SocketTimeoutException) {
      TAILNET
    } catch (_: IOException) {
      CLOSED
    }
  }
}
