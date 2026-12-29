package expo.modules.tsynapsenative.push

import android.Manifest
import android.app.Application
import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.content.ComponentName
import android.content.Intent
import android.content.IntentFilter
import android.content.pm.PackageManager
import android.os.Bundle
import com.google.firebase.messaging.RemoteMessage
import expo.modules.tsynapsenative.storage.Removals
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.installAnimals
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
import kotlin.system.measureTimeMillis

@RunWith(RobolectricTestRunner::class)
class PushServiceTest {
  private val services = TestServices()
  private val service = Robolectric.buildService(PushService::class.java).get()
  private val notifications = context.getSystemService(NotificationManager::class.java)

  @Before
  fun allow() {
    RecentWithdrawals.forgetAll()
    shadowOf(context as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)
  }

  @After
  fun close() {
    OnScreen.path = null
    services.close()
  }

  private fun message(vararg values: Pair<String, String>) = RemoteMessage(
    Bundle().apply { values.forEach { (name, value) -> putString(name, value) } },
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
    assertEquals("files", posted.notification.channelId)
    assertEquals("desk", posted.notification.extras.getString(Notification.EXTRA_TITLE))
    assertEquals("sent you a file", posted.notification.extras.getString(Notification.EXTRA_TEXT))
  }

  @Test
  fun `a message about a device has its animal as picture`() {
    installAnimals()
    val about = arrayOf("title" to "desk", "body" to "Now online", "category" to "devices", "online" to "true")
    service.onMessageReceived(message("key" to "device:1", "character" to "penguin", *about))
    service.onMessageReceived(message("key" to "device:2", *about))
    val pictures = notifications.activeNotifications.associate { it.tag to (it.notification.getLargeIcon() != null) }
    assertEquals(mapOf("device:1" to true, "device:2" to false), pictures)
  }

  @Test
  fun `the same message shows once and different messages do not replace each other`() {
    service.onMessageReceived(shown("message-1", "one"))
    service.onMessageReceived(shown("message-1", "one"))
    service.onMessageReceived(shown("message-2", "two", channel = "default"))
    assertEquals(setOf("message-1", "message-2"), notifications.activeNotifications.map { it.tag }.toSet())
  }

  @Test
  fun `a quiet message makes no sound`() {
    service.onMessageReceived(shown("catch-up:1", "Chat 80", channel = "quiet"))
    val posted = notifications.activeNotifications.single().notification
    assertEquals("quiet", posted.channelId)
    assertEquals(NotificationManager.IMPORTANCE_LOW, notifications.getNotificationChannel("quiet").importance)
    assertEquals(0, posted.defaults)
  }

  @Test
  fun `a message with the same key replaces the one on the screen`() {
    service.onMessageReceived(shown("catch-up:1", "Chat 80", channel = "quiet"))
    service.onMessageReceived(shown("catch-up:1", "Chat 82", channel = "quiet"))
    val posted = notifications.activeNotifications.single()
    assertEquals("catch-up:1" to 0, posted.tag to posted.id)
    assertEquals("Chat 82", posted.notification.extras.getString(Notification.EXTRA_TEXT))
  }

  @Test
  fun `a message for a channel that this app does not have is still shown`() {
    service.onMessageReceived(shown("message-1", "one", channel = "from a newer hub"))
    assertEquals("files", notifications.activeNotifications.single().notification.channelId)
    val declared = context.packageManager.getApplicationInfo(context.packageName, PackageManager.GET_META_DATA).metaData
    assertEquals("default", declared.getString("com.google.firebase.messaging.default_notification_channel_id"))
  }

  private fun giveTheAppAScreen() {
    val packages = shadowOf(context.packageManager)
    val screen = ComponentName(context, "Screen")
    packages.addActivityIfNotPresent(screen)
    packages.addIntentFilterForActivity(
      screen,
      IntentFilter(Intent.ACTION_MAIN).apply { addCategory(Intent.CATEGORY_LAUNCHER) },
    )
  }

  @Test
  fun `a shown message opens the app once with what it is about`() {
    giveTheAppAScreen()
    service.onMessageReceived(shown("message-1", "sent you a file"))
    val intent = shadowOf(notifications.activeNotifications.single().notification.contentIntent).savedIntent
    assertEquals(ReadMessage("message-1", "id-of-message-1"), takeReadMessage(intent))
    assertNull(takeReadMessage(intent))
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

  @Test
  fun `a nudge shows nothing and looks for files`() {
    service.onMessageReceived(message("nudge" to "files"))
    assertTrue(notifications.activeNotifications.isEmpty())
    assertEquals(1, services.work("inbox").size)
  }

  @Test
  fun `a hub that does not answer about a copied text holds up no other message`() {
    services.current.settings.useHub(services.hub.url)
    services.hub.respond = { TestHub.silence() }
    val waited = measureTimeMillis { repeat(10) { service.onMessageReceived(message("nudge" to "clipboard")) } }
    assertTrue("ten of them took $waited ms", waited < 5_000)
    assertEquals(1, services.work("copy").size)
  }

  private fun data(key: String, vararg values: Pair<String, String>, sentAt: Long = System.currentTimeMillis()): RemoteMessage {
    val fields = mapOf("category" to "notification", "key" to key, "id" to "id-of-$key", "title" to "desk", "body" to "hello") + values
    return RemoteMessage(
      Bundle().apply {
        putString("google.message_id", "google-$key")
        putLong("google.sent_time", sentAt)
        fields.forEach { (name, value) -> putString(name, value) }
      },
    )
  }

  private fun withdrawal(vararg keys: String, sentAt: Long) = RemoteMessage(
    Bundle().apply {
      putLong("google.sent_time", sentAt)
      putString("withdrawn", keys.joinToString(" "))
    },
  )

  private fun posted(key: String) = notifications.activeNotifications.single { it.tag == key }.notification

  @Test
  fun `draws a data message with its time`() {
    service.onMessageReceived(data("note:1", "channel" to "urgent", "happenedAt" to "1767323045678"))
    val drawn = posted("note:1")
    assertEquals("mirrored", drawn.channelId)
    assertEquals("desk", drawn.extras.getString(Notification.EXTRA_TITLE))
    assertEquals("hello", drawn.extras.getString(Notification.EXTRA_TEXT))
    assertEquals(1_767_323_045_678, drawn.`when`)
    assertTrue(drawn.extras.getBoolean(Notification.EXTRA_SHOW_WHEN))
    assertEquals(0L, drawn.timeoutAfter)
  }

  @Test
  fun `a newer state replaces the older one and rings, the same message again does not`() {
    service.onMessageReceived(data("device:1", "id" to "1", "body" to "offline"))
    service.onMessageReceived(data("device:1", "id" to "1", "body" to "offline"))
    assertTrue(posted("device:1").ringsOnce)
    service.onMessageReceived(data("device:1", "id" to "2", "body" to "online"))
    assertFalse(posted("device:1").ringsOnce)
    assertEquals("online", posted("device:1").extras.getString(Notification.EXTRA_TEXT))
  }

  private val Notification.ringsOnce: Boolean
    get() = flags and Notification.FLAG_ONLY_ALERT_ONCE != 0

  @Test
  fun `a request goes away when its time is over`() {
    val minute = 60_000L
    val now = System.currentTimeMillis()
    val life = "endsIn" to (10 * minute).toString()
    service.onMessageReceived(data("approval:1", life, sentAt = now - 4 * minute))
    assertTrue(posted("approval:1").timeoutAfter in 5 * minute..6 * minute)
    listOf("the clock of the phone is late" to now + 60 * minute, "the clock is early" to now - 60 * minute).forEach { (case, sentAt) ->
      service.onMessageReceived(data(case, life, sentAt = sentAt))
      assertEquals(case, 10 * minute, posted(case).timeoutAfter)
    }
  }

  @Test
  fun `a mirrored notification that waited for the phone does not ring`() {
    val hourAgo = System.currentTimeMillis() - 3_600_000
    val urgent = "channel" to "urgent"
    service.onMessageReceived(data("fresh", urgent, "givesWay" to "true"))
    service.onMessageReceived(data("late", urgent, "givesWay" to "true", sentAt = hourAgo))
    service.onMessageReceived(data("late note", urgent, sentAt = hourAgo))
    assertEquals(listOf("mirrored", "quiet", "mirrored"), listOf("fresh", "late", "late note").map { posted(it).channelId })
  }

  @Test
  fun `a summary says from when to when`() {
    val day = 24 * 60 * 60 * 1000L
    val now = System.currentTimeMillis()
    service.onMessageReceived(
      data("catch-up:1", "channel" to "quiet", "since" to (now - 2 * day).toString(), "until" to now.toString()),
    )
    val period = posted("catch-up:1").extras.getCharSequence(Notification.EXTRA_SUB_TEXT).toString()
    assertTrue(period, period.any { it.isDigit() } && period.contains('–'))
  }

  @Test
  fun `what was answered elsewhere goes away and stays away`() {
    val now = System.currentTimeMillis()
    listOf("approval:1", "note:1", "note:2").forEach { service.onMessageReceived(data(it, sentAt = now)) }
    service.onMessageReceived(withdrawal("approval:1", "note:1", "note:3", sentAt = now + 5))
    assertEquals(listOf("note:2"), notifications.activeNotifications.map { it.tag })

    service.onMessageReceived(data("note:3", sentAt = now + 1))
    assertEquals("a message that Google delivers after its withdrawal", 1, notifications.activeNotifications.size)
  }

  private fun swipe(notification: Notification) =
    SwipedAway().onReceive(context, shadowOf(notification.deleteIntent).savedIntent)

  private fun toldAsRead(): List<String> = Removals(ServiceDatabase(context)).next()?.items.orEmpty().map { "${it.key} ${it.messageId}" }

  @Test
  fun `what is swiped away here is told to the hub, a request is not`() {
    services.current.settings.useHub(services.hub.url)
    service.onMessageReceived(data("note:1"))
    service.onMessageReceived(data("approval:1", "approvalId" to "1"))
    MessageShade(context).tellAboutLostMessages()
    listOf("approval:1", "lost-messages", "note:1").forEach { swipe(posted(it)) }
    waitUntil("it is noted") { toldAsRead() == listOf("note:1 id-of-note:1") }
  }

  @Test
  fun `what is on the screen makes no message and counts as read`() {
    services.current.settings.useHub(services.hub.url)
    OnScreen.path = "/message"
    service.onMessageReceived(data("note:1", "category" to "note"))
    service.onMessageReceived(data("files:1", "category" to "files"))
    assertEquals(listOf("files:1"), notifications.activeNotifications.map { it.tag })
    assertEquals(listOf("note:1 id-of-note:1"), toldAsRead())
    OnScreen.path = null
    service.onMessageReceived(data("note:2", "category" to "note"))
    assertEquals("notes", posted("note:2").channelId)
  }

  @Test
  fun `a request is left out only where it can be answered`() {
    fun request(id: String) = data("approval:$id", "category" to "agents", "approvalId" to id)
    OnScreen.path = "/agents/approvals/1"
    service.onMessageReceived(request("1"))
    service.onMessageReceived(request("2"))
    OnScreen.path = "/agents/some-session"
    service.onMessageReceived(request("3"))
    OnScreen.path = "/agents"
    service.onMessageReceived(request("4"))
    assertEquals(setOf("approval:2", "approval:3"), notifications.activeNotifications.map { it.tag }.toSet())
    assertTrue(toldAsRead().isEmpty())
  }

  @Test
  fun `a newer message with the same key stays`() {
    val now = System.currentTimeMillis()
    service.onMessageReceived(data("device:1", sentAt = now + 10))
    service.onMessageReceived(withdrawal("device:1", sentAt = now))
    service.onMessageReceived(data("device:1", "body" to "newest", sentAt = now + 20))
    assertEquals("newest", posted("device:1").extras.getString(Notification.EXTRA_TEXT))
  }

  @Test
  fun `a notice of the app itself is not a message`() {
    service.onMessageReceived(data("transfers"))
    notifications.notify("transfers", 7, posted("transfers"))
    service.onMessageReceived(withdrawal("transfers", sentAt = System.currentTimeMillis() + 1_000))
    assertEquals(7, notifications.activeNotifications.single().id)
  }

  @Test
  fun `there is always room for a request`() {
    repeat(20) { service.onMessageReceived(data("note:$it")) }
    repeat(60) { service.onMessageReceived(data("notification:$it", "givesWay" to "true")) }
    service.onMessageReceived(data("approval:1", "channel" to "urgent"))
    val shown = notifications.activeNotifications.map { it.tag }
    assertEquals(40, shown.size)
    assertTrue("approval:1" in shown && (0 until 20).all { "note:$it" in shown })
    assertTrue("notification:59" in shown && "notification:0" !in shown)
  }

  private fun copy(key: String, bundle: String, vararg values: Pair<String, String>) =
    service.onMessageReceived(data(key, "givesWay" to "true", "bundle" to bundle, *values))

  private fun tags() = notifications.activeNotifications.map { it.tag }.toSet()

  @Test
  fun `copies of one app are a bundle from the second one on, and everything else stays outside`() {
    copy("notification:1", "pixel/chat")
    copy("notification:2", "pixel/mail")
    service.onMessageReceived(data("approval:1"))
    assertEquals(setOf("notification:1", "notification:2", "approval:1"), tags())

    copy("notification:3", "pixel/chat", "title" to "pixel: Chat")
    val cover = posted("pixel/chat")
    assertEquals("pixel: Chat", cover.extras.getString(Notification.EXTRA_TITLE))
    assertTrue(cover.flags and Notification.FLAG_GROUP_SUMMARY != 0)
    assertEquals(Notification.GROUP_ALERT_CHILDREN, cover.groupAlertBehavior)
    assertEquals(
      listOf("pixel/chat", "pixel/chat", null),
      listOf("notification:1", "notification:3", "approval:1").map { posted(it).group },
    )
    assertFalse("pixel/mail" in tags())
  }

  @Test
  fun `a press on a bundle opens the list, takes its messages away and tells the hub about each`() {
    services.current.settings.useHub(services.hub.url)
    giveTheAppAScreen()
    listOf("1", "2").forEach { copy("notification:$it", "pixel/chat", "category" to "notification", "deviceId" to "phone-2") }
    copy("notification:3", "pixel/mail")
    val cover = posted("pixel/chat")
    assertEquals("Android would take the messages away without a word", 0, cover.flags and Notification.FLAG_AUTO_CANCEL)
    val intent = shadowOf(cover.contentIntent).savedIntent
    assertEquals("pixel/chat", takeReadBundle(intent))
    assertNull(takeReadBundle(intent))
    val opened = mutableListOf<String>()
    assertEquals(mapOf("category" to "notification", "deviceId" to "phone-2"), takeOpenedMessage(intent, opened::add))
    assertEquals(listOf("bundle google-notification:2"), opened)
    services.current.readMessages.bundleWasRead("pixel/chat")
    waitUntil("both are noted") {
      toldAsRead().toSet() == setOf("notification:1 id-of-notification:1", "notification:2 id-of-notification:2")
    }
    assertEquals(setOf("notification:3"), tags())
  }

  @Test
  fun `a bundle leaves with its last message, because Android takes the messages away with the bundle`() {
    listOf("1", "2").forEach { copy("notification:$it", "pixel/chat") }
    listOf("3", "4").forEach { copy("notification:$it", "pixel/mail") }
    notifications.notify("another notice of the app", 1, posted("notification:1"))
    service.onMessageReceived(withdrawal("notification:1", "notification:3", "notification:4", sentAt = System.currentTimeMillis() + 1_000))
    assertEquals(setOf("notification:2", "pixel/chat", "another notice of the app"), tags())
    val last = posted("notification:2")
    notifications.cancel("notification:2", 0)
    swipe(last)
    waitUntil("the bundle is gone") { tags() == setOf("another notice of the app") }
  }

  @Test
  fun `a bundle is silent when all of it is`() {
    copy("notification:1", "pixel/chat", "channel" to "quiet")
    copy("notification:2", "pixel/chat", "channel" to "quiet")
    assertEquals("quiet", posted("pixel/chat").channelId)
    copy("notification:3", "pixel/chat")
    copy("notification:4", "pixel/chat", "channel" to "quiet")
    assertEquals("mirrored", posted("pixel/chat").channelId)
  }

  @Test
  fun `bundles take part in the room that Android gives`() {
    repeat(120) { copy("notification:$it", "pixel/${it % 30}") }
    service.onMessageReceived(data("approval:1"))
    assertTrue(tags().size <= 41)
    assertTrue("approval:1" in tags() && "notification:119" in tags())
  }

  @Test
  fun `a request has a channel of its own that can pass Do Not Disturb`() {
    service.onMessageReceived(data("approval:1", "category" to "agents", "approvalId" to "1", "channel" to "urgent"))
    assertEquals("approvals", posted("approval:1").channelId)
    assertEquals(NotificationManager.IMPORTANCE_HIGH, notifications.getNotificationChannel("approvals").importance)
    assertEquals(false, Channels.passesDoNotDisturb(context, Channels.APPROVALS))
    notifications.getNotificationChannel("approvals").setBypassDnd(true)
    assertEquals(true, Channels.passesDoNotDisturb(context, Channels.APPROVALS))
  }

  @Test
  fun `a code has a channel of its own, Copy as its first button, and an end`() {
    val code = data("notification:1", "category" to "notification", "code" to "482913", "channel" to "urgent", "endsIn" to "600000")
    service.onMessageReceived(code)
    val shown = posted("notification:1")
    assertEquals("codes", shown.channelId)
    assertEquals("Copy 482913", shown.actions.first().title.toString())
    assertTrue(shown.timeoutAfter in 590_000..600_000)
    assertEquals(NotificationManager.IMPORTANCE_HIGH, notifications.getNotificationChannel("codes").importance)
  }

  @Test
  fun `the channel from before there were kinds goes away`() {
    notifications.createNotificationChannel(
      NotificationChannel("urgent", "Urgent", NotificationManager.IMPORTANCE_HIGH),
    )
    Channels.create(context)
    assertNull(notifications.getNotificationChannel("urgent"))
  }

  @Test
  fun `works before the app was opened once after an update`() {
    notifications.deleteNotificationChannel("quiet")
    service.onMessageReceived(data("catch-up:1", "channel" to "quiet"))
    assertEquals(NotificationManager.IMPORTANCE_LOW, notifications.getNotificationChannel("quiet").importance)
  }

  @Test
  fun `asks the hub when messages were lost on the way`() {
    services.current.settings.useHub(services.hub.url)
    services.current.settings.lastMessageAt = 1_767_323_045_678
    services.hub.respond = { request ->
      if (request.path.endsWith("/unread-messages")) {
        TestHub.json(
          "{\"knownSince\":\"2026-01-01T00:00:00Z\",\"items\":[" +
            "{\"sentAt\":\"2026-01-02T04:00:00.123456789Z\",\"data\":{\"key\":\"note:1\",\"id\":\"1\",\"category\":\"note\"}}]}",
        )
      } else {
        null
      }
    }
    service.onDeletedMessages()
    service.onDeletedMessages()
    services.allowToRun(services.active("lost-messages").single())
    waitUntil("it asked") { services.active("lost-messages").isEmpty() }
    assertEquals("notes", posted("note:1").channelId)
    assertEquals(1, notifications.activeNotifications.size)
  }
}
