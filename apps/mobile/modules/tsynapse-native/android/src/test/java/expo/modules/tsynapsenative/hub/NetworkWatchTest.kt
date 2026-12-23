package expo.modules.tsynapsenative.hub

import android.net.ConnectivityManager
import android.net.InetAddresses
import android.net.LinkAddress
import android.net.LinkProperties
import expo.modules.tsynapsenative.testing.FakeNetworks
import expo.modules.tsynapsenative.testing.context
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.shadows.ShadowNetwork
import org.robolectric.util.ReflectionHelpers
import org.robolectric.util.ReflectionHelpers.ClassParameter

@RunWith(RobolectricTestRunner::class)
class NetworkWatchTest {
  private val networks = context.getSystemService(ConnectivityManager::class.java)
  private val network = ShadowNetwork.newInstance(7)
  private var arrivals = 0
  private var losses = 0
  private var connections = 0
  private var changesOfCost = 0
  private val news = object : NetworkNews {
    override fun arrived() {
      arrivals++
    }

    override fun lost() {
      losses++
    }

    override fun tailnetCameUp() {
      connections++
    }

    override fun costChanged() {
      changesOfCost++
    }
  }
  private val watch = NetworkWatch(context, news)

  private fun linkWith(address: String) = LinkProperties().apply {
    val link = ReflectionHelpers.callConstructor(
      LinkAddress::class.java,
      ClassParameter.from(java.net.InetAddress::class.java, InetAddresses.parseNumericAddress(address)),
      ClassParameter.from(Int::class.javaPrimitiveType, 32),
    )
    ReflectionHelpers.callInstanceMethod<Boolean>(this, "addLinkAddress", ClassParameter.from(LinkAddress::class.java, link))
  }

  @Test
  fun `hears of a new network and of the tailnet, however often it starts`() {
    repeat(3) { watch.start() }
    val callbacks = shadowOf(networks).networkCallbacks
    assertEquals(3, callbacks.size)
    callbacks.forEach { it.onAvailable(network) }
    assertEquals(1, arrivals)
    callbacks.forEach { it.onLinkPropertiesChanged(network, linkWith("192.168.1.5")) }
    assertEquals(1, arrivals)
    callbacks.forEach { it.onLinkPropertiesChanged(network, linkWith("100.64.0.7")) }
    assertEquals(2, arrivals)
  }

  @Test
  fun `tells each connection to the tailnet once, and each loss`() {
    watch.start()
    val callbacks = shadowOf(networks).networkCallbacks
    val all = { news: ConnectivityManager.NetworkCallback.() -> Unit -> callbacks.forEach { it.news() } }
    all { onLinkPropertiesChanged(network, linkWith("10.8.0.2")) }
    assertEquals(0, connections)
    repeat(2) { all { onLinkPropertiesChanged(network, linkWith("100.64.0.7")) } }
    assertEquals(1, connections)
    assertEquals(0, losses)
    all { onLost(network) }
    assertEquals(2, losses)
    all { onLinkPropertiesChanged(network, linkWith("100.64.0.7")) }
    assertEquals(2, connections)
  }

  @Test
  fun `knows what each network costs`() {
    val fake = FakeNetworks()
    fun costOf(arrange: FakeNetworks.() -> Unit): Boolean {
      fake.arrange()
      return watch.isMetered
    }
    assertFalse("Wi-Fi", costOf { onWifi() })
    assertTrue("mobile", costOf { onMobile() })
    assertTrue("a metered hotspot", costOf { onWifi(isMetered = true) })
    assertFalse("a VPN over Wi-Fi", costOf { onVpn(isMetered = false) })
    assertTrue("a VPN over something unknown", costOf { onVpn(isMetered = true) })
    assertFalse("no network", costOf { offline() })
  }

  @Test
  fun `looks beneath a VPN that calls itself metered`() {
    val fake = FakeNetworks()
    fake.onVpn(isMetered = true)
    watch.start()
    assertTrue(watch.isMetered)
    fake.mobileIsBeneath()
    assertTrue(watch.isMetered)
    fake.wifiIsBeneath(isValidated = false)
    assertTrue(watch.isMetered)
    fake.wifiIsBeneath(isMetered = true)
    assertTrue(watch.isMetered)
    fake.wifiIsBeneath()
    assertFalse(watch.isMetered)
    fake.wifiIsLost()
    assertTrue(watch.isMetered)
  }

  @Test
  fun `waits for a network, not for Wi-Fi, when a VPN has none beneath`() {
    val fake = FakeNetworks()
    fake.onVpn(isMetered = true)
    watch.start()
    fake.wifiIsBeneath()
    fake.wifiIsLost()
    assertFalse(watch.isMetered)
  }

  @Test
  fun `tells once when the cost changes`() {
    val fake = FakeNetworks()
    watch.start()
    fun changesAfter(arrange: FakeNetworks.() -> Unit): Int {
      changesOfCost = 0
      fake.arrange()
      return changesOfCost
    }
    assertEquals(1, changesAfter { onVpn(isMetered = false) })
    assertEquals(0, changesAfter { repeat(3) { onVpn(isMetered = false) } })
    assertEquals(1, changesAfter { onVpn(isMetered = true) })
    assertEquals(1, changesAfter { repeat(3) { wifiIsBeneath() } })
    assertEquals(1, changesAfter { wifiIsLost() })
    assertEquals(0, arrivals)
  }
}
