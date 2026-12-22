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
import org.junit.Assert.assertNull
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

  private fun useNetwork(transport: Int, address: String, interfaceName: String = "tun0") {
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

  @Test
  fun `the Tailscale app carries a request only while its VPN is the active network`() {
    val tunnel = TailscaleTunnel(context) { null }
    val source = InetAddress.getByName("100.100.1.2")
    useNetwork(NetworkCapabilities.TRANSPORT_WIFI, "192.168.1.5")
    assertFalse(tunnel.carries(source))
    useNetwork(NetworkCapabilities.TRANSPORT_VPN, "10.8.0.2")
    assertFalse(tunnel.carries(source))
    useNetwork(NetworkCapabilities.TRANSPORT_WIFI, "100.100.1.2")
    assertFalse(tunnel.carries(source))
    useNetwork(NetworkCapabilities.TRANSPORT_VPN, "100.100.1.2")
    assertTrue(tunnel.carries(source))
  }

  @Test
  fun `Tailscale without its app carries a request that leaves through its own interface`() {
    useNetwork(NetworkCapabilities.TRANSPORT_WIFI, "192.168.1.5")
    val interfaces = mutableMapOf("100.100.1.2" to "tailscale0", "192.168.1.5" to "wlan0", "100.70.0.9" to "rmnet1")
    val tunnel = TailscaleTunnel(context) { interfaces[it.hostAddress] }
    fun carriesFrom(address: String) = tunnel.carries(InetAddress.getByName(address))

    assertTrue(carriesFrom("100.100.1.2"))
    assertFalse("a request that leaves through the Wi-Fi", carriesFrom("192.168.1.5"))
    assertFalse("a mobile network with an address like those of a tailnet", carriesFrom("100.70.0.9"))
    assertFalse("a request without a source", tunnel.carries(null))
    interfaces.remove("100.100.1.2")
    assertFalse("an interface that went away", carriesFrom("100.100.1.2"))
  }

  @Test
  fun `an address of this device belongs to its active interface`() {
    useNetwork(NetworkCapabilities.TRANSPORT_WIFI, "192.168.1.5")
    assertFalse(TailscaleTunnel(context).carries(InetAddress.getLoopbackAddress()))
    assertFalse(TailscaleTunnel(context).carries(InetAddress.getByName("100.100.1.2")))
  }

  @Test
  fun `tells the address of this phone only inside a tunnel`() {
    val tunnel = TailscaleTunnel(context)
    useNetwork(NetworkCapabilities.TRANSPORT_VPN, "100.100.1.2")
    assertEquals("100.100.1.2", tunnel.address())
    useNetwork(NetworkCapabilities.TRANSPORT_VPN, "100.100.1.2", interfaceName = "wlan0")
    assertNull(tunnel.address())
    useNetwork(NetworkCapabilities.TRANSPORT_CELLULAR, "100.100.1.2")
    assertNull(tunnel.address())
    useNetwork(NetworkCapabilities.TRANSPORT_VPN, "10.8.0.2")
    assertNull(tunnel.address())
    useNetwork(NetworkCapabilities.TRANSPORT_VPN, "fd7a:115c:a1e0::1")
    assertNull(tunnel.address())
  }

  @Test
  fun `tells the address that Tailscale has without its app`() {
    val interfaces = mapOf("192.168.1.5" to "wlan0", "100.70.0.9" to "rmnet1", "fd7a:115c:a1e0::1" to "tailscale0", "100.100.1.2" to "tailscale0")
    fun addressAmong(vararg addresses: String) =
      TailscaleTunnel(context, { addresses.map(InetAddress::getByName) }) { source ->
        interfaces.entries.find { InetAddress.getByName(it.key) == source }?.value
      }.address()

    useNetwork(NetworkCapabilities.TRANSPORT_WIFI, "192.168.1.5")
    assertEquals("100.100.1.2", addressAmong(*interfaces.keys.toTypedArray()))
    assertNull("only other networks", addressAmong("192.168.1.5", "100.70.0.9"))
    assertNull("only IPv6", addressAmong("fd7a:115c:a1e0::1"))
    useNetwork(NetworkCapabilities.TRANSPORT_VPN, "100.100.1.3")
    assertEquals("the app comes first", "100.100.1.3", addressAmong("100.100.1.2"))
  }

  private class TailnetHub : AutoCloseable {
    private val fixture = Fixture()
    var tunnelIsUp = true
    var addressIsOnTailnet = true
    val hub = fixture.hub
    val settings = fixture.settings
    val api = HubApi(TailnetGuard({ tunnelIsUp }, settings::hubIsOnTailnet, { addressIsOnTailnet }), 2_000)
    val link = HubLink(api, settings)

    suspend fun send(): HubAnswer = link.asDevice(hub.url) { url, deviceId -> mirror(url, deviceId, "{}") }

    override fun close() = fixture.close()
  }

  @Test
  fun `remembers that the hub lives on the tailnet`() = runBlocking {
    TailnetHub().use { tailnet ->
      assertTrue(tailnet.send() is HubAnswer.Accepted)
      assertTrue(tailnet.settings.hubIsOnTailnet)
    }
  }

  @Test
  fun `sends nothing to a tailnet address while the tunnel is down`() = runBlocking {
    TailnetHub().use { tailnet ->
      tailnet.tunnelIsUp = false
      assertEquals(HubAnswer.Unreachable, tailnet.send())
      assertFalse(tailnet.settings.hubIsOnTailnet)
      assertTrue(tailnet.hub.requests.isEmpty())
      tailnet.tunnelIsUp = true
      assertTrue(tailnet.send() is HubAnswer.Accepted)
    }
  }

  @Test
  fun `a stranger that answers for the name of a tailnet hub gets nothing`() = runBlocking {
    TailnetHub().use { tailnet ->
      tailnet.send()
      tailnet.hub.requests.clear()
      tailnet.addressIsOnTailnet = false
      for (tunnelIsUp in listOf(true, false)) {
        tailnet.tunnelIsUp = tunnelIsUp
        assertEquals(HubAnswer.Unreachable, tailnet.send())
        assertEquals(HubAnswer.Unreachable, tailnet.link.identify(tailnet.hub.url))
      }
      assertTrue(tailnet.hub.requests.isEmpty())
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
