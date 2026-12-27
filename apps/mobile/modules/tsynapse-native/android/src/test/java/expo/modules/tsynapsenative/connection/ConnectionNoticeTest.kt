package expo.modules.tsynapsenative.connection

import android.Manifest
import android.app.Application
import android.app.NotificationManager
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.storage.Connection
import expo.modules.tsynapsenative.testing.context
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf

@RunWith(RobolectricTestRunner::class)
class ConnectionNoticeTest {
  private val notifications = context.getSystemService(NotificationManager::class.java)
  private val notice = ConnectionNotice(context)

  @Before
  fun allow() {
    Channels.create(context)
    shadowOf(context as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)
  }

  @Test
  fun `shows one notice at a time and takes it back`() {
    notice.show(Connection.LOST)
    notice.show(Connection.REFUSED)
    notice.show(Connection.LOST)
    val shown = notifications.activeNotifications.single()
    assertEquals(Channels.CONNECTION, shown.notification.channelId)
    notice.show(Connection.AWAY)
    assertEquals(Channels.PROBLEMS, notifications.activeNotifications.single().notification.channelId)
    notice.show(Connection.OK)
    assertTrue(notifications.activeNotifications.isEmpty())
  }

  @Test
  fun `knows when Android would not show it`() {
    assertTrue(notice.mayShow(Connection.LOST))
    shadowOf(notifications).setNotificationsEnabled(false)
    assertFalse(notice.mayShow(Connection.LOST))
    shadowOf(notifications).setNotificationsEnabled(true)
    val channel = notifications.getNotificationChannel(Channels.CONNECTION)
    channel.importance = NotificationManager.IMPORTANCE_NONE
    notifications.createNotificationChannel(channel)
    assertFalse(notice.mayShow(Connection.LOST))
    assertTrue(notice.mayShow(Connection.AWAY))
  }

  @Test
  fun `shows nothing without the permission`() {
    shadowOf(context as Application).denyPermissions(Manifest.permission.POST_NOTIFICATIONS)
    assertFalse(notice.mayShow(Connection.LOST))
    notice.show(Connection.LOST)
    assertTrue(notifications.activeNotifications.isEmpty())
  }

  @Test
  fun `asks only Tailscale to connect`() {
    val tailscale = Tailscale(context)
    tailscale.connect()
    tailscale.disconnect()
    val sent = shadowOf(context as Application).broadcastIntents
    assertEquals(
      listOf("com.tailscale.ipn.CONNECT_VPN", "com.tailscale.ipn.DISCONNECT_VPN"),
      sent.map { it.action },
    )
    assertEquals(setOf("com.tailscale.ipn"), sent.map { it.`package` }.toSet())
  }

  @Test
  fun `opens nothing when Tailscale is not installed`() {
    val tailscale = Tailscale(context)
    assertEquals(false, tailscale.isInstalled)
    assertEquals(false, tailscale.open())
  }
}
