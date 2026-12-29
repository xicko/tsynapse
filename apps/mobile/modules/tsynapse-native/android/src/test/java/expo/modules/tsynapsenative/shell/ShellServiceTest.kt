package expo.modules.tsynapsenative.shell

import android.app.Notification
import android.content.ComponentName
import android.content.Intent
import android.content.pm.PackageManager
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.testing.context
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf

@RunWith(RobolectricTestRunner::class)
class ShellServiceTest {
  private val line = FakeLine()

  @Test
  fun `lives while a shell is open and closes them from the notification`() {
    val shells = Services.of(context).shells
    shells.begin(PhoneShell("1", 0, line))
    val started = shadowOf(context).nextStartedService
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
  fun `no other app reaches it`() {
    val name = ComponentName(context, ShellService::class.java)
    assertFalse(context.packageManager.getServiceInfo(name, PackageManager.GET_META_DATA).exported)
  }
}
