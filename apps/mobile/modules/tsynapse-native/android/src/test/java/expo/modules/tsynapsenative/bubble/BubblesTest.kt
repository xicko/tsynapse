package expo.modules.tsynapsenative.bubble

import android.Manifest
import android.app.Application
import android.app.Notification
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.pm.ShortcutManager
import android.os.Bundle
import com.google.firebase.messaging.RemoteMessage
import expo.modules.tsynapsenative.push.OnScreen
import expo.modules.tsynapsenative.push.PushService
import expo.modules.tsynapsenative.push.ReadMessage
import expo.modules.tsynapsenative.push.RecentWithdrawals
import expo.modules.tsynapsenative.push.SwipedAway
import expo.modules.tsynapsenative.testing.BubblyNotifications
import expo.modules.tsynapsenative.testing.FakeSessions
import expo.modules.tsynapsenative.testing.LongLivedShortcuts
import expo.modules.tsynapsenative.testing.OTHER_SESSION
import expo.modules.tsynapsenative.testing.REQUEST
import expo.modules.tsynapsenative.testing.SESSION
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.installAppScreen
import expo.modules.tsynapsenative.testing.waitUntil
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config

@RunWith(RobolectricTestRunner::class)
@Config(shadows = [BubblyNotifications::class, LongLivedShortcuts::class])
class BubblesTest {
  private val services = TestServices()
  private val sessions = FakeSessions(services.hub)
  private val bubbles = services.current.bubbles
  private val push = Robolectric.buildService(PushService::class.java).get()
  private val notifications = context.getSystemService(NotificationManager::class.java)

  @Before
  fun allow() {
    BubblyNotifications.startOver()
    RecentWithdrawals.forgetAll()
    shadowOf(context as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)
    installAppScreen()
    services.current.settings.useHub(services.hub.url)
  }

  @After
  fun close() {
    OnScreen.path = null
    services.close()
  }

  private val shortcuts
    get() = context.getSystemService(ShortcutManager::class.java).dynamicShortcuts.map { it.id }.toSet()

  private fun open(sessionId: String = SESSION, title: String = "Fix the tests") =
    runBlocking { bubbles.open(sessionId, title) }

  private fun find(sessionId: String = SESSION): Notification? =
    notifications.activeNotifications.find { it.tag == "session:$sessionId" && it.id == 2 }?.notification

  private val Notification.texts: List<String>
    get() = Notification.MessagingStyle.Message
      .getMessagesFromBundleArray(extras.getParcelableArray(Notification.EXTRA_MESSAGES))
      .map { it.text.toString() }

  private fun message(vararg values: Pair<String, String>, sentAt: Long = System.currentTimeMillis()) = RemoteMessage(
    Bundle().apply {
      putLong("google.sent_time", sentAt)
      values.forEach { (name, value) -> putString(name, value) }
    },
  )

  private fun outcome(body: String, id: String = body, sentAt: Long = System.currentTimeMillis()) = message(
    "category" to "agents",
    "key" to "session:$SESSION",
    "id" to id,
    "title" to "Fix the tests",
    "body" to body,
    "sessionId" to SESSION,
    sentAt = sentAt,
  )

  private fun request(id: String = REQUEST, endsIn: Long = 600_000) = message(
    "category" to "agents",
    "key" to "approval:$id",
    "id" to id,
    "title" to "Fix the tests",
    "body" to "desk waits for your answer: Bash",
    "sessionId" to SESSION,
    "approvalId" to id,
    "endsIn" to endsIn.toString(),
  )

  private fun withdrawal(vararg keys: String) =
    message("withdrawn" to keys.joinToString(" "), sentAt = System.currentTimeMillis() + 1_000)

  @Test
  fun `a press opens a bubble without a sound and without a line in the shade`() {
    assertEquals(BubbleOutcome.OPENED, open())
    val drawn = checkNotNull(find())
    val bubble = checkNotNull(drawn.bubbleMetadata)
    assertTrue(bubble.autoExpandBubble)
    assertTrue(bubble.isNotificationSuppressed)
    assertEquals("quiet", drawn.channelId)
    assertEquals("session:$SESSION", drawn.shortcutId)
    assertEquals(setOf("session:$SESSION"), shortcuts)
    val page = shadowOf(checkNotNull(bubble.intent))
    assertEquals(BubbleActivity::class.java.name, page.savedIntent.component?.className)
    assertTrue("Android refuses another one", page.flags and PendingIntent.FLAG_MUTABLE != 0)
    assertEquals(SESSION, sessionIdOf(page.savedIntent))
    assertTrue("a press asks the hub for nothing", services.hub.requests.isEmpty())
  }

  @Test
  fun `nothing becomes a bubble by itself`() {
    push.onMessageReceived(outcome("Finished on desk"))
    assertNull(find())
    assertNull(notifications.activeNotifications.single().notification.bubbleMetadata)
    assertEquals(emptySet<String>(), shortcuts)
  }

  @Test
  fun `says why no bubble can open and leaves nothing behind`() {
    BubblyNotifications.preference = NotificationManager.BUBBLE_PREFERENCE_NONE
    assertEquals(BubbleOutcome.BUBBLES_OFF, open())
    BubblyNotifications.preference = NotificationManager.BUBBLE_PREFERENCE_SELECTED
    assertEquals(BubbleOutcome.BUBBLES_OFF, open())
    BubblyNotifications.preference = NotificationManager.BUBBLE_PREFERENCE_ALL
    BubblyNotifications.areOnForThePhone = false
    assertEquals(BubbleOutcome.BUBBLES_OFF, open())
    BubblyNotifications.areOnForThePhone = true
    BubblyNotifications.showsThem = false
    assertEquals(BubbleOutcome.NOT_SHOWN, open())
    shadowOf(context as Application).denyPermissions(Manifest.permission.POST_NOTIFICATIONS)
    assertEquals(BubbleOutcome.MESSAGES_OFF, open())
    assertEquals(emptySet<String>(), shortcuts)
    assertTrue(notifications.activeNotifications.isEmpty())
  }

  @Test
  fun `opens by itself when the owner comes back from the settings`() {
    BubblyNotifications.preference = NotificationManager.BUBBLE_PREFERENCE_NONE
    open()
    bubbles.appCameToFront()
    BubblyNotifications.preference = NotificationManager.BUBBLE_PREFERENCE_ALL
    bubbles.appCameToFront()
    Thread.sleep(700)
    assertNull("the owner did not go to the settings", find())
    BubblyNotifications.preference = NotificationManager.BUBBLE_PREFERENCE_NONE
    open()
    bubbles.waitForSettings()
    BubblyNotifications.preference = NotificationManager.BUBBLE_PREFERENCE_ALL
    bubbles.appCameToFront()
    waitUntil("the bubble is there") { find()?.bubbleMetadata?.autoExpandBubble == true }
  }

  @Test
  fun `a message of the session shows the dot and takes the place of the ordinary one`() {
    open()
    push.onMessageReceived(outcome("Finished on desk"))
    val drawn = checkNotNull(find())
    assertEquals(1, notifications.activeNotifications.size)
    assertEquals("agents", drawn.channelId)
    assertEquals(listOf("Finished on desk"), drawn.texts)
    assertFalse(checkNotNull(drawn.bubbleMetadata).isNotificationSuppressed)
    assertFalse(checkNotNull(drawn.bubbleMetadata).autoExpandBubble)
    assertEquals("the first time it rings", true, BubblyNotifications.rings.last())
    push.onMessageReceived(outcome("Finished on desk"))
    assertEquals("the same one does not ring again", false, BubblyNotifications.rings.last())
    assertTrue("nothing asks the hub", services.hub.requests.none { "agent" in it.path })
  }

  @Test
  fun `a request keeps its channel and goes when it was answered elsewhere`() {
    open()
    push.onMessageReceived(outcome("Nothing new for 20 minutes"))
    push.onMessageReceived(request())
    val asking = checkNotNull(find())
    assertEquals("approvals", asking.channelId)
    assertEquals(listOf("Nothing new for 20 minutes", "desk waits for your answer: Bash"), asking.texts)
    assertEquals("a bubble has no end of its own", 0L, asking.timeoutAfter)
    val tapped = shadowOf(asking.contentIntent).savedIntent
    assertEquals(REQUEST, tapped.getStringExtra("approvalId"))
    push.onMessageReceived(withdrawal("approval:$REQUEST"))
    assertEquals(listOf("Nothing new for 20 minutes"), find()?.texts)
    push.onMessageReceived(withdrawal("session:$SESSION"))
    val read = checkNotNull(find())
    assertTrue(checkNotNull(read.bubbleMetadata).isNotificationSuppressed)
    assertEquals(false, BubblyNotifications.rings.last())
  }

  @Test
  fun `a request leaves the bubble when its time is over`() {
    open()
    push.onMessageReceived(request(endsIn = 300))
    assertEquals(1, services.active("bubbles").size)
    waitUntil("the time is over") {
      bubbles.settle()
      find()?.bubbleMetadata?.isNotificationSuppressed == true
    }
  }

  @Test
  fun `with single conversations allowed a request also comes as an ordinary message`() {
    open()
    val channel = notifications.getNotificationChannel("agents")
    val chosen = android.app.NotificationChannel("agents-chosen", "Chosen", NotificationManager.IMPORTANCE_DEFAULT)
    chosen.setConversationId(channel.id, "session:$SESSION")
    chosen.setAllowBubbles(true)
    notifications.createNotificationChannel(chosen)
    BubblyNotifications.preference = NotificationManager.BUBBLE_PREFERENCE_SELECTED
    push.onMessageReceived(request())
    val ordinary = notifications.activeNotifications.single { it.tag == "approval:$REQUEST" }.notification
    assertEquals("approvals", ordinary.channelId)
    assertNull(ordinary.bubbleMetadata)
    if (notifications.getNotificationChannel("agents", "session:$SESSION")?.conversationId != null) {
      assertEquals("agents", find()?.channelId)
    }
  }

  @Test
  fun `without the permission messages are ordinary again`() {
    open()
    BubblyNotifications.preference = NotificationManager.BUBBLE_PREFERENCE_NONE
    push.onMessageReceived(outcome("Finished on desk"))
    val ordinary = notifications.activeNotifications.single { it.id == 0 }
    assertEquals("session:$SESSION", ordinary.tag)
    assertNull(ordinary.notification.bubbleMetadata)
  }

  @Test
  fun `a closed bubble keeps what is not read as an ordinary message`() {
    open()
    BubbleClosed().onReceive(context, shadowOf(checkNotNull(find()?.bubbleMetadata?.deleteIntent)).savedIntent)
    waitUntil("everything is gone") { find() == null && shortcuts.isEmpty() }
    open()
    push.onMessageReceived(request())
    bubbles.closed(SESSION)
    assertNotNull("the request still waits", find())
    assertEquals(emptySet<String>(), shortcuts)
    push.onMessageReceived(outcome("Finished on desk"))
    assertEquals(setOf(0, 2), notifications.activeNotifications.map { it.id }.toSet())
    push.onMessageReceived(withdrawal("approval:$REQUEST"))
    assertNull(find())
  }

  @Test
  fun `only a few stay, and the one that was not used for the longest time goes`() {
    val ids = List(MOST_BUBBLES + 1) { "0197a000-0000-7000-8000-00000000020$it" }
    ids.take(MOST_BUBBLES).forEach {
      open(it, "Session $it")
      Thread.sleep(2)
    }
    bubbles.opened(ids[0]) {}
    bubbles.left(ids[0])
    val store = BubbleStore(services.current.settings)
    waitUntil("it counts as used") { store.sessions.maxByOrNull { it.usedAt }?.id == ids[0] }
    open(ids.last())
    assertEquals((ids - ids[1]).map { "session:$it" }.toSet(), shortcuts)
    assertNull(find(ids[1]))
  }

  @Test
  fun `a session that was deleted or archived elsewhere takes its bubble with it`() {
    open()
    open(OTHER_SESSION)
    services.current.answers.write(AnswerPlace(SESSION), "half a sentence")
    push.onMessageReceived(withdrawal("session:$SESSION"))
    waitUntil("the hub was asked") { sessions.asked("GET", SESSION).isNotEmpty() }
    Thread.sleep(100)
    assertNotNull("it was only read", find())
    sessions.gone += SESSION
    push.onMessageReceived(withdrawal("session:$SESSION"))
    waitUntil("it is gone") { find() == null }
    assertEquals("", services.current.answers.draft(AnswerPlace(SESSION)))
    sessions.isArchived = true
    bubbles.appCameToFront()
    waitUntil("the archived one is gone") { shortcuts.isEmpty() }
    assertTrue(notifications.activeNotifications.isEmpty())
  }

  @Test
  fun `what the open bubble shows makes no message and counts as read everywhere`() {
    open()
    push.onMessageReceived(outcome("Finished on desk", id = "7"))
    var news = 0
    bubbles.opened(SESSION) { news += 1 }
    waitUntil("the dot is gone") { find()?.bubbleMetadata?.isNotificationSuppressed == true }
    push.onMessageReceived(outcome("Failed on desk", id = "8"))
    assertEquals(1, news)
    assertTrue(checkNotNull(find()?.bubbleMetadata).isNotificationSuppressed)
    bubbles.left(SESSION)
    push.onMessageReceived(outcome("Stopped on desk", id = "9"))
    assertEquals(listOf("Stopped on desk"), find()?.texts)
  }

  @Test
  fun `a message that was read in the app takes the dot away`() {
    open()
    push.onMessageReceived(outcome("Finished on desk", id = "7"))
    services.current.readMessages.wasRead(ReadMessage("session:$SESSION", "7"))
    assertTrue(checkNotNull(find()?.bubbleMetadata).isNotificationSuppressed)
  }

  private fun restart() {
    notifications.cancelAll()
    RecentWithdrawals.forgetAll()
    services.startProcess()
    runBlocking { services.current.messagesBack.bringBack() }
  }

  @Test
  fun `after a restart its messages are back in it at once and without a sound`() {
    open()
    push.onMessageReceived(outcome("Finished on desk", id = "7"))
    push.onMessageReceived(request())
    val texts = checkNotNull(find()).texts
    assertEquals(2, texts.size)
    BubblyNotifications.rings.clear()
    restart()
    val back = checkNotNull(find())
    assertEquals(texts, back.texts)
    assertEquals(Notification.GROUP_ALERT_SUMMARY, back.groupAlertBehavior)
    assertEquals("Android drops changes that come many in a second", listOf(false), BubblyNotifications.rings)
    assertEquals(1, notifications.activeNotifications.size)
  }

  @Test
  fun `what was read or swiped away in a bubble stays away after a restart`() {
    open()
    push.onMessageReceived(outcome("Finished on desk", id = "7"))
    push.onMessageReceived(request())
    SwipedAway().onReceive(context, shadowOf(find()?.deleteIntent).savedIntent)
    waitUntil("all of it is forgotten") { services.current.kept.all().isEmpty() }

    push.onMessageReceived(outcome("Failed on desk", id = "8"))
    bubbles.opened(SESSION) {}
    waitUntil("it is read") {
      services.current.kept.all().isEmpty() && find()?.bubbleMetadata?.isNotificationSuppressed == true
    }
    restart()
    assertNull(find())
  }

  @Test
  fun `a new name of the session reaches the bubble and its shortcut`() {
    open(title = "  ")
    assertEquals("Agent session", find()?.extras?.getString(Notification.EXTRA_TITLE))
    push.onMessageReceived(outcome("Finished on desk"))
    assertEquals("Fix the tests", find()?.extras?.getString(Notification.EXTRA_TITLE))
    val label = context.getSystemService(ShortcutManager::class.java).dynamicShortcuts.single().shortLabel
    assertEquals("Fix the tests", label.toString())
  }

  @Test
  fun `another hub has none of them`() {
    open()
    services.current.useHub("http://other.test")
    assertTrue(notifications.activeNotifications.none { it.id == 2 })
    assertEquals(emptySet<String>(), shortcuts)
    assertNull(bubbles.titleOf(SESSION))
  }
}
