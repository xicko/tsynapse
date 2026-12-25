package expo.modules.tsynapsenative.testing

import android.net.ConnectivityManager
import android.net.LinkAddress
import android.net.LinkProperties
import expo.modules.tsynapsenative.hub.TailscaleTunnel
import org.robolectric.Shadows.shadowOf
import org.robolectric.shadows.ShadowNetworkCapabilities

internal fun tunnelOfTheAppAlone() = TailscaleTunnel(context, { emptyList() }) { null }

internal fun useNetwork(transport: Int, address: String, interfaceName: String = "tun0") {
  val networks = context.getSystemService(ConnectivityManager::class.java)
  val capabilities = ShadowNetworkCapabilities.newInstance()
  shadowOf(capabilities).addTransportType(transport)
  val link = LinkProperties()
  link.interfaceName = interfaceName
  link.setLinkAddresses(listOf(linkAddress(address)))
  shadowOf(networks).setNetworkCapabilities(networks.activeNetwork, capabilities)
  shadowOf(networks).setLinkProperties(networks.activeNetwork, link)
}

private fun linkAddress(address: String): LinkAddress =
  LinkAddress::class.java.getConstructor(String::class.java).newInstance("$address/32")
