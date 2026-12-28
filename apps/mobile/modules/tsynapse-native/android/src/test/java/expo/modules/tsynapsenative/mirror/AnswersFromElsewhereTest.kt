package expo.modules.tsynapsenative.mirror

import android.app.Application
import android.app.PendingIntent
import android.content.Intent
import android.os.Bundle
import android.service.notification.StatusBarNotification
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationCompat.Action
import androidx.core.app.Person
import androidx.core.app.RemoteInput
import com.google.firebase.messaging.RemoteMessage
import expo.modules.tsynapsenative.push.PushService
import expo.modules.tsynapsenative.storage.fingerprint
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.posted
import expo.modules.tsynapsenative.testing.waitUntil
import org.json.JSONArray
import org.json.JSONObject
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.shadow.api.Shadow
import org.robolectric.shadows.ShadowNotificationListenerService

private const val FIELD = "text of the answer"
private const val WROTE = "org.example.chat.WROTE"
private const val READ = "org.example.chat.READ"
private const val WAITING = "/api/v1/devices/phone-1/notification-answers"

@RunWith(RobolectricTestRunner::class)
class AnswersFromElsewhereTest {
  private val services = TestServices()
  private val push = Robolectric.buildService(PushService::class.java).get()
  private val listener = Robolectric.buildService(MirrorListener::class.java).get()
  private var waiting = JSONArray()

  @Before
  fun connect() {
    val settings = services.current.settings
    settings.useHub(services.hub.url)
    settings.rememberDevice(services.hub.url, "phone-1", onTailnet = false)
    settings.takesAnswersFromElsewhere = true
    services.hub.respond = { request ->
      if (request.method == "POST" && request.path == WAITING) {
        TestHub.json(JSONObject().put("items", waiting).toString()).also { waiting = JSONArray() }
      } else {
        null
      }
    }
    listener.onListenerConnected()
  }

  @After
  fun close() {
    listener.onDestroy()
    services.close()
  }

  private fun intent(name: String) =
    PendingIntent.getBroadcast(context, 0, Intent(name), PendingIntent.FLAG_MUTABLE)

  private fun action(title: String, intent: PendingIntent = intent(READ), change: Action.Builder.() -> Unit = {}) =
    Action.Builder(null, title, intent).apply(change).build()

  private fun answering() = action("Reply", intent(WROTE)) { addRemoteInput(RemoteInput.Builder(FIELD).build()) }

  private fun marking() = action("Mark as read") { setSemanticAction(Action.SEMANTIC_ACTION_MARK_AS_READ) }

  private fun chat(vararg actions: Action, group: String? = null, title: String = "Ana"): StatusBarNotification =
    posted(title = title) {
      if (group != null) {
        val ana = Person.Builder().setName(title).build()
        val me = Person.Builder().setName("Me").build()
        setStyle(
          NotificationCompat.MessagingStyle(me)
            .setGroupConversation(true)
            .setConversationTitle(group)
            .addMessage("Lunch?", 1_000, ana),
        )
      }
      actions.forEach(::addAction)
    }

  private fun show(vararg notifications: StatusBarNotification) {
    val shadow = Shadow.extract<ShadowNotificationListenerService>(listener)
    notifications.forEach(shadow::addActiveNotification)
  }

  private fun ask(
    about: StatusBarNotification,
    title: String = "Ana",
    conversation: String? = null,
    text: String? = null,
    button: String? = null,
  ): String {
    val asked = JSONObject()
      .put("id", "answer-1")
      .put("shownAs", fingerprint(about.key))
      .put("title", title)
      .putOpt("conversation", conversation)
      .putOpt("text", text)
      .putOpt("button", button)
    waiting = JSONArray().put(asked)
    push.onMessageReceived(RemoteMessage(Bundle().apply { putString("nudge", "answers") }))
    return services.hub.requests.last { it.method == "PUT" && it.path == "$WAITING/answer-1" }.json.getString("outcome")
  }

  private fun sent(name: String): List<Intent> =
    shadowOf(context as Application).broadcastIntents.filter { it.action == name }

  private fun mirrored(posted: StatusBarNotification): JSONObject {
    services.hub.stored.clear()
    listener.onNotificationPosted(posted)
    waitUntil("it arrives at the hub") { services.hub.stored.isNotEmpty() }
    return services.hub.stored.single()
  }

  @Test
  fun `names the field and the buttons that work from elsewhere`() {
    val screen = PendingIntent.getActivity(context, 0, Intent("OPEN"), PendingIntent.FLAG_IMMUTABLE)
    val item = mirrored(
      chat(answering(), marking(), action("Delete"), action("Open", screen), action("Pay") { setAuthenticationRequired(true) }),
    )
    assertEquals(true, item.getBoolean("answerable"))
    assertEquals(
      """[{"title":"Mark as read","harmless":true},{"title":"Delete"}]""",
      item.getJSONArray("buttons").toString(),
    )
  }

  @Test
  fun `offers nothing before the owner turned it on`() {
    services.current.settings.takesAnswersFromElsewhere = false
    val item = mirrored(chat(answering(), marking()))
    assertFalse(item.has("answerable") || item.has("buttons"))
  }

  @Test
  fun `writes the answer into the field of the chat`() {
    val chat = chat(marking(), answering())
    show(chat)
    assertEquals("done", ask(chat, text = "At one"))
    val results = RemoteInput.getResultsFromIntent(sent(WROTE).single())
    assertEquals("At one", results?.getCharSequence(FIELD).toString())
    assertEquals(0, sent(READ).size)
  }

  @Test
  fun `presses the button with this title`() {
    val chat = chat(answering(), marking())
    show(chat)
    assertEquals("changed", ask(chat, button = "Delete"))
    assertEquals("done", ask(chat, button = "Mark as read"))
    assertEquals(1, sent(READ).size)
    assertEquals(0, sent(WROTE).size)
  }

  @Test
  fun `sends nothing when the notification is gone or belongs to another chat now`() {
    val chat = chat(answering(), title = "Ben")
    assertEquals("gone", ask(chat, title = "Ben", text = "At one"))
    show(chat)
    assertEquals("changed", ask(chat, title = "Ana", text = "At one"))
    assertEquals(0, sent(WROTE).size)
  }

  @Test
  fun `knows a group again when the app counts its messages in the name`() {
    val chat = chat(answering(), group = "Friends (3 messages)")
    show(chat)
    assertEquals("changed", ask(chat, title = "Family: Ana", conversation = "Family", text = "At one"))
    assertEquals("done", ask(chat, title = "Friends: Ben", conversation = "Friends", text = "At one"))
    assertEquals(1, sent(WROTE).size)
  }

  @Test
  fun `sends nothing after the owner turned it off`() {
    val chat = chat(answering())
    show(chat)
    services.current.settings.takesAnswersFromElsewhere = false
    assertEquals("off", ask(chat, text = "At one"))
    assertEquals(0, sent(WROTE).size)
  }

  @Test
  fun `says that it failed while Android gives no access to the notifications`() {
    val chat = chat(answering())
    show(chat)
    listener.onListenerDisconnected()
    assertEquals("failed", ask(chat, text = "At one"))
  }
}
