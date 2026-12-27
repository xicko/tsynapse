package expo.modules.tsynapsenative.connection

import android.net.NetworkCapabilities
import expo.modules.tsynapsenative.hub.HubApi
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.hub.TailnetGuard
import expo.modules.tsynapsenative.root.AppOnPhone
import expo.modules.tsynapsenative.root.RootChoice
import expo.modules.tsynapsenative.root.RootDeed
import expo.modules.tsynapsenative.root.RootMemory
import expo.modules.tsynapsenative.testing.FakeSu
import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.installTailscale
import expo.modules.tsynapsenative.testing.tunnelOfTheAppAlone
import expo.modules.tsynapsenative.testing.useNetwork
import kotlinx.coroutines.runBlocking
import org.json.JSONArray
import org.json.JSONObject
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.util.concurrent.TimeUnit

@RunWith(RobolectricTestRunner::class)
class TailscaleRescueTest {
  @get:Rule
  val folder = TemporaryFolder()

  private val fixture = Fixture()
  private val settings = fixture.settings
  private val su by lazy { FakeSu(folder.root).agrees() }
  private val memory = RootMemory(fixture.database)
  private val asked = mutableListOf<String>()
  private var answering = emptySet<String>()
  private var hasInternet = true
  private var now = TimeUnit.DAYS.toMillis(20_000)
  private var whileAsking: () -> Unit = {}
  private val tailnet = TailnetLink(settings, tunnelOfTheAppAlone(), Tailscale(context))
  private val rescue by lazy {
    TailscaleRescue(
      settings = settings,
      hub = HubLink(HubApi(TailnetGuard({ true }, { false }), 2_000), settings),
      tailnet = tailnet,
      root = su.access(fixture.database),
      memory = memory,
      tailscale = AppOnPhone(Tailscale.PACKAGE, 10_354),
      hasInternet = { hasInternet },
      answers = {
        asked += it
        whileAsking()
        it in answering
      },
      now = { now },
    )
  }

  @Before
  fun connect() {
    installTailscale()
    settings.rememberDevice(fixture.hub.url, "phone-1", onTailnet = true)
    su.knows("am")
  }

  @After
  fun close() = fixture.close()

  private fun useWifi() = useNetwork(NetworkCapabilities.TRANSPORT_WIFI, "192.168.1.5")

  private fun useTailnet() = useNetwork(NetworkCapabilities.TRANSPORT_VPN, "100.100.1.2")

  private fun start() = runBlocking { rescue.start() }

  private fun later(minutes: Long) {
    now += TimeUnit.MINUTES.toMillis(minutes)
  }

  private fun device(address: String, os: String = "linux", more: JSONObject.() -> Unit = {}) = JSONObject()
    .put("addresses", JSONArray(listOf("fd7a:115c:a1e0::1", address)))
    .put("os", os)
    .put("online", true)
    .apply(more)

  private fun hubAnswers(vararg devices: JSONObject) {
    fixture.hub.respond = { request ->
      TestHub.json(JSONObject().put("items", JSONArray(devices.toList())).toString()).takeIf { request.path.endsWith("/devices") }
    }
    runBlocking { rescue.hubAnswered(fixture.hub.url) }
  }

  @Test
  fun `ends a Tailscale that is off and starts it without its page`() {
    useWifi()
    assertTrue(start())
    assertEquals(
      listOf(
        "am force-stop --user 0 com.tailscale.ipn",
        "am start --user 0 -p com.tailscale.ipn -a com.tailscale.ipn.CONNECT_VPN",
      ),
      su.commands,
    )
  }

  @Test
  fun `asks an older Tailscale the way it knows`() {
    useWifi()
    su.knows("am", """[ "$1" != start ] || echo 'Error: Activity not started, unable to resolve Intent' >&2""")
    assertTrue(start())
    val last = "am broadcast --user 0 --include-stopped-packages -p com.tailscale.ipn -a com.tailscale.ipn.CONNECT_VPN"
    assertEquals(last, su.commands.last())
  }

  @Test
  fun `a hub that is down itself is no reason, while another computer answers`() {
    hubAnswers(
      device("100.64.0.9"),
      device("100.64.0.8", os = "android"),
      device("100.64.0.7") { put("online", false) },
      device("192.168.0.7"),
      device("100.64.0.1") { put("hostsHub", true) },
    )
    useTailnet()
    answering = setOf("100.64.0.9")
    assertFalse(start())
    assertEquals(listOf("100.64.0.1", "100.64.0.9"), asked)
    later(29)
    assertFalse(start())
    assertEquals("it asks again too soon", 2, asked.size)
    later(1)
    answering = emptySet()
    assertTrue(start())
  }

  @Test
  fun `waits longer each time that it was in vain, until the hub answers again`() {
    useWifi()
    fun pause(): Long {
      var minutes = 0L
      while (!start()) {
        later(30)
        minutes += 30
      }
      return minutes
    }
    assertEquals(listOf(0L, 60, 120, 240, 480, 480), List(6) { pause() })
    hubAnswers()
    assertEquals(30, pause())
  }

  @Test
  fun `reads the other computers once a day`() {
    fun timesRead() = fixture.hub.requests.count { it.path.endsWith("/devices") }
    hubAnswers(device("100.64.0.9"))
    hubAnswers(device("100.64.0.9"))
    assertEquals(1, timesRead())
    later(24 * 60)
    hubAnswers(device("100.64.0.9"))
    assertEquals(2, timesRead())
  }

  @Test
  fun `never works against the owner, without the internet or without root`() {
    useWifi()
    hasInternet = false
    assertFalse(start())
    hasInternet = true
    settings.connectionServiceEnabled = false
    assertFalse(start())
    settings.connectionServiceEnabled = true
    settings.tailnetLeftOff = true
    assertFalse(start())
    settings.tailnetLeftOff = false
    useNetwork(NetworkCapabilities.TRANSPORT_VPN, "10.8.0.2")
    assertFalse(start())
    useWifi()
    rescue
    memory.choice = null
    assertFalse(start())
    assertEquals(emptyList<String>(), su.commands)
    memory.choice = RootChoice.AGREED
    assertTrue("a no before took the turn away", start())
  }

  @Test
  fun `a disconnect while it asks the others is heard`() {
    hubAnswers(device("100.64.0.9"))
    useTailnet()
    whileAsking = tailnet::disconnect
    assertFalse(start())
    assertEquals(emptyList<String>(), su.commands)
  }

  @Test
  fun `the list of what was done with root says when it helped`() {
    rescue.helped()
    assertEquals(RootDeed.TAILSCALE_STARTED, memory.done.single().deed)
  }
}
