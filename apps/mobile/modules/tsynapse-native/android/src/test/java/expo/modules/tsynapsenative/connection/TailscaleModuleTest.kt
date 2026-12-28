package expo.modules.tsynapsenative.connection

import android.net.NetworkCapabilities
import expo.modules.tsynapsenative.hub.HubApi
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.hub.TailnetGuard
import expo.modules.tsynapsenative.hub.TailscaleTunnel
import expo.modules.tsynapsenative.root.AppOnPhone
import expo.modules.tsynapsenative.root.RootMemory
import expo.modules.tsynapsenative.testing.FakeSu
import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.useNetwork
import expo.modules.tsynapsenative.testing.waitUntil
import kotlinx.coroutines.runBlocking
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
import java.io.File
import java.net.InetAddress
import java.util.concurrent.TimeUnit

private const val NO_PROCESS = 99_999_999

@RunWith(RobolectricTestRunner::class)
class TailscaleModuleTest {
  @get:Rule
  val folder = TemporaryFolder()

  private val fixture = Fixture()
  private val settings = fixture.settings
  private val su by lazy { FakeSu(folder.root).agrees() }
  private var addresses = listOf("100.64.0.4")
  private var now = TimeUnit.DAYS.toMillis(20_000)
  private val tunnel = TailscaleTunnel(context, { addresses.map(InetAddress::getByName) }) { "tailscale0" }
  private val rescue by lazy {
    TailscaleRescue(
      settings = settings,
      hub = HubLink(HubApi(TailnetGuard({ true }, { false }), 2_000), settings),
      tailnet = TailnetLink(settings, tunnel, Tailscale(context)),
      root = su.access(fixture.database),
      memory = RootMemory(fixture.database),
      tailscale = AppOnPhone(Tailscale.PACKAGE, 10_354),
      hasInternet = { true },
      answers = { false },
      modules = su.file("modules"),
      now = { now },
    )
  }

  @Before
  fun meetTheHub() {
    useNetwork(NetworkCapabilities.TRANSPORT_WIFI, "192.168.1.5")
    settings.rememberDevice(fixture.hub.url, "phone-1", onTailnet = true)
    fixture.hub.respond = { TestHub.json("""{"items":[]}""") }
    su.knows("nsenter", "shift 3\nexec \"$@\"")
    su.knows("setsid", "exec \"$@\"")
    su.knows("pidof", "exit 1")
  }

  @After
  fun close() = fixture.close()

  private fun module(id: String, name: String = "Tailscale"): File = File(su.file("modules"), id).apply {
    mkdirs()
    resolve("module.prop").writeText("id=$id\nname=$name\n")
    resolve("service.sh").writeText("echo \"\${0%/*}\" >>'${su.file("started").path}'\n")
  }

  private fun runs(untilItIsAsked: Int) = su.knows(
    "pidof",
    "[ $(grep -c '^pidof' '${su.file("calls").path}') -le $untilItIsAsked ] && echo $NO_PROCESS",
  )

  private fun started(): List<String> = su.file("started").let { if (it.exists()) it.readLines() else emptyList() }

  private fun hubAnswers() = runBlocking { rescue.hubAnswered(fixture.hub.url) }

  private fun start(): Boolean {
    now += TimeUnit.DAYS.toMillis(1)
    return runBlocking { rescue.start() }
  }

  @Test
  fun `starts the module again when its daemon has ended`() {
    val module = module("magisk-tailscaled")
    module("other", name = "Another module")
    hubAnswers()
    addresses = emptyList()
    assertTrue(start())
    waitUntil("the module started") { started().isNotEmpty() }
    assertEquals(listOf(module.path), started())
  }

  @Test
  fun `ends a daemon that hangs before it starts the module again`() {
    module("magisk-tailscaled")
    su.knows("sleep")
    runs(untilItIsAsked = 1)
    hubAnswers()
    assertTrue(start())
    waitUntil("the module started") { started().isNotEmpty() }
    assertEquals(1, started().size)
  }

  @Test
  fun `leaves the start to a module that brings its daemon back itself`() {
    module("magisk-tailscaled")
    su.knows("sleep")
    runs(untilItIsAsked = 2)
    hubAnswers()
    assertTrue(start())
    assertFalse(su.commands.any { it.startsWith("nsenter") })
  }

  @Test
  fun `leaves a daemon alone that runs without an address`() {
    module("magisk-tailscaled")
    runs(untilItIsAsked = 1)
    hubAnswers()
    addresses = emptyList()
    assertFalse(start())
    assertEquals(listOf("pidof tailscaled"), su.commands)
  }

  @Test
  fun `leaves a module alone that is turned off, goes away or is not the only one`() {
    val module = module("magisk-tailscaled")
    hubAnswers()
    addresses = emptyList()
    for (mark in listOf("disable", "remove")) {
      val file = module.resolve(mark).apply { createNewFile() }
      assertFalse(mark, start())
      file.delete()
    }
    module("second")
    assertFalse("two of them", start())
    assertEquals(emptyList<String>(), su.commands)
  }

  @Test
  fun `asks for no root on a phone that never had such a module`() {
    addresses = emptyList()
    hubAnswers()
    assertFalse(start())
    assertEquals(0, su.timesAsked)
  }
}
