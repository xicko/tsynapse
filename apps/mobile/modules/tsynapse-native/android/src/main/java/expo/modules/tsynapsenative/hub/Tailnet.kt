package expo.modules.tsynapsenative.hub

import android.content.Context
import android.net.ConnectivityManager
import android.net.LinkProperties
import android.net.NetworkCapabilities
import java.net.Inet4Address
import java.net.InetAddress
import java.net.NetworkInterface

private const val TAILSCALE_INTERFACE = "tailscale"

private val tailnetIPv6 = intArrayOf(0xfd, 0x7a, 0x11, 0x5c, 0xa1, 0xe0)

internal val InetAddress.isOnTailnet: Boolean
  get() {
    val bytes = address.map { it.toInt() and 0xff }
    return when (bytes.size) {
      4 -> bytes[0] == 100 && bytes[1] in 64..127
      else -> bytes.take(tailnetIPv6.size) == tailnetIPv6.toList()
    }
  }

internal fun interface Tunnel {
  fun carries(source: InetAddress?): Boolean
}

internal class TailscaleTunnel(private val context: Context) : Tunnel {
  override fun isUp(): Boolean = link() != null

  fun address(): String? = link()
    ?.takeIf { it.interfaceName.orEmpty().startsWith("tun") }
    ?.linkAddresses
    ?.firstNotNullOfOrNull { (it.address as? Inet4Address)?.takeIf(InetAddress::isOnTailnet) }
    ?.hostAddress

  private fun link(): LinkProperties? {
    val networks = context.getSystemService(ConnectivityManager::class.java) ?: return null
    val active = networks.activeNetwork ?: return null
    val isVpn = networks.getNetworkCapabilities(active)?.hasTransport(NetworkCapabilities.TRANSPORT_VPN) == true
    if (!isVpn) return null
    return networks.getLinkProperties(active)?.takeIf { link -> link.linkAddresses.any { it.address.isOnTailnet } }
  }
}

private fun activeInterface(source: InetAddress): String? =
  runCatching { NetworkInterface.getByInetAddress(source)?.takeIf { it.isUp }?.name }.getOrNull()
