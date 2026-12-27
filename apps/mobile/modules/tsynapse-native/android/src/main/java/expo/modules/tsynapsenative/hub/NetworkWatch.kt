package expo.modules.tsynapsenative.hub

import android.content.Context
import android.net.ConnectivityManager
import android.net.LinkProperties
import android.net.Network
import android.net.NetworkCapabilities
import android.net.NetworkRequest
import expo.modules.tsynapsenative.logFailure
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.atomic.AtomicBoolean

internal interface NetworkNews {
  fun arrived()

  fun lost()

  fun networkChanged()

  fun tailnetCameUp()

  fun costChanged()
}

internal class NetworkWatch(context: Context, private val news: NetworkNews) {
  private val networks: ConnectivityManager? = context.getSystemService(ConnectivityManager::class.java)
  private val started = AtomicBoolean()
  private val beneathVpn = ConcurrentHashMap<Network, Boolean>()

  @Volatile
  private var knowsBeneathVpn = false

  private val anyVpn = NetworkRequest.Builder()
    .addTransportType(NetworkCapabilities.TRANSPORT_VPN)
    .removeCapability(NetworkCapabilities.NET_CAPABILITY_NOT_VPN)
    .build()
  private val anyInternet = NetworkRequest.Builder()
    .addCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET)
    .build()

  val isMetered: Boolean
    get() = try {
      activeCapabilities()?.let(::isMetered) == true
    } catch (failure: RuntimeException) {
      logFailure("asking what the network costs", failure)
      true
    }

  val hasInternet: Boolean
    get() = networks?.allNetworks.orEmpty().any { networks?.getNetworkCapabilities(it)?.reachesTheInternet == true }

  fun start() {
    val networks = networks ?: return
    if (!started.compareAndSet(false, true)) return
    try {
      networks.registerDefaultNetworkCallback(DefaultNetwork())
      networks.registerNetworkCallback(anyVpn, Vpn())
      networks.registerNetworkCallback(anyInternet, BeneathVpn(networks.allNetworks.toSet()))
    } catch (failure: RuntimeException) {
      logFailure("watching the network", failure)
    }
  }

  private fun activeCapabilities(): NetworkCapabilities? {
    val networks = networks ?: return null
    return networks.getNetworkCapabilities(networks.activeNetwork ?: return null)
  }

  private fun isMetered(active: NetworkCapabilities): Boolean = when {
    active.isFree -> false

    active.hasTransport(NetworkCapabilities.TRANSPORT_VPN) && knowsBeneathVpn ->
      beneathVpn.isNotEmpty() && !beneathVpn.containsValue(true)

    else -> true
  }

  private val NetworkCapabilities.reachesTheInternet: Boolean
    get() = !hasTransport(NetworkCapabilities.TRANSPORT_VPN) && hasCapability(NetworkCapabilities.NET_CAPABILITY_VALIDATED)

  private val NetworkCapabilities.isFree: Boolean
    get() = hasCapability(NetworkCapabilities.NET_CAPABILITY_NOT_METERED)

  private inner class DefaultNetwork : ConnectivityManager.NetworkCallback() {
    private var wasFree: Boolean? = null

    override fun onAvailable(network: Network) = news.arrived()

    override fun onLost(network: Network) = news.lost()

    override fun onCapabilitiesChanged(network: Network, capabilities: NetworkCapabilities) {
      val isFree = capabilities.isFree
      if (isFree == wasFree) return
      wasFree = isFree
      news.costChanged()
    }
  }

  private inner class Vpn : ConnectivityManager.NetworkCallback() {
    private val tailnets = ConcurrentHashMap.newKeySet<Network>()

    override fun onLinkPropertiesChanged(network: Network, link: LinkProperties) {
      if (link.linkAddresses.none { it.address.isOnTailnet }) return
      if (tailnets.add(network)) news.tailnetCameUp()
      news.arrived()
    }

    override fun onLost(network: Network) {
      tailnets.remove(network)
      news.lost()
    }
  }

  private inner class BeneathVpn(private val fromBefore: Set<Network>) : ConnectivityManager.NetworkCallback() {
    override fun onAvailable(network: Network) {
      if (network !in fromBefore) news.networkChanged()
    }

    override fun onCapabilitiesChanged(network: Network, capabilities: NetworkCapabilities) {
      val isFree = capabilities.isFree && capabilities.hasCapability(NetworkCapabilities.NET_CAPABILITY_VALIDATED)
      val wasFree = beneathVpn.put(network, isFree)
      knowsBeneathVpn = true
      if (isFree != wasFree) news.costChanged()
    }

    override fun onLost(network: Network) {
      if (beneathVpn.remove(network) != null) news.costChanged()
    }
  }
}
