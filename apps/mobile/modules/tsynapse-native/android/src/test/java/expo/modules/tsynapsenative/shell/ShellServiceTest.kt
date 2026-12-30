package expo.modules.tsynapsenative.shell

import android.app.Application
import android.app.Notification
import android.content.ComponentName
import android.content.Intent
import android.content.pm.PackageManager
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.waitUntil
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Job
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertThrows
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.shadows.ShadowLog
import java.io.File
import java.io.IOException

@RunWith(RobolectricTestRunner::class)
class ShellServiceTest {
  private val line = FakeLine()
  private val test = TestServices()
  private val shells = test.current.shells

  @After
  fun close() = test.close()

  @Test
  fun `lives while a shell is open and closes them from the notification`() {
    shells.begin(PhoneShell("1", 0, line))
    val started = shadowOf(context as Application).nextStartedService
    assertEquals(ShellService::class.java.name, started.component?.className)

    val service = Robolectric.buildService(ShellService::class.java, started).create().startCommand(0, 1)
    val notice = shadowOf(service.get()).lastForegroundNotification
    assertEquals("1 shell is open on this phone", notice.extras.getCharSequence(Notification.EXTRA_TITLE))
    assertFalse(shadowOf(service.get()).isStoppedBySelf)

    val closing = Intent(shadowOf(notice.actions.single().actionIntent).savedIntent)
    assertEquals(started.component, closing.component)
    service.withIntent(closing).startCommand(0, 2)
    assertTrue(line.isHungUp)
  }

  @Test
  fun `says how many of them have root`() {
    shells.begin(PhoneShell("1", 0, line))
    shells.begin(PhoneShell("2", 0, FakeLine(), Here.ROOT))
    val service = Robolectric.buildService(ShellService::class.java).create().startCommand(0, 1)
    val notice = shadowOf(service.get()).lastForegroundNotification
    assertEquals("2 shells are open on this phone", notice.extras.getCharSequence(Notification.EXTRA_TITLE))
    assertEquals("1 with root", notice.extras.getCharSequence(Notification.EXTRA_TEXT))
    shells.closeAll()
  }

  @Test
  fun `opens none with root on a phone that has no root`() {
    val without = Shells(context, CoroutineScope(Job()), noteRoot = { error("Nothing was opened") })
    assertFalse(without.hasRoot)
    assertThrows(IOException::class.java) { without.start(Here.ROOT, 80, 24) }
    assertFalse(without.isAnyOpen)
  }

  @Test
  fun `each request for root is noted before it is asked`() {
    val asked = mutableListOf<String>()
    val shells = Shells(context, CoroutineScope(Job()), { File("/no/such/program") }, { asked += "root" })
    assertTrue(runCatching { shells.start(Here.ROOT, 80, 24) }.isFailure)
    assertEquals(listOf("root"), asked)
    assertFalse(shells.isAnyOpen)
  }

  @Test
  fun `what is typed and shown is not in the log of the phone`() {
    shells.begin(PhoneShell("1", 0, line))
    shells.find("1")?.type("typed words".toByteArray())
    waitUntil("it is typed") { line.typed.poll() == "typed words" }
    line.print("shown words")
    line.waitUntilEmpty()
    shells.closeAll()
    waitUntil("it is closed") { !shells.isAnyOpen }
    assertFalse(ShadowLog.getLogs().any { "words" in "${it.msg} ${it.throwable}" })
  }

  @Test
  fun `closes a shell that Android lets no service keep alive`() {
    val refused = Shells(context, CoroutineScope(Job()), keepAlive = { throw IllegalStateException("not allowed now") })
    assertThrows(IOException::class.java) { refused.begin(PhoneShell("1", 0, line)) }
    assertTrue(line.isHungUp)
  }

  @Test
  fun `an open one delays the update of the app until it is closed`() {
    val rest = test.current.rest
    assertTrue(rest.isDeep)
    shells.begin(PhoneShell("1", 0, line))
    assertFalse(rest.isDeep)
    shells.closeAll()
    waitUntil("it is closed") { rest.isDeep }
  }

  @Test
  fun `no other app reaches it`() {
    val name = ComponentName(context, ShellService::class.java)
    assertFalse(context.packageManager.getServiceInfo(name, PackageManager.GET_META_DATA).exported)
  }
}
