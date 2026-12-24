package expo.modules.tsynapsenative.neighbours

import android.content.Context
import android.net.ConnectivityManager
import android.net.LinkAddress
import android.net.LinkProperties
import android.net.NetworkCapabilities
import java.net.Inet4Address
import java.net.InetAddress

internal data class LocalNetwork(
  val networkInterface: String,
  val address: String,
  val prefixLength: Int,
  val router: String?,
) {
  fun holds(other: String): Boolean = other != address && partOf(other) == partOf(address)

  private fun partOf(address: String): Long {
    val number = address.split('.').fold(0L) { all, part -> all * 256 + (part.toLongOrNull() ?: return -1) }
    return number shr (Int.SIZE_BITS - prefixLength)
  }
}

internal class LocalNetworks(context: Context) {
  private val networks = context.getSystemService(ConnectivityManager::class.java)

  fun now(): List<LocalNetwork> = networks?.allNetworks.orEmpty()
    .filter { network -> networks?.getNetworkCapabilities(network)?.let(::isLocal) == true }
    .mapNotNull { networks?.getLinkProperties(it) }
    .flatMap(::networksOf)

  private fun isLocal(network: NetworkCapabilities): Boolean =
    !network.hasTransport(NetworkCapabilities.TRANSPORT_VPN) && localTransports.any(network::hasTransport)

  private fun networksOf(link: LinkProperties): List<LocalNetwork> {
    val name = link.interfaceName ?: return emptyList()
    val router = link.routes.find { it.isDefaultRoute && it.gateway.isUsable() }?.gateway?.hostAddress
    return link.linkAddresses.filter { it.address.isUsable() }.map { localNetwork(name, it, router) }
  }

  private fun localNetwork(name: String, own: LinkAddress, router: String?) =
    LocalNetwork(name, own.address.hostAddress.orEmpty(), own.prefixLength, router)

  private fun InetAddress?.isUsable(): Boolean = this is Inet4Address && !isAnyLocalAddress && !isLinkLocalAddress

  private companion object {
    val localTransports = listOf(NetworkCapabilities.TRANSPORT_WIFI, NetworkCapabilities.TRANSPORT_ETHERNET)
  }
}
