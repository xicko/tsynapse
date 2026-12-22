package expo.modules.tsynapsenative.hub

import android.content.Context
import android.net.ConnectivityManager
import android.net.NetworkCapabilities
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

internal class TailscaleTunnel(
  private val context: Context,
  private val activeInterfaceOf: (InetAddress) -> String? = ::activeInterface,
) : Tunnel {
  override fun carries(source: InetAddress?): Boolean = isVpnOfTailscale() || isInterfaceOfTailscale(source)

  private fun isInterfaceOfTailscale(source: InetAddress?): Boolean =
    source?.isOnTailnet == true && activeInterfaceOf(source)?.startsWith(TAILSCALE_INTERFACE) == true

  private fun isVpnOfTailscale(): Boolean {
    val networks = context.getSystemService(ConnectivityManager::class.java) ?: return false
    val active = networks.activeNetwork ?: return false
    val isVpn = networks.getNetworkCapabilities(active)?.hasTransport(NetworkCapabilities.TRANSPORT_VPN) == true
    return isVpn && networks.getLinkProperties(active)?.linkAddresses.orEmpty().any { it.address.isOnTailnet }
  }
}

private fun activeInterface(source: InetAddress): String? =
  runCatching { NetworkInterface.getByInetAddress(source)?.takeIf { it.isUp }?.name }.getOrNull()
