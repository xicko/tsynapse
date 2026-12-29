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
