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

  private fun adb(module: BootModule = BootModule(context)) = WirelessAdb(
    ServiceSettings(fixture.database),
    RootShell(su.searchPath, 20_000),
    module,
    { address },
    { access },
  )

  @After
  fun close() = fixture.close()

  @Test
  fun `asks root to open the port for the address of this phone`() = runBlocking {
    su.answers("started", "result=done", "magisk=yes")
    assertEquals(RootResult.DONE, adb().open())
    assertEquals(listOf("'sh' '-s' '--' 'open' '100.100.1.2'"), su.commands)
    assertEquals(WirelessAdbState(PortAccess.TAILNET, "off", otherModule = false), adb().state())
  }

  @Test
  fun `runs the script of the module as root`() = runBlocking {
    su.does("cat >'${su.file("script").path}'\necho started\necho result=done")
    adb().close()
    assertTrue(BootModule(context).script().contentEquals(su.file("script").readBytes()))
  }

  @Test
  fun `closes a port that an app can reach although it should be limited`() = runBlocking {
    su.answers("started", "result=done")
    access = PortAccess.EVERYWHERE
    assertEquals(RootResult.NOT_LIMITED, adb().open())
    assertEquals(listOf("'sh' '-s' '--' 'open' '100.100.1.2'", "'sh' '-s' '--' 'close'"), su.commands)
  }

  @Test
  fun `does not ask for root without a tailnet`() = runBlocking {
    su.answers("started", "result=done")
    address = null
    assertEquals(RootResult.NO_TAILNET, adb().open())
    assertEquals(RootResult.NO_TAILNET, adb().keepAfterRestart())
    assertEquals(emptyList<String>(), su.commands)
  }

  @Test
  fun `looking at the state never asks for root`() = runBlocking {
    su.answers("started", "result=done")
    assertEquals(WirelessAdbState(PortAccess.TAILNET, "unavailable", otherModule = false), adb().state())
    assertEquals(emptyList<String>(), su.commands)
  }

  @Test
  fun `a phone without root has no state`() = runBlocking {
    assertNull(adb().state())
    assertEquals(RootResult.REFUSED, adb().open())
  }

  @Test
  fun `a refused request changes nothing that is known`() = runBlocking {
    su.answers("started", "result=done", "magisk=yes", "kept=yes", "other-module=yes")
    adb().open()
    val known = adb().state()
    su.does("echo 'Permission denied' >&2\nexit 13")
    assertEquals(RootResult.REFUSED, adb().open())
    assertEquals(RootResult.REFUSED, adb().close())
    assertEquals(known, adb().state())
  }

  @Test
  fun `a script that ends early or says something new has failed`() = runBlocking {
    su.answers("started")
    assertEquals(RootResult.FAILED, adb().open())
    su.answers("started", "result=something new")
    assertEquals(RootResult.FAILED, adb().open())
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
    su.answers("started", "result=done", "magisk=yes", "kept=yes")
    assertEquals(RootResult.DONE, adb().keepAfterRestart())
    val file = "${context.noBackupFilesDir.path}/wireless-adb.zip"
    assertEquals(listOf("'sh' '-s' '--' 'keep' '100.100.1.2' '$file' '${BootModule.SHA256}'"), su.commands)
    assertEquals("on", adb().state()?.afterRestart)
    su.answers("started", "result=done", "magisk=yes", "kept=yes")
    adb().open()
    assertEquals("on", adb().state()?.afterRestart)
  }

  @Test
  fun `asks nobody to run a module that is not the one of the app`() = runBlocking {
    su.answers("started", "result=done", "magisk=yes", "kept=yes")
    val changed = BootModule(folder.root) { "something else".toByteArray() }
    assertEquals(RootResult.WRONG_MODULE, adb(changed).keepAfterRestart())
    assertEquals(RootResult.WRONG_MODULE, adb(changed).open())
    assertEquals(emptyList<String>(), su.commands)
  }

  @Test
  fun `an installed module of another version is outdated`() = runBlocking {
    su.answers("started", "result=done", "magisk=yes", "kept=yes")
    adb().open()
    assertEquals("outdated", adb().state()?.afterRestart)
    adb().keepAfterRestart()
    assertEquals("on", adb().state()?.afterRestart)
  }

  @Test
  fun `notices that the module was removed in Magisk`() = runBlocking {
    su.answers("started", "result=done", "magisk=yes", "kept=yes")
    adb().keepAfterRestart()
    su.answers("started", "result=done", "magisk=yes")
    adb().open()
    assertEquals("off", adb().state()?.afterRestart)
    assertEquals(RootResult.DONE, adb().forgetAfterRestart())
    assertEquals("'sh' '-s' '--' 'forget'", su.commands.last())
  }

  @Test
  fun `a second request waits for the first`() = runBlocking {
    val steps = su.file("steps").path
    su.does("cat >/dev/null\necho in >>'$steps'\nsleep 0.2\necho out >>'$steps'\necho started\necho result=done")
    val adb = adb()
    listOf(async { adb.open() }, async { adb.close() }, async { adb.forgetAfterRestart() }).awaitAll()
    assertEquals(List(3) { listOf("in", "out") }.flatten(), su.file("steps").readLines())
  }
}
