package expo.modules.tsynapsenative.connection

import android.net.NetworkCapabilities
import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.installTailscale
import expo.modules.tsynapsenative.testing.tunnelOfTheAppAlone
import expo.modules.tsynapsenative.testing.useNetwork
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.util.concurrent.TimeUnit

@RunWith(RobolectricTestRunner::class)
class EarlyLookTest {
  private val fixture = Fixture()
  private val settings = fixture.settings
  private val tailnet = TailnetLink(settings, tunnelOfTheAppAlone(), Tailscale(context))
  private val looks = mutableListOf<Long>()
  private var now = 0L
  private val early = EarlyLook(tailnet, looks::add, { now })

  @Before
  fun connect() {
    installTailscale()
    settings.rememberDevice(fixture.hub.url, "phone-1", onTailnet = true)
    useWifi()
  }

  @After
  fun close() = fixture.close()

  private fun useWifi() = useNetwork(NetworkCapabilities.TRANSPORT_WIFI, "192.168.1.5")

  private fun useTailnet() = useNetwork(NetworkCapabilities.TRANSPORT_VPN, "100.100.1.2")

  private fun later() {
    now += TimeUnit.MINUTES.toMillis(5)
  }

  @Test
  fun `looks at once, after a new network when it has settled, and never twice in five minutes`() {
    repeat(3) { early.hubWasSilent() }
    early.networkChanged()
    assertEquals(listOf(0L), looks)
    later()
    early.networkChanged()
    early.hubWasSilent()
    assertEquals(listOf(0L, 30L), looks)
  }

  @Test
  fun `a message brings Tailscale back only when it is off`() {
    useTailnet()
    early.messageArrived()
    assertTrue(looks.isEmpty())
    useWifi()
    early.messageArrived()
    assertEquals(1, looks.size)
  }

  @Test
  fun `leaves the phone alone after a disconnect, and that does not count as a look`() {
    tailnet.disconnect()
    early.networkChanged()
    early.messageArrived()
    assertTrue(looks.isEmpty())
    tailnet.connect()
    early.networkChanged()
    assertEquals(1, looks.size)
  }
}
