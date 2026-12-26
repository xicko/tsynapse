package expo.modules.tsynapsenative.wireless

import java.io.IOException
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.Socket
import java.net.SocketTimeoutException

internal enum class PortAccess(val value: String) {
  CLOSED("closed"),
  TAILNET("tailnet"),
  EVERYWHERE("everywhere"),
  ;

  companion object {
    private val thisPhone = listOf(
      InetAddress.getByAddress(byteArrayOf(127, 0, 0, 1)),
      InetAddress.getByAddress(ByteArray(15) + 1),
    )

    fun of(port: Int, patienceMillis: Int = 500): PortAccess =
      thisPhone.maxOf { reach(InetSocketAddress(it, port), patienceMillis) }

    private fun reach(address: InetSocketAddress, patienceMillis: Int): PortAccess = try {
      Socket().use { it.connect(address, patienceMillis) }
      EVERYWHERE
    } catch (_: SocketTimeoutException) {
      TAILNET
    } catch (_: IOException) {
      CLOSED
    }
  }
}
