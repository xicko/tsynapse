package expo.modules.tsynapsenative

import android.app.Application
import android.content.ComponentName
import android.content.Intent
import android.content.pm.PackageManager
import android.provider.Settings
import expo.modules.tsynapsenative.mirror.MirrorListener
import expo.modules.tsynapsenative.testing.context
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf

@RunWith(RobolectricTestRunner::class)
class SystemScreensTest {
  private val application = shadowOf(context as Application)
  private val screens = SystemScreens(context)

  private fun assertOpens(action: String, open: () -> Boolean): Intent {
    assertTrue(open())
    return application.nextStartedActivity.also { assertEquals(action, it.action) }
  }

  @Test
  fun `opens the settings of this app`() {
    val thisApp = "package:${context.packageName}"
    assertEquals(thisApp, assertOpens(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, screens::openAppInfo).dataString)
    assertEquals(
      thisApp,
      assertOpens(
        Settings.ACTION_REQUEST_IGNORE_BATTERY_OPTIMIZATIONS,
        screens::askForUnrestrictedBattery,
      ).dataString,
    )
    assertEquals(
      context.packageName,
      assertOpens(Settings.ACTION_APP_NOTIFICATION_SETTINGS, screens::openNotificationSettings)
        .getStringExtra(Settings.EXTRA_APP_PACKAGE),
    )
    assertEquals(
      "approvals",
      assertOpens(Settings.ACTION_CHANNEL_NOTIFICATION_SETTINGS) { screens.openChannelSettings("approvals") }
        .getStringExtra(Settings.EXTRA_CHANNEL_ID),
    )
    assertEquals(
      MirrorListener.component(context).flattenToString(),
      assertOpens(Settings.ACTION_NOTIFICATION_LISTENER_DETAIL_SETTINGS, screens::openMirrorSettings)
        .getStringExtra(Settings.EXTRA_NOTIFICATION_LISTENER_COMPONENT_NAME),
    )
  }

  @Test
  fun `opens the page of Android for the bubbles of this app, or the next best one`() {
    assertEquals(
      context.packageName,
      assertOpens(Settings.ACTION_APP_NOTIFICATION_BUBBLE_SETTINGS, screens::openBubbleSettings)
        .getStringExtra(Settings.EXTRA_APP_PACKAGE),
    )
  }

  @Test
  fun `opens the screen where USB debugging is turned on`() {
    assertOpens(Settings.ACTION_APPLICATION_DEVELOPMENT_SETTINGS, screens::openDeveloperOptions)
  }

  @Test
  fun `says when the phone has no such screen`() {
    application.checkActivities(true)
    assertFalse(screens.openMirrorSettings())
    assertFalse(screens.askForUnrestrictedBattery())
  }

  @Test
  fun `only the system can reach the listener, and it does not send ongoing notifications`() {
    val packages = context.packageManager
    val listener = packages.getServiceInfo(MirrorListener.component(context), PackageManager.GET_META_DATA)
    assertFalse(listener.exported)
    assertEquals("android.permission.BIND_NOTIFICATION_LISTENER_SERVICE", listener.permission)
    assertEquals("ongoing", listener.metaData.getString("android.service.notification.disabled_filter_types"))
  }

  @Test
  fun `starts after a restart of the phone and after an update`() {
    for (action in listOf(Intent.ACTION_BOOT_COMPLETED, Intent.ACTION_MY_PACKAGE_REPLACED)) {
      val receivers = context.packageManager
        .queryBroadcastReceivers(Intent(action).setPackage(context.packageName), 0)
        .map { ComponentName(it.activityInfo.packageName, it.activityInfo.name).shortClassName }
      assertTrue(action, receivers.any { it.endsWith("RestartReceiver") })
    }
  }
}
