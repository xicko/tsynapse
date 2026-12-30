package expo.modules.tsynapsenative.clipboard

import android.content.ClipData
import android.content.ClipboardManager
import android.os.IBinder
import android.os.Parcel
import android.os.PersistableBundle
import android.os.Process
import android.util.Base64
import expo.modules.tsynapsenative.root.RootResult
import expo.modules.tsynapsenative.testing.FakeSu
import expo.modules.tsynapsenative.testing.ReceivedRequest
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.waitUntil
import kotlinx.coroutines.runBlocking
import okhttp3.mockwebserver.MockResponse
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.shadows.ShadowBinder

private const val LONGER_THAN_SETTLING = 800L

@RunWith(RobolectricTestRunner::class)
class CopiesOutTest {
  @get:Rule
  val folder = TemporaryFolder()

  private val su by lazy { FakeSu(folder.root) }
  private val test by lazy { TestServices(su.searchPath) }
  private val copies
    get() = test.current.clipboard.copiesOut

  @Before
  fun connect() {
    su.agrees()
    listOf("cmd", "pm").forEach { su.knows(it) }
    test.current.settings.useHub(test.hub.url)
    test.current.clipboard.waysToSend.offer(isShared = true)
    test.hub.respond = { if (it.path == "/api/v1/clips") TestHub.json("{}") else null }
    runBlocking { test.current.phoneRoot.use() }
    clipboardHas("Milk")
  }

  @After
  fun close() {
    ShadowBinder.reset()
    test.close()
  }

  private fun clipboardHas(text: String) {
    val said = Base64.encodeToString(text.toByteArray(), Base64.NO_WRAP)
    su.knows("app_process", "echo 'WARNING: linker'; [ \"$3\" = read ] && echo 'tsynapse-clipboard $said' || echo tsynapse-clipboard")
  }

  private fun turnOn() = runBlocking { copies.turnOn() }

  private fun tell(caller: Int = Process.SYSTEM_UID) {
    ShadowBinder.setCallingUid(caller)
    val data = Parcel.obtain().apply { writeInterfaceToken("android.content.IOnPrimaryClipChangedListener") }
    copies.listener.transact(IBinder.FIRST_CALL_TRANSACTION, data, null, IBinder.FLAG_ONEWAY)
    data.recycle()
  }

  private val asked: List<String>
    get() = su.commands.filter { it.startsWith("app_process") }.map { it.split(" ")[3] }

  private val sent: List<ReceivedRequest>
    get() = test.hub.requests.filter { it.path == "/api/v1/clips" }

  private fun nothingIsRead(act: () -> Unit) {
    val before = asked
    act()
    Thread.sleep(LONGER_THAN_SETTLING)
    assertEquals(before, asked)
    assertEquals(0, sent.size)
  }

  @Test
  fun `it is off until somebody turns it on`() {
    assertFalse(copies.isOn)
    nothingIsRead { tell() }
  }

  @Test
  fun `a copied text goes to the hub, and several at once are read one time`() {
    clipboardHas("Milk\nand “bread”")
    assertEquals(RootResult.DONE, turnOn())
    repeat(3) { tell() }
    waitUntil("the text is at the hub") { sent.isNotEmpty() }
    assertEquals("Milk\nand “bread”", sent.single().json.getString("text"))
    assertFalse(sent.single().json.getBoolean("sensitive"))
    assertEquals(listOf("listen", "read"), asked)
  }

  @Test
  fun `only Android can say that something was copied`() {
    turnOn()
    nothingIsRead { tell(caller = 10_123) }
  }

  @Test
  fun `what arrived from another device is not read and does not go back`() {
    turnOn()
    nothingIsRead {
      copies.weWrite()
      tell()
    }
    tell()
    waitUntil("the next copy is at the hub") { sent.size == 1 }
  }

  @Test
  fun `nothing is read while the clipboard is not shared, also when only the hub knows that`() {
    turnOn()
    test.current.clipboard.waysToSend.offer(isShared = false)
    nothingIsRead { tell() }
    test.current.clipboard.waysToSend.offer(isShared = true)
    test.hub.respond = {
      TestHub.problem(409).setBody("""{"status":409,"type":"urn:tsynapse:clipboard-off"}""")
    }
    tell()
    waitUntil("the phone knows it") { !test.current.clipboard.waysToSend.areOffered }
  }

  @Test
  fun `a text that stays on the phone sends nothing`() {
    clipboardHas("")
    turnOn()
    tell()
    waitUntil("it was looked at") { asked.last() == "read" }
    Thread.sleep(LONGER_THAN_SETTLING)
    assertEquals(0, sent.size)
  }

  @Test
  fun `a text that did not reach the hub is sent again without another look`() {
    turnOn()
    test.hub.respond = { if (sent.size == 1) MockResponse().setResponseCode(502) else TestHub.json("{}") }
    tell()
    waitUntil("it came to the hub again") { sent.size == 2 }
    assertEquals("Milk", sent.last().json.getString("text"))
    assertEquals(listOf("listen", "read"), asked)
  }

  @Test
  fun `the switch ends it, and a new start of the app listens again only while it is on`() {
    turnOn()
    runBlocking { test.startProcess().clipboard.copiesOut.listen() }
    assertEquals(listOf("listen", "listen"), asked)
    runBlocking { copies.turnOff() }
    assertEquals("leave", asked.last())
    nothingIsRead { tell() }
    nothingIsRead { runBlocking { test.startProcess().clipboard.copiesOut.listen() } }
  }

  @Test
  fun `it ends when the root is taken back, and does not come back by itself`() {
    turnOn()
    test.startProcess()
    su.refuses()
    runBlocking { copies.listen() }
    assertFalse(copies.isPossible)
    su.agrees()
    runBlocking { test.current.phoneRoot.use() }
    assertTrue(copies.isPossible)
    assertFalse(copies.isOn)
  }

  @Test
  fun `it ends with the use of root`() {
    turnOn()
    runBlocking { test.current.phoneRoot.stop() }
    assertEquals("leave", asked.last())
    runBlocking { test.current.phoneRoot.use() }
    assertFalse(copies.isOn)
  }

  @Test
  fun `a phone on which it does not work leaves the switch off`() {
    su.knows("app_process", "echo Aborted; exit 134")
    assertEquals(RootResult.FAILED, turnOn())
    assertFalse(copies.isOn)
  }

  @Test
  fun `only the shell of Android gets the listener`() {
    val provider = Robolectric.buildContentProvider(CopyListenerProvider::class.java).create().get()
    fun askAs(caller: Int): IBinder? {
      ShadowBinder.setCallingUid(caller)
      return provider.call(CopyListenerProvider.LISTENER, null, null)?.getBinder(CopyListenerProvider.LISTENER)
    }
    assertNull(askAs(10_123))
    assertNotNull(askAs(SHELL_UID))
  }

  @Test
  fun `a marked text and one that arrived stay on the phone`() {
    fun clip() = ClipData.newPlainText("", "Milk")
    val marked = clip().apply { description.extras = PersistableBundle().apply { putBoolean(IS_SENSITIVE, true) } }
    assertTrue(clip().description.mayLeave)
    assertFalse(marked.description.mayLeave)
    context.getSystemService(ClipboardManager::class.java).setPrimaryClip(clip().markAsArrived())
    assertFalse(context.getSystemService(ClipboardManager::class.java).primaryClipDescription!!.mayLeave)
  }
}
