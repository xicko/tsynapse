package expo.modules.tsynapsenative.bubble

import android.Manifest
import android.app.Application
import android.app.KeyguardManager
import android.app.Notification
import android.app.NotificationManager
import android.content.Intent
import android.os.Bundle
import androidx.core.app.RemoteInput
import com.google.firebase.messaging.RemoteMessage
import expo.modules.tsynapsenative.chat.ChatMessage
import expo.modules.tsynapsenative.push.MessageShade
import expo.modules.tsynapsenative.push.PushService
import expo.modules.tsynapsenative.push.RecentWithdrawals
import expo.modules.tsynapsenative.storage.Removals
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.testing.FakeSessions
import expo.modules.tsynapsenative.testing.REQUEST
import expo.modules.tsynapsenative.testing.SESSION
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.waitUntil
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit

@RunWith(RobolectricTestRunner::class)
class QuickAnswerTest {
  private val services = TestServices()
  private val sessions = FakeSessions(services.hub)
  private val push = Robolectric.buildService(PushService::class.java).get()
  private val notifications = context.getSystemService(NotificationManager::class.java)
  private val keyguard = shadowOf(context.getSystemService(KeyguardManager::class.java))

  @Before
  fun allow() {
    RecentWithdrawals.forgetAll()
    shadowOf(context as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)
    services.current.settings.useHub(services.hub.url)
    services.current.appLock.use(null)
  }

  @After
  fun close() = services.close()

  private fun arrives(key: String = "session:$SESSION", vararg more: Pair<String, String>): Notification {
    val session = arrayOf("category" to "agents", "title" to "Fix the tests", "body" to "Finished on desk", "sessionId" to SESSION)
    return arrivesWith("key" to key, "id" to "7", *session, *more)
  }

  private fun writes(noteId: String, vararg more: Pair<String, String>) = arrivesWith(
    "key" to "note:$noteId",
    "id" to "id of $noteId",
    "category" to "note",
    "noteId" to noteId,
    "deviceId" to "desk-1",
    "title" to "desk",
    "body" to "Is the door shut?",
    *more,
  )

  private fun arrivesWith(vararg fields: Pair<String, String>): Notification {
    push.onMessageReceived(
      RemoteMessage(Bundle().apply { fields.forEach { (name, value) -> putString(name, value) } }),
    )
    return shown(fields.toMap().getValue("key"))
  }

  private fun shown(key: String = "session:$SESSION") =
    notifications.activeNotifications.single { it.tag == key }.notification

  private val Notification.text: String?
    get() = extras.getString(Notification.EXTRA_TEXT)

  private val Notification.field: Notification.Action
    get() = actions.single { it.remoteInputs != null }

  private fun type(notification: Notification, text: String, receiver: QuickAnswer = QuickAnswer()) {
    val action = notification.field
    val intent = Intent(shadowOf(action.actionIntent).savedIntent)
    val fields = action.remoteInputs.map { RemoteInput.Builder(it.resultKey).build() }.toTypedArray()
    RemoteInput.addResultsToIntent(fields, intent, Bundle().apply { putCharSequence(fields.single().resultKey, text) })
    receiver.onReceive(context, intent)
  }

  private fun toldAsRead() =
    Removals(ServiceDatabase(context)).next()?.items.orEmpty().map { "${it.key} ${it.messageId}" }

  @Test
  fun `an answer from the shade goes out once and the message counts as read`() {
    val arrived = arrives()
    assertTrue("the phone has to be unlocked", arrived.actions.single().isAuthenticationRequired)
    type(arrived, "go on")
    waitUntil("it is sent") { shown().text == "Sent" }
    assertEquals(listOf("go on"), sessions.answers)
    assertEquals(0, shown().actions?.size ?: 0)
    assertTrue(shown().timeoutAfter > 0)
    waitUntil("the hub hears it") { toldAsRead() == listOf("session:$SESSION 7") }
  }

  @Test
  fun `an answer that did not go out can be sent again with one press`() {
    sessions.disturb = { if (it.path.endsWith("/messages")) TestHub.problem(503) else null }
    type(arrives(), "go on")
    waitUntil("it says so") { shown().text.orEmpty().startsWith("Not sent") }
    assertEquals("Fix the tests", shown().extras.getString(Notification.EXTRA_TITLE))
    val again = shown().actions.single()
    assertEquals("Send again", again.title.toString())
    assertTrue(again.isAuthenticationRequired)
    sessions.disturb = { null }
    QuickAnswer().onReceive(context, shadowOf(again.actionIntent).savedIntent)
    waitUntil("it is sent") { shown().text == "Sent" }
    assertEquals(listOf("go on"), sessions.answers)
    assertEquals(1, sessions.asked("POST", "/messages").map { it.idempotencyKey }.toSet().size)
  }

  @Test
  fun `an answer that did not go out is there for the app, also after another one was typed`() {
    sessions.disturb = { if (it.path.endsWith("/messages")) TestHub.problem(503) else null }
    val answers = services.current.answers
    val shade = MessageShade(context)
    type(arrives(), "go on")
    waitUntil("it says so") { shade.sendsAgain("session:$SESSION") }
    type(arrives(), "stop there")
    waitUntil("it says so again") { shade.sendsAgain("session:$SESSION") }
    val unsent = answers.unsentInShade()
    assertEquals(setOf("go on" to false, "stop there" to true), unsent.map { it.text to it.isLatest }.toSet())
    assertEquals(setOf(AnswerPlace(SESSION, isInShade = true)), unsent.map { it.place }.toSet())
    assertEquals(sessions.asked("POST", "/messages").map { it.idempotencyKey }.toSet(), unsent.map { it.key }.toSet())
    unsent.forEach { assertTrue(answers.take(it.name, it.text)) }
    assertTrue(answers.unsentInShade().isEmpty())
  }

  @Test
  fun `a reply that did not go out knows its chat`() {
    sessions.disturb = { if (it.path.endsWith("/notes")) TestHub.problem(503) else null }
    type(writes("n1", "chatWith" to "desk-1"), "one")
    type(writes("n2"), "two")
    val shade = MessageShade(context)
    waitUntil("both say so") { listOf("note:n1", "note:n2").all(shade::sendsAgain) }
    val chats = services.current.answers.unsentInShade().associate { (it.place as ChatPlace).message.chatWith to it.text }
    assertEquals(mapOf("desk-1" to "one", null to "two"), chats)
  }

  @Test
  fun `a reply of an earlier version, which names no chat, is offered to nobody`() {
    val kept = mapOf("chat/n1" to Draft("only for you", "sent-before", System.currentTimeMillis()))
    DraftStore(services.current.settings).write(Drafts(services.hub.url, kept))
    assertTrue(services.current.answers.unsentInShade().isEmpty())
  }

  @Test
  fun `an answer that arrives after a long wait takes "Send again" back`() {
    val isSlow = CountDownLatch(1)
    sessions.disturb = {
      if (it.path.endsWith("/messages")) isSlow.await(5, TimeUnit.SECONDS)
      null
    }
    val shade = MessageShade(context)
    type(arrives(), "go on", QuickAnswer(longestWait = 100))
    waitUntil("it says so") { shade.sendsAgain("session:$SESSION") }
    val again = shadowOf(shown().actions.single().actionIntent).savedIntent
    isSlow.countDown()
    waitUntil("it is sent") { shown().text == "Sent" }
    assertFalse(shade.sendsAgain("session:$SESSION"))
    waitUntil("the hub hears it") { toldAsRead() == listOf("session:$SESSION 7") }
    QuickAnswer().onReceive(context, again)
    waitUntil("nothing is left to send") { notifications.activeNotifications.none { it.tag == "session:$SESSION" } }
    assertEquals(listOf("go on"), sessions.answers)
  }

  @Test
  fun `an answer that arrives does not cover a second one that still waits`() {
    val isSlow = CountDownLatch(1)
    sessions.disturb = {
      if (it.path.endsWith("/messages")) isSlow.await(5, TimeUnit.SECONDS)
      null
    }
    val shade = MessageShade(context)
    val arrived = arrives()
    type(arrived, "go on")
    waitUntil("it is on its way") { sessions.asked("POST", "/messages").isNotEmpty() }
    type(arrived, "stop there")
    waitUntil("the second one waits") { shade.sendsAgain("session:$SESSION") }
    isSlow.countDown()
    waitUntil("the hub hears of the first one") { toldAsRead() == listOf("session:$SESSION 7") }
    assertTrue(shade.sendsAgain("session:$SESSION"))
    QuickAnswer().onReceive(context, shadowOf(shown().actions.single().actionIntent).savedIntent)
    waitUntil("the second one is sent") { shown().text == "Sent" }
    assertEquals(listOf("go on", "stop there"), sessions.answers)
  }

  @Test
  fun `nothing goes out while the phone is locked`() {
    keyguard.setIsDeviceLocked(true)
    type(arrives(), "go on")
    waitUntil("it says so") { shown().text.orEmpty().startsWith("Not sent") }
    assertTrue(services.hub.requests.none { it.method == "POST" })
  }

  private fun written() = sessions.asked("POST", "/notes")

  private fun takesNotes() {
    sessions.disturb = { if (it.path.endsWith("/notes")) TestHub.json("{}").setResponseCode(201) else null }
  }

  @Test
  fun `a reply goes where the message was written, and the field says where`() {
    takesNotes()
    val toEveryone = writes("n1")
    val toThisPhone = writes("n2", "chatWith" to "desk-1")
    assertEquals(listOf("Reply", "Copy"), toEveryone.actions.map { it.title.toString() })
    assertTrue("the phone has to be unlocked", toEveryone.field.isAuthenticationRequired)
    assertEquals(
      listOf("To everyone", "To desk"),
      listOf(toEveryone, toThisPhone).map { it.field.remoteInputs.single().label.toString() },
    )
    type(toEveryone, "yes")
    waitUntil("it is sent") { shown("note:n1").text == "Sent" }
    type(toThisPhone, "I am away")
    waitUntil("it is sent") { shown("note:n2").text == "Sent" }
    assertEquals(
      listOf("""{"body":"yes"}""", """{"body":"I am away","recipientId":"desk-1"}"""),
      written().map { it.body },
    )
    waitUntil("the hub hears it") { "note:n1 id of n1" in toldAsRead() && "note:n2 id of n2" in toldAsRead() }
  }

  @Test
  fun `two replies in one chat do not take each other's text`() {
    sessions.disturb = { if (it.path.endsWith("/notes")) TestHub.problem(503) else null }
    val first = writes("n1", "chatWith" to "desk-1")
    val second = writes("n2", "chatWith" to "desk-1")
    type(first, "one")
    type(second, "two")
    val both = listOf("note:n1", "note:n2")
    waitUntil("both say so") { both.all { shown(it).text.orEmpty().startsWith("Not sent") } }
    takesNotes()
    both.forEach { QuickAnswer().onReceive(context, shadowOf(shown(it).actions.single().actionIntent).savedIntent) }
    waitUntil("both are sent") { both.all { shown(it).text == "Sent" } }
    val keys = written().groupBy({ it.json.getString("body") }, { it.idempotencyKey })
    assertEquals(setOf("one", "two"), keys.keys)
    assertTrue("a text keeps its key", keys.values.all { it.size == 2 && it.toSet().size == 1 })
  }

  @Test
  fun `a request has no field, and with the app lock nothing has one`() {
    assertNull(arrives("approval:$REQUEST", "approvalId" to REQUEST).actions)
    services.current.appLock.use(5)
    assertNull(arrives().actions)
  }
}
