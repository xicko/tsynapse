package expo.modules.tsynapsenative.connection

import android.app.Application
import android.content.ComponentName
import android.content.Intent
import android.content.IntentFilter
import android.net.NetworkCapabilities
import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.tunnelOfTheAppAlone
import expo.modules.tsynapsenative.testing.useNetwork
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf

private const val APP = "com.tailscale.ipn"

@RunWith(RobolectricTestRunner::class)
class TailnetLinkTest {
  private val fixture = Fixture()
  private val settings = fixture.settings
  private val link = TailnetLink(settings, tunnelOfTheAppAlone(), Tailscale(context))

  @Before
  fun meetTheHub() {
    settings.rememberDevice(fixture.hub.url, "phone", onTailnet = true)
    useWifi()
  }

  @After
  fun close() = fixture.close()

  private fun useWifi() = useNetwork(NetworkCapabilities.TRANSPORT_WIFI, "192.168.1.5")

  private fun useTailnet() = useNetwork(NetworkCapabilities.TRANSPORT_VPN, "100.100.1.2")

  private fun installTailscale() {
    val screen = ComponentName(APP, "$APP.MainActivity")
    val launcher = IntentFilter(Intent.ACTION_MAIN).apply { addCategory(Intent.CATEGORY_LAUNCHER) }
    shadowOf(context.packageManager).apply {
      addActivityIfNotPresent(screen)
      addIntentFilterForActivity(screen, launcher)
    }
  }

  private fun asked(): List<String> = shadowOf(context as Application).broadcastIntents
    .mapNotNull { it.action?.takeIf { action -> action.startsWith(APP) } }
    .map { it.substringAfterLast('.') }

  @Test
  fun `tells when the tailnet is what is missing`() {
    assertEquals(TailnetState.OFF_WITHOUT_APP, link.state())
    installTailscale()
    assertEquals(TailnetState.OFF, link.state())
    useTailnet()
    assertEquals(TailnetState.OK, link.state())
  }

  @Test
  fun `a hub that was never met on a tailnet does not need one`() {
    installTailscale()
    settings.useHub("http://192.168.1.9:7420")
    assertEquals(TailnetState.OK, link.state())
    link.connectIfOff()
    assertEquals(emptyList<String>(), asked())
  }

  @Test
  fun `connects by itself only while the owner wants the connection`() {
    installTailscale()
    link.connectIfOff()
    assertEquals(listOf("CONNECT_VPN"), asked())

    settings.connectionServiceEnabled = false
    link.connectIfOff()
    settings.connectionServiceEnabled = true
    useTailnet()
    link.connectIfOff()
    assertEquals(1, asked().size)
  }

  @Test
  fun `the app of Tailscale is kept up only for a hub on the tailnet, while the owner wants it`() {
    assertFalse(link.isKeptUp())
    installTailscale()
    assertTrue(link.isKeptUp())
    settings.connectionServiceEnabled = false
    assertFalse(link.isKeptUp())
    settings.connectionServiceEnabled = true
    settings.useHub("http://192.168.1.9:7420")
    assertFalse(link.isKeptUp())
  }

  @Test
  fun `leaves the tailnet off after a disconnect, until it is connected again`() {
    installTailscale()
    link.disconnect()
    link.connectIfOff()
    link.connectUnlessUnwanted()
    assertEquals(listOf("DISCONNECT_VPN"), asked())

    link.connect()
    link.connectUnlessUnwanted()
    assertEquals(listOf("DISCONNECT_VPN", "CONNECT_VPN", "CONNECT_VPN"), asked())

    link.disconnect()
    link.cameUp()
    link.connectIfOff()
    assertEquals(listOf("DISCONNECT_VPN", "CONNECT_VPN"), asked().takeLast(2))
  }

  @Test
  fun `never takes the place of another VPN by itself`() {
    installTailscale()
    useNetwork(NetworkCapabilities.TRANSPORT_VPN, "10.8.0.2")
    link.connectIfOff()
    link.connectUnlessUnwanted()
    assertEquals(emptyList<String>(), asked())
    link.connect()
    assertEquals(listOf("CONNECT_VPN"), asked())
  }
}
