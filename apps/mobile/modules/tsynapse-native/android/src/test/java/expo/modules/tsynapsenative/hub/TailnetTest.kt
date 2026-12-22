package expo.modules.tsynapsenative.hub

import android.net.ConnectivityManager
import android.net.LinkAddress
import android.net.LinkProperties
import android.net.NetworkCapabilities
import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.context
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.shadows.ShadowNetworkCapabilities
import java.net.InetAddress

@RunWith(RobolectricTestRunner::class)
class TailnetTest {
  private fun isOnTailnet(address: String) = InetAddress.getByName(address).isOnTailnet

  @Test
  fun `knows the addresses of a tailnet`() {
    val tailnet = listOf("100.64.0.0", "100.100.1.2", "100.127.255.255", "fd7a:115c:a1e0::1", "fd7a:115c:a1e0:ab12::5")
    for (address in tailnet) {
      assertTrue(address, isOnTailnet(address))
    }
    for (address in listOf("100.63.255.255", "100.128.0.0", "192.168.1.5", "127.0.0.1", "::1", "fd7a:115c:a1e1::1")) {
      assertFalse(address, isOnTailnet(address))
    }
  }

  private fun useNetwork(transport: Int, address: String) {
    val networks = context.getSystemService(ConnectivityManager::class.java)
    val capabilities = ShadowNetworkCapabilities.newInstance()
    shadowOf(capabilities).addTransportType(transport)
    val link = LinkProperties()
    link.setLinkAddresses(listOf(linkAddress(address)))
    shadowOf(networks).setNetworkCapabilities(networks.activeNetwork, capabilities)
    shadowOf(networks).setLinkProperties(networks.activeNetwork, link)
  }

  private fun linkAddress(address: String): LinkAddress =
    LinkAddress::class.java.getConstructor(String::class.java).newInstance("$address/32")

  @Test
  fun `the tunnel is up only on a tailnet`() {
    val tunnel = TailscaleTunnel(context)
    useNetwork(NetworkCapabilities.TRANSPORT_WIFI, "192.168.1.5")
    assertFalse(tunnel.isUp())
    useNetwork(NetworkCapabilities.TRANSPORT_VPN, "10.8.0.2")
    assertFalse(tunnel.isUp())
    useNetwork(NetworkCapabilities.TRANSPORT_WIFI, "100.100.1.2")
    assertFalse(tunnel.isUp())
    useNetwork(NetworkCapabilities.TRANSPORT_VPN, "100.100.1.2")
    assertTrue(tunnel.isUp())
  }

  @Test
  fun `sends nothing outside the tailnet to a hub that lives on it`() = runBlocking {
    Fixture().use { fixture ->
      var tunnelIsUp = false
      val api = HubApi(TailnetGuard({ tunnelIsUp }, fixture.settings::hubIsOnTailnet), 2_000)
      fixture.settings.rememberDevice(fixture.hub.url, "phone-1", onTailnet = true)

      assertEquals(HubAnswer.Unreachable, api.mirror(fixture.hub.url, "phone-1", "{}"))
      assertTrue(fixture.hub.requests.isEmpty())

      tunnelIsUp = true
      assertTrue(api.mirror(fixture.hub.url, "phone-1", "{}") is HubAnswer.Accepted)
    }
  }

  @Test
  fun `a hub outside the tailnet needs no tunnel`() = runBlocking {
    Fixture().use { fixture ->
      val answer = fixture.link.identify(fixture.hub.url) as HubAnswer.Accepted
      assertFalse(answer.onTailnet)
      assertFalse(fixture.settings.hubIsOnTailnet)
    }
  }
}
