package expo.modules.tsynapsenative.push

import android.Manifest
import android.app.Application
import android.app.Notification
import android.app.NotificationManager
import android.content.ComponentName
import android.content.Intent
import android.content.IntentFilter
import android.os.Bundle
import com.google.firebase.messaging.RemoteMessage
import expo.modules.tsynapsenative.testing.context
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf

@RunWith(RobolectricTestRunner::class)
class PushServiceTest {
  private val service = Robolectric.buildService(PushService::class.java).get()
  private val notifications = context.getSystemService(NotificationManager::class.java)

  @Before
  fun allow() {
    Channels.create(context)
    shadowOf(context as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)
  }

  private fun message(vararg values: Pair<String, String>) = RemoteMessage(
    Bundle().apply { values.forEach { (name, value) -> putString(name, value) } }
  )

  private fun shown(tag: String, body: String, channel: String = "urgent") = message(
    "google.message_id" to "id-of-$tag",
    "gcm.n.e" to "1",
    "gcm.n.title" to "desk",
    "gcm.n.body" to body,
    "gcm.n.tag" to tag,
    "gcm.n.android_channel_id" to channel,
    "category" to "files",
    "fileId" to "file-1",
  )

  @Test
  fun `shows a message while the app is open`() {
    service.onMessageReceived(shown("message-1", "sent you a file"))
    val posted = notifications.activeNotifications.single()
    assertEquals("message-1", posted.tag)
    assertEquals("urgent", posted.notification.channelId)
    assertEquals("desk", posted.notification.extras.getString(Notification.EXTRA_TITLE))
    assertEquals("sent you a file", posted.notification.extras.getString(Notification.EXTRA_TEXT))
  }

  @Test
  fun `the same message shows once and different messages do not replace each other`() {
    service.onMessageReceived(shown("message-1", "one"))
    service.onMessageReceived(shown("message-1", "one"))
    service.onMessageReceived(shown("message-2", "two", channel = "default"))
    assertEquals(setOf("message-1", "message-2"), notifications.activeNotifications.map { it.tag }.toSet())
  }

  @Test
  fun `a shown message opens the app once with what it is about`() {
    val packages = shadowOf(context.packageManager)
    val screen = ComponentName(context, "Screen")
    packages.addActivityIfNotPresent(screen)
    packages.addIntentFilterForActivity(
      screen,
      IntentFilter(Intent.ACTION_MAIN).apply { addCategory(Intent.CATEGORY_LAUNCHER) },
    )
    service.onMessageReceived(shown("message-1", "sent you a file"))
    val intent = shadowOf(notifications.activeNotifications.single().notification.contentIntent).savedIntent
    val opened = mutableListOf<String>()
    assertEquals(mapOf("category" to "files", "fileId" to "file-1"), takeOpenedMessage(intent, opened::add))
    assertEquals(listOf("id-of-message-1"), opened)
  }

  @Test
  fun `shows nothing without text or permission`() {
    service.onMessageReceived(message("category" to "files"))
    shadowOf(context as Application).denyPermissions(Manifest.permission.POST_NOTIFICATIONS)
    service.onMessageReceived(shown("message-1", "one"))
    assertTrue(notifications.activeNotifications.isEmpty())
  }
}
