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

  fun tailnetCameUp()
}

internal class NetworkWatch(private val context: Context, private val news: NetworkNews) {
  private val started = AtomicBoolean()
  private val anyVpn = NetworkRequest.Builder()
    .addTransportType(NetworkCapabilities.TRANSPORT_VPN)
    .removeCapability(NetworkCapabilities.NET_CAPABILITY_NOT_VPN)
    .build()

  fun start() {
    val networks = context.getSystemService(ConnectivityManager::class.java) ?: return
    if (!started.compareAndSet(false, true)) return
    try {
      networks.registerDefaultNetworkCallback(DefaultNetwork())
      networks.registerNetworkCallback(anyVpn, Vpn())
    } catch (failure: RuntimeException) {
      logFailure("watching the network", failure)
    }
  }

  private inner class DefaultNetwork : ConnectivityManager.NetworkCallback() {
    override fun onAvailable(network: Network) = news.arrived()

    override fun onLost(network: Network) = news.lost()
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
}
