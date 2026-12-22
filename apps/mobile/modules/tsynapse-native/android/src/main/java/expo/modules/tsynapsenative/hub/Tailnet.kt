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

internal class TailscaleTunnel(
  private val context: Context,
  private val ownAddresses: () -> List<InetAddress> = ::addressesOfThisDevice,
  private val activeInterfaceOf: (InetAddress) -> String? = ::activeInterface,
) : Tunnel {
  override fun carries(source: InetAddress?): Boolean = vpnOfTailscale() != null || isInterfaceOfTailscale(source)

  fun address(): String? = (addressOfVpn() ?: addressOfInterface())?.hostAddress

  private fun addressOfVpn(): InetAddress? = vpnOfTailscale()
    ?.takeIf { it.interfaceName.orEmpty().startsWith("tun") }
    ?.linkAddresses
    ?.map { it.address }
    ?.find { it is Inet4Address && it.isOnTailnet }

  private fun addressOfInterface(): InetAddress? =
    ownAddresses().find { it is Inet4Address && isInterfaceOfTailscale(it) }

  private fun isInterfaceOfTailscale(source: InetAddress?): Boolean =
    source?.isOnTailnet == true && activeInterfaceOf(source)?.startsWith(TAILSCALE_INTERFACE) == true

  private fun vpnOfTailscale(): LinkProperties? {
    val networks = context.getSystemService(ConnectivityManager::class.java) ?: return null
    val active = networks.activeNetwork ?: return null
    val isVpn = networks.getNetworkCapabilities(active)?.hasTransport(NetworkCapabilities.TRANSPORT_VPN) == true
    if (!isVpn) return null
    return networks.getLinkProperties(active)?.takeIf { link -> link.linkAddresses.any { it.address.isOnTailnet } }
  }
}

private fun activeInterface(source: InetAddress): String? =
  runCatching { NetworkInterface.getByInetAddress(source)?.takeIf { it.isUp }?.name }.getOrNull()

private fun addressesOfThisDevice(): List<InetAddress> =
  runCatching { NetworkInterface.getNetworkInterfaces().toList().flatMap { it.inetAddresses.toList() } }
    .getOrDefault(emptyList())
