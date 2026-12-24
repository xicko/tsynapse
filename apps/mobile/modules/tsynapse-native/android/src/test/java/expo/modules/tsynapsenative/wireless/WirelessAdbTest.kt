package expo.modules.tsynapsenative.wireless

import expo.modules.tsynapsenative.root.RootDeed
import expo.modules.tsynapsenative.root.RootResult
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

  private val test by lazy { WirelessAdbFixture(folder.root) }
  private val su by lazy { test.su }
  private val adb by lazy { test.start() }

  @After
  fun close() = test.close()

  private fun state(port: SeenPort, afterRestart: String, otherModule: Boolean = false, isKeptOpen: Boolean = false) =
    WirelessAdbState(port, afterRestart, otherModule, isKeptOpen)

  @Test
  fun `asks root to open the port for the address of this phone`() = runBlocking {
    test.finds("done", "port=5555", "kept=${BootModule.SHA256}")
    assertEquals(RootResult.DONE, adb.open(5555))
    assertEquals(listOf("open 100.100.1.2 5555"), su.commands)
    assertEquals(listOf(true), test.watching)
    assertEquals(1, test.changes)
    assertEquals(true, adb.state()?.isKeptOpen)
    adb.close()
    assertEquals(false, adb.state()?.isKeptOpen)
    assertEquals(listOf(true, false), test.watching)
    assertEquals(2, test.changes)
    assertEquals(listOf(RootDeed.ADB_OPENED to "5555", RootDeed.ADB_CLOSED to "5555"), test.noted)
  }

  @Test
  fun `learns from root which port the phone uses`() = runBlocking {
    test.finds("done", "port=5556", "other-module=yes")
    assertEquals(RootResult.DONE, adb.askRoot())
    assertEquals(RootResult.DONE, adb.verify(5556))
    assertEquals(listOf("look", "verify 5556"), su.commands)
    assertEquals(state(SeenPort(5556, PortAccess.TAILNET), "off", otherModule = true), adb.state())
    test.finds("other-port", "port=5557")
    assertEquals(RootResult.OTHER_PORT, adb.open(5556))
    assertEquals(5557, adb.state()?.port?.number)
    assertEquals(emptyList<Boolean>(), test.watching)
    assertEquals(false, adb.state()?.isKeptOpen)
  }

  @Test
  fun `runs the script of the module as root`() = runBlocking {
    su.agrees()
    su.knows("sh", "printf '%s' \"$2\" >'${su.file("script").path}'\necho result=done")
    adb.close()
    val script = checkNotNull(BootModule(context).script()).decodeToString()
    assertEquals(script, su.file("script").readText())
  }

  @Test
  fun `closes a port that an app can reach although it should be limited`() = runBlocking {
    test.finds("done")
    test.access = PortAccess.EVERYWHERE
    assertEquals(RootResult.NOT_LIMITED, adb.open(5555))
    assertEquals(listOf("open 100.100.1.2 5555", "close"), su.commands)
    assertEquals(false, adb.state()?.isKeptOpen)
  }

  @Test
  fun `does not call a port closed that could not be closed`() = runBlocking {
    test.access = PortAccess.EVERYWHERE
    su.agrees()
    for (refusal in listOf("exit 13", "echo result=still-open")) {
      su.knowsScripts("case \"$1\" in close) $refusal ;; *) echo result=done ;; esac")
      assertEquals(refusal, RootResult.STILL_OPEN, adb.open(5555))
    }
  }

  @Test
  fun `watches a port whose opening was not answered in time`() = runBlocking {
    su.saysNothing()
    assertEquals(RootResult.NO_ANSWER, test.start(questionMillis = 200).open(5555))
    assertEquals(listOf(true), test.watching)
  }

  @Test
  fun `does not ask for root without a tailnet`() = runBlocking {
    test.finds("done")
    test.address = null
    assertEquals(RootResult.NO_TAILNET, adb.open(5555))
    assertEquals(emptyList<String>(), su.commands)
  }

  @Test
  fun `looking at the state never asks for root`() = runBlocking {
    test.finds("done")
    assertEquals(state(SeenPort(5555, PortAccess.TAILNET), "unknown"), adb.state())
    assertEquals(0, su.timesAsked)
  }

  @Test
  fun `a phone without root has no state`() = runBlocking {
    assertNull(adb.state())
    assertEquals(RootResult.REFUSED, adb.open(5555))
  }

  @Test
  fun `a refused request changes nothing that is known`() = runBlocking {
    test.finds("done", "kept=${BootModule.SHA256}")
    adb.open(5555)
    val known = adb.state()
    val later = test.start()
    su.refuses()
    assertEquals(RootResult.REFUSED, later.open(5556))
    assertEquals(known?.port, later.state()?.port)
    assertEquals(true, later.state()?.isKeptOpen)
  }

  @Test
  fun `a script that ends early or says something new has failed`() = runBlocking {
    su.agrees()
    su.knowsScripts(":")
    assertEquals(RootResult.FAILED, adb.open(5555))
    su.knowsScripts("echo result=something new")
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
  fun `asks nobody to run a module that is not the one of the app`() = runBlocking {
    test.finds("done")
    val changed = test.start(BootModule(folder.root) { "something else".toByteArray() })
    assertEquals(RootResult.WRONG_MODULE, changed.open(5555))
    assertEquals(emptyList<String>(), su.commands)
    assertFalse(test.wish.exists())
  }

  @Test
  fun `a second request waits for the first`() = runBlocking {
    val steps = su.file("steps").path
    su.agrees()
    su.knowsScripts("echo in >>'$steps'\nsleep 0.2\necho out >>'$steps'\necho result=done")
    listOf(async { adb.verify(5555) }, async { adb.close() }, async { adb.askRoot() }).awaitAll()
    assertEquals(List(3) { listOf("in", "out") }.flatten(), su.file("steps").readLines())
  }
}
