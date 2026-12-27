package expo.modules.tsynapsenative.chat

import android.Manifest
import android.app.Application
import android.app.Notification
import android.app.NotificationManager
import android.os.Bundle
import com.google.firebase.messaging.RemoteMessage
import expo.modules.tsynapsenative.push.OnScreen
import expo.modules.tsynapsenative.push.PushService
import expo.modules.tsynapsenative.push.RecentWithdrawals
import expo.modules.tsynapsenative.storage.RemovalKind
import expo.modules.tsynapsenative.storage.Removals
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf

@RunWith(RobolectricTestRunner::class)
class ChatMessagesTest {
  private val services = TestServices()
  private val push = Robolectric.buildService(PushService::class.java).get()
  private val notifications = context.getSystemService(NotificationManager::class.java)

  @Before
  fun allow() {
    RecentWithdrawals.forgetAll()
    shadowOf(context as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)
    services.current.settings.useHub(services.hub.url)
  }

  @After
  fun close() {
    OnScreen.path = null
    services.close()
  }

  private fun arrives(noteId: String, from: String, toEveryone: Boolean = false) {
    val chat = if (toEveryone) mapOf("bundle" to "chat") else mapOf("bundle" to "chat:$from", "chatWith" to from)
    val fields = chat + mapOf(
      "key" to "note:$noteId",
      "id" to noteId,
      "category" to "note",
      "noteId" to noteId,
      "deviceId" to from,
      "title" to from,
      "body" to "hello",
    )
    push.onMessageReceived(
      RemoteMessage(Bundle().apply { fields.forEach { (name, value) -> putString(name, value) } }),
    )
  }

  private fun shown() = notifications.activeNotifications.map { it.tag }.toSet()

  private fun titleOf(tag: String) =
    notifications.activeNotifications.single { it.tag == tag }.notification.extras.getString(Notification.EXTRA_TITLE)

  private fun arrived() = Removals(ServiceDatabase(context)).waiting(RemovalKind.ARRIVED)

  @Test
  fun `each chat is a group of its own, and the one for all says so`() {
    arrives("1", from = "desk", toEveryone = true)
    arrives("2", from = "desk")
    assertEquals(setOf("note:1", "note:2"), shown())
    arrives("3", from = "laptop", toEveryone = true)
    arrives("4", from = "desk")
    assertEquals(setOf("note:1", "note:2", "note:3", "note:4", "chat", "chat:desk"), shown())
    assertEquals(listOf("Everyone", "desk"), listOf("chat", "chat:desk").map(::titleOf))
  }

  @Test
  fun `the channel is called Chat and keeps the settings of the owner under its old id`() {
    arrives("1", from = "desk")
    val channel = notifications.activeNotifications.single().notification.channelId
    assertEquals("notes", channel)
    assertEquals("Chat", notifications.getNotificationChannel(channel).name)
  }

  @Test
  fun `only the chat that is on the screen makes no notification`() {
    OnScreen.path = "/message/desk"
    arrives("1", from = "desk")
    arrives("2", from = "laptop")
    arrives("3", from = "desk", toEveryone = true)
    assertEquals(setOf("note:2", "note:3"), shown())
    OnScreen.path = "/message"
    arrives("4", from = "desk", toEveryone = true)
    arrives("5", from = "desk")
    assertEquals(setOf("note:2", "note:3", "note:5"), shown())
  }

  @Test
  fun `the hub hears which messages for this phone alone have arrived`() {
    OnScreen.path = "/message/desk"
    arrives("1", from = "desk")
    arrives("2", from = "laptop")
    arrives("3", from = "desk", toEveryone = true)
    assertEquals(setOf("1" to "desk", "2" to "laptop"), arrived())
  }

  @Test
  fun `a message that this phone may not show has not arrived`() {
    shadowOf(context as Application).denyPermissions(Manifest.permission.POST_NOTIFICATIONS)
    arrives("1", from = "desk")
    assertEquals(emptySet<Pair<String, String>>(), arrived())
  }
}
