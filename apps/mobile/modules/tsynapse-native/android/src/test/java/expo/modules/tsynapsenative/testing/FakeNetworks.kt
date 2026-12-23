package expo.modules.tsynapsenative.testing

import android.net.ConnectivityManager
import android.net.Network
import android.net.NetworkCapabilities
import org.robolectric.Shadows.shadowOf
import org.robolectric.shadows.ShadowNetwork
import org.robolectric.shadows.ShadowNetworkCapabilities

internal class FakeNetworks {
  private val manager = context.getSystemService(ConnectivityManager::class.java)
  private val shadow = shadowOf(manager)
  private val wifi = ShadowNetwork.newInstance(21)
  private val mobile = ShadowNetwork.newInstance(22)

  private fun callback(name: String): ConnectivityManager.NetworkCallback? =
    shadow.networkCallbacks.find { it.javaClass.simpleName == name }

  fun offline() = shadow.setNetworkCapabilities(manager.activeNetwork, null)

  fun onWifi(isMetered: Boolean = false) = use(NetworkCapabilities.TRANSPORT_WIFI, isMetered)

  fun onMobile() = use(NetworkCapabilities.TRANSPORT_CELLULAR, isMetered = true)

  fun onVpn(isMetered: Boolean) = use(NetworkCapabilities.TRANSPORT_VPN, isMetered)

  fun wifiIsBeneath(isMetered: Boolean = false, isValidated: Boolean = true) =
    tell(wifi, capabilities(NetworkCapabilities.TRANSPORT_WIFI, isMetered, isValidated))

  fun mobileIsBeneath() = tell(mobile, capabilities(NetworkCapabilities.TRANSPORT_CELLULAR, isMetered = true))

  fun wifiIsLost() = checkNotNull(callback("BeneathVpn")).onLost(wifi)

  private fun use(transport: Int, isMetered: Boolean) {
    val active = checkNotNull(manager.activeNetwork)
    val capabilities = capabilities(transport, isMetered)
    shadow.setNetworkCapabilities(active, capabilities)
    callback("DefaultNetwork")?.onCapabilitiesChanged(active, capabilities)
  }

  private fun tell(network: Network, capabilities: NetworkCapabilities) =
    checkNotNull(callback("BeneathVpn")).onCapabilitiesChanged(network, capabilities)

  private fun capabilities(transport: Int, isMetered: Boolean, isValidated: Boolean = true): NetworkCapabilities {
    val capabilities = ShadowNetworkCapabilities.newInstance()
    val change = shadowOf(capabilities)
    change.addTransportType(transport)
    change.addCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET)
    if (isValidated) change.addCapability(NetworkCapabilities.NET_CAPABILITY_VALIDATED)
    if (!isMetered) change.addCapability(NetworkCapabilities.NET_CAPABILITY_NOT_METERED)
    return capabilities
  }
}
