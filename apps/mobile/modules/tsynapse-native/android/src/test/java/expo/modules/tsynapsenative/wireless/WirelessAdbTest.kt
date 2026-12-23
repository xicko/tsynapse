package expo.modules.tsynapsenative.wireless

import expo.modules.tsynapsenative.storage.ServiceSettings
import expo.modules.tsynapsenative.testing.FakeSu
import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.context
import kotlinx.coroutines.async
import kotlinx.coroutines.awaitAll
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class WirelessAdbTest {
  @get:Rule
  val folder = TemporaryFolder()

  private val su by lazy { FakeSu(folder.root) }
  private val fixture = Fixture()
  private var address: String? = "100.100.1.2"
  private var access = PortAccess.TAILNET
  private val watching = mutableListOf<Boolean>()
  private var changes = 0
  private val wish by lazy { folder.root.resolve("wish") }
  private val adb by lazy { adb() }

  private fun adb(module: BootModule = BootModule(context), patienceMillis: Long = 20_000) = WirelessAdb(
    ServiceSettings(fixture.database),
    RootShell(su.searchPath, patienceMillis),
    module,
    wish,
    { address },
    { SeenPort(fixture.settings.adbPort ?: 5555, access) },
    PortWatch({ error("looks only later") }, PortNotice(context), watching::add),
    { changes++ },
  )

  private fun finds(result: String, vararg facts: String) = su.answers("started", "result=$result", "magisk=yes", *facts)

  @After
  fun close() = fixture.close()

  @Test
  fun `asks root to open the port for the address of this phone`() = runBlocking {
    finds("done", "port=5555")
    assertEquals(RootResult.DONE, adb.open(5555))
    assertEquals(listOf("'sh' '-s' '--' 'open' '100.100.1.2' '5555'"), su.commands)
    assertEquals(WirelessAdbState(SeenPort(5555, PortAccess.TAILNET), "off", otherModule = false), adb.state())
    assertEquals(listOf(true), watching)
    assertEquals(1, changes)
    adb.close()
    assertEquals(listOf(true, false), watching)
    assertEquals(2, changes)
  }

  @Test
  fun `learns from root which port the phone uses`() = runBlocking {
    finds("done", "port=5556", "other-module=yes")
    assertEquals(RootResult.DONE, adb.askRoot())
    assertEquals(RootResult.DONE, adb.verify(5556))
    assertEquals(listOf("'sh' '-s' '--' 'look'", "'sh' '-s' '--' 'verify' '5556'"), su.commands)
    assertEquals(WirelessAdbState(SeenPort(5556, PortAccess.TAILNET), "off", otherModule = true), adb.state())
    finds("other-port", "port=5557")
    assertEquals(RootResult.OTHER_PORT, adb.open(5556))
    assertEquals(5557, adb.state()?.port?.number)
    assertEquals(emptyList<Boolean>(), watching)
  }

  @Test
  fun `runs the script of the module as root`() = runBlocking {
    su.does("cat >'${su.file("script").path}'\necho started\necho result=done")
    adb.close()
    assertTrue(BootModule(context).script().contentEquals(su.file("script").readBytes()))
  }

  @Test
  fun `closes a port that an app can reach although it should be limited`() = runBlocking {
    finds("done")
    access = PortAccess.EVERYWHERE
    assertEquals(RootResult.NOT_LIMITED, adb.open(5555))
    assertEquals(listOf("'sh' '-s' '--' 'open' '100.100.1.2' '5555'", "'sh' '-s' '--' 'close'"), su.commands)
  }

  @Test
  fun `does not call a port closed that could not be closed`() = runBlocking {
    access = PortAccess.EVERYWHERE
    for (refusal in listOf("exit 13", "echo started\necho result=still-open")) {
      su.does("cat >/dev/null\ncase \"$2\" in *close*) $refusal ;; *) echo started; echo result=done ;; esac")
      assertEquals(refusal, RootResult.STILL_OPEN, adb.open(5555))
    }
  }

  @Test
  fun `watches a port whose opening was not answered in time`() = runBlocking {
    su.does("exec sleep 60")
    assertEquals(RootResult.NO_ANSWER, adb(patienceMillis = 200).open(5555))
    assertEquals(listOf(true), watching)
  }

  @Test
  fun `does not ask for root without a tailnet`() = runBlocking {
    su.answers("started", "result=done")
    address = null
    assertEquals(RootResult.NO_TAILNET, adb.open(5555))
    assertEquals(RootResult.NO_TAILNET, adb.keepAfterRestart(5555))
    assertEquals(emptyList<String>(), su.commands)
  }

  @Test
  fun `looking at the state never asks for root`() = runBlocking {
    su.answers("started", "result=done")
    assertEquals(WirelessAdbState(SeenPort(5555, PortAccess.TAILNET), "unknown", otherModule = false), adb.state())
    assertEquals(emptyList<String>(), su.commands)
  }

  @Test
  fun `a phone without root has no state`() = runBlocking {
    assertNull(adb.state())
    assertEquals(RootResult.REFUSED, adb.open(5555))
  }

  @Test
  fun `a refused request changes nothing that is known`() = runBlocking {
    finds("done", "kept=${BootModule.SHA256}", "other-module=yes")
    adb.keepAfterRestart(5555)
    val known = adb.state()
    assertEquals("on", known?.afterRestart)
    su.does("echo 'Permission denied' >&2\nexit 13")
    assertEquals(RootResult.REFUSED, adb.open(5555))
    assertEquals(RootResult.REFUSED, adb.close())
    assertEquals(RootResult.REFUSED, adb.keepAfterRestart(5555))
    assertEquals(known, adb.state())
  }

  @Test
  fun `a script that ends early or says something new has failed`() = runBlocking {
    su.answers("started")
    assertEquals(RootResult.FAILED, adb.open(5555))
    su.answers("started", "result=something new")
    assertEquals(RootResult.FAILED, adb.open(5555))
  }

  @Test
  fun `every result of the script has a name in the app`() {
    val script = checkNotNull(BootModule(context).script()).decodeToString()
    val results = Regex("result=([a-z-]+)").findAll(script).map { it.groupValues[1] }.toSet()
    assertTrue(results.size > 5)
    assertEquals(emptySet<String>(), results - RootResult.entries.map { it.value }.toSet())
  }

  @Test
  fun `installs the module with the SHA-256 that root checks again`() = runBlocking {
    finds("done", "kept=${BootModule.SHA256}")
    assertEquals(RootResult.DONE, adb.keepAfterRestart(5557))
    val file = "${context.noBackupFilesDir.path}/wireless-adb.zip"
    val words = listOf("sh", "-s", "--", "keep", "100.100.1.2", "5557", file, BootModule.SHA256, wish.path)
    assertEquals(listOf(shellCommand(words)), su.commands)
    assertEquals("on", adb.state()?.afterRestart)
    assertTrue(wish.exists())
  }

  @Test
  fun `asks nobody to run a module that is not the one of the app`() = runBlocking {
    finds("done", "kept=${BootModule.SHA256}")
    val changed = adb(BootModule(folder.root) { "something else".toByteArray() })
    assertEquals(RootResult.WRONG_MODULE, changed.keepAfterRestart(5555))
    assertEquals(RootResult.WRONG_MODULE, changed.open(5555))
    assertEquals(emptyList<String>(), su.commands)
    assertFalse(wish.exists())
  }

  @Test
  fun `the phone says which version of the module it has`() = runBlocking {
    finds("done", "kept=0123")
    adb.keepAfterRestart(5555)
    assertEquals("outdated", adb.state()?.afterRestart)
    finds("done", "kept=${BootModule.SHA256}")
    adb.askRoot()
    assertEquals("on", adb.state()?.afterRestart)
  }

  @Test
  fun `a new start of the app does not know what happened in Magisk`() = runBlocking {
    finds("done", "kept=${BootModule.SHA256}")
    adb.keepAfterRestart(5555)
    val later = adb()
    assertEquals("unknown", later.state()?.afterRestart)
    finds("done")
    later.askRoot()
    assertEquals("off", later.state()?.afterRestart)
    assertFalse(wish.exists())
  }

  @Test
  fun `the wish to open the port after a restart is only kept after a yes of root`() = runBlocking {
    su.does("exit 13")
    assertEquals(RootResult.REFUSED, adb.keepAfterRestart(5555))
    assertFalse(wish.exists())
    finds("not-installed")
    assertEquals(RootResult.NOT_INSTALLED, adb.keepAfterRestart(5555))
    assertFalse(wish.exists())
  }

  @Test
  fun `the port stays closed after a restart even when root is refused`() = runBlocking {
    finds("done", "kept=${BootModule.SHA256}")
    adb.keepAfterRestart(5555)
    su.does("exit 13")
    assertEquals(RootResult.DONE, adb.forgetAfterRestart())
    assertFalse(wish.exists())
    assertEquals("off", adb.state()?.afterRestart)
  }

  @Test
  fun `a phone without Magisk cannot open the port after a restart`() = runBlocking {
    su.answers("started", "result=done")
    adb.askRoot()
    assertEquals("unavailable", adb.state()?.afterRestart)
  }

  @Test
  fun `a second request waits for the first`() = runBlocking {
    val steps = su.file("steps").path
    su.does("cat >/dev/null\necho in >>'$steps'\nsleep 0.2\necho out >>'$steps'\necho started\necho result=done")
    listOf(async { adb.open(5555) }, async { adb.close() }, async { adb.forgetAfterRestart() }).awaitAll()
    assertEquals(List(3) { listOf("in", "out") }.flatten(), su.file("steps").readLines())
  }
}
