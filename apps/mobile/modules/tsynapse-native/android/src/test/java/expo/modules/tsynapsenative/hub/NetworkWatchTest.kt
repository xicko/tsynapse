package expo.modules.tsynapsenative.hub

import android.net.ConnectivityManager
import android.net.InetAddresses
import android.net.LinkAddress
import android.net.LinkProperties
import expo.modules.tsynapsenative.testing.context
import org.junit.Assert.assertEquals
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
  private val watch = NetworkWatch(context) { arrivals++ }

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
    assertEquals(2, callbacks.size)
    callbacks.forEach { it.onAvailable(network) }
    assertEquals(1, arrivals)
    callbacks.forEach { it.onLinkPropertiesChanged(network, linkWith("192.168.1.5")) }
    assertEquals(1, arrivals)
    callbacks.forEach { it.onLinkPropertiesChanged(network, linkWith("100.64.0.7")) }
    assertEquals(2, arrivals)
  }
}
