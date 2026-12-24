package expo.modules.tsynapsenative.neighbours

import expo.modules.tsynapsenative.root.RootAccess
import expo.modules.tsynapsenative.root.RootChoice
import expo.modules.tsynapsenative.root.RootMemory
import expo.modules.tsynapsenative.testing.FakeSu
import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.TestHub
import kotlinx.coroutines.runBlocking
import org.json.JSONArray
import org.json.JSONObject
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.util.concurrent.TimeUnit

@RunWith(RobolectricTestRunner::class)
class NeighbourReporterTest {
  @get:Rule
  val folder = TemporaryFolder()

  private val fixture = Fixture()
  private val memory = RootMemory(fixture.database)
  private val su by lazy { FakeSu(folder.root) }
  private var networks = listOf(LocalNetwork("wlan0", "192.168.0.20", 24, "192.168.0.1"))
  private var clock = 1_800_000_000_000
  private val reporter by lazy {
    NeighbourReporter(fixture.settings, fixture.link, RootAccess(su.shell(), memory), { networks }) { clock }
  }

  @Before
  fun agree() {
    su.agrees()
    finds(
      "direct",
      "192.168.0.1 lladdr 00:00:5e:00:53:ff REACHABLE",
      "192.168.0.40 lladdr 00:00:5e:00:53:09 REACHABLE",
    )
    memory.choice = RootChoice.AGREED
    seeks(sought("n3", "192.168.0.40:41641"))
    runBlocking { fixture.link.identify(fixture.hub.url) }
  }

  @After
  fun close() = fixture.close()

  private fun finds(vararg lines: String) = su.knowsScripts(lines.joinToString("\n") { "echo '$it'" })

  private fun sought(id: String, vararg endpoints: String) =
    JSONObject().put("deviceId", id).put("address", "100.64.0.3").put("endpoints", JSONArray(endpoints.toList()))

  private fun seeks(vararg computers: JSONObject) {
    val list = JSONObject().put("items", JSONArray(computers.toList())).toString()
    val usual = fixture.hub.respond
    fixture.hub.respond = { request ->
      if (request.method == "GET" && request.path.endsWith("/neighbours")) TestHub.json(list) else usual(request)
    }
  }

  private fun report() = runBlocking { reporter.report() }

  private fun told() = fixture.hub.requests.filter { it.method == "PUT" && it.path.endsWith("/neighbours") }

  @Test
  fun `tells the hub the card of a computer that Tailscale reaches directly`() {
    report()
    assertEquals(
      listOf("100.64.0.3  dst=192[.]168[.]0[.]40 sport=[0-9]+ dport=41641  wlan0"),
      su.commands,
    )
    val found = told().single().json.getJSONArray("items")
    assertEquals(1, found.length())
    val card = found.getJSONObject(0)
    val expected = mapOf(
      "deviceId" to "n3",
      "macAddress" to "00:00:5e:00:53:09",
      "address" to "192.168.0.40/24",
      "router" to "00:00:5e:00:53:ff",
    )
    assertEquals(expected, card.keys().asSequence().associateWith(card::getString))
  }

  @Test
  fun `looks at most once an hour`() {
    report()
    report()
    assertEquals(1, told().size)
    clock += TimeUnit.HOURS.toMillis(1)
    report()
    assertEquals(2, told().size)
  }

  @Test
  fun `believes nothing that Tailscale does not reach directly`() {
    finds("192.168.0.40 lladdr 00:00:5e:00:53:09 REACHABLE")
    report()
    assertEquals(1, su.commands.size)
    assertEquals(0, told().size)
  }

  @Test
  fun `looks only on its own network and for addresses that are some`() {
    seeks(
      sought("n3", "172.17.0.1:41641"),
      sought("n4", "192.168.0.41"),
      sought("n5", "192.168.0.41:99999"),
      sought("n6", "\$(reboot):41641"),
      sought("n7"),
    )
    report()
    assertEquals(emptyList<String>(), su.commands)
    assertEquals(0, told().size)
  }

  @Test
  fun `asks nobody without root or without a local network`() {
    memory.choice = null
    report()
    memory.choice = RootChoice.AGREED
    networks = emptyList()
    report()
    assertEquals(0, fixture.hub.requests.count { it.path.endsWith("/neighbours") })
    assertEquals(0, su.timesAsked)
  }

  @Test
  fun `an older hub does not know this and is not asked again soon`() {
    fixture.hub.respond = { request ->
      if (request.path.endsWith("/neighbours")) TestHub.problem(404) else null
    }
    report()
    report()
    assertEquals(1, fixture.hub.requests.count { it.path.endsWith("/neighbours") })
    assertEquals(0, su.timesAsked)
  }

  @Test
  fun `a refusal of Magisk ends the look`() {
    su.refuses()
    report()
    assertEquals(0, told().size)
    assertEquals(RootChoice.REFUSED, memory.choice)
  }
}
