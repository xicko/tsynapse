package expo.modules.tsynapsenative.push

import android.Manifest
import android.app.Application
import android.app.Notification
import android.app.NotificationManager
import android.content.Intent
import android.os.Bundle
import com.google.firebase.messaging.RemoteMessage
import expo.modules.tsynapsenative.hub.timestamp
import expo.modules.tsynapsenative.schedule.RestartReceiver
import expo.modules.tsynapsenative.storage.Removals
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.installAppScreen
import expo.modules.tsynapsenative.testing.waitUntil
import kotlinx.coroutines.runBlocking
import okhttp3.mockwebserver.MockResponse
import org.json.JSONArray
import org.json.JSONObject
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf

private const val MINUTE = 60_000L

@RunWith(RobolectricTestRunner::class)
class MessagesBackTest {
  private val services = TestServices()
  private val service = Robolectric.buildService(PushService::class.java).get()
  private val notifications = context.getSystemService(NotificationManager::class.java)
  private val now = System.currentTimeMillis() / 1_000 * 1_000

  @Before
  fun prepare() {
    RecentWithdrawals.forgetAll()
    installAppScreen()
    shadowOf(context as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)
    services.current.settings.useHub(services.hub.url)
  }

  @After
  fun close() = services.close()

  private fun receive(key: String, vararg values: Pair<String, String>, sentAt: Long = now - MINUTE) =
    service.onMessageReceived(
      RemoteMessage(
        Bundle().apply {
          putLong("google.sent_time", sentAt)
          putString("google.message_id", "google-$key")
          val usual = mapOf("key" to key, "id" to "id-of-$key", "title" to "desk", "category" to "note", "channel" to "urgent")
          (usual + values).forEach { (name, value) -> putString(name, value) }
        },
      ),
    )

  private fun receiveCopy(number: Int) = receive(
    "notification:$number",
    "category" to "notification",
    "givesWay" to "true",
    "bundle" to "pixel/chat",
    "body" to "Lunch? $number",
  )

  private fun hubTookBack(vararg pages: Map<String, Long>) {
    services.hub.respond = { request ->
      if ("/withdrawn-messages" in request.path) page(pages.toList(), request.path.substringAfter("cursor=", "0").toInt()) else null
    }
  }

  private fun page(pages: List<Map<String, Long>>, number: Int): MockResponse {
    val items = pages[number].map { (key, at) -> JSONObject().put("key", key).put("withdrawnAt", timestamp(at)) }
    val next = (number + 1).takeIf { it in pages.indices }?.toString()
    return TestHub.json(JSONObject().put("items", JSONArray(items)).putOpt("nextCursor", next).toString())
  }

  private fun restart() {
    notifications.cancelAll()
    RecentWithdrawals.forgetAll()
    services.startProcess()
  }

  private fun bringBack() = runBlocking { services.current.messagesBack.bringBack() }

  private fun shown() = notifications.activeNotifications.associate { it.tag to it.notification }

  private fun kept() = services.current.kept.all().map { it.key }.toSet()

  private fun swipe(notification: Notification) =
    SwipedAway().onReceive(context, shadowOf(notification.deleteIntent).savedIntent)

  private val Notification.isSilent: Boolean
    get() = groupAlertBehavior == Notification.GROUP_ALERT_SUMMARY || flags and Notification.FLAG_GROUP_SUMMARY != 0

  private val Notification.look: List<Any?>
    get() = listOf(
      extras.getString(Notification.EXTRA_TITLE),
      extras.getString(Notification.EXTRA_TEXT),
      channelId,
      actions.orEmpty().map { it.title.toString() },
      actions.orEmpty().map { shadowOf(it.actionIntent).savedIntent.extras?.keySet() },
      contentIntent?.let { shadowOf(it).savedIntent.extras?.keySet() },
    )

  @Test
  fun `what was shown comes back silently, with its old time, in its bundle and with its buttons`() {
    receive("approval:1", "category" to "agents", "approvalId" to "1", "endsIn" to "${30 * MINUTE}")
    receive("note:1", "body" to "Buy milk", "happenedAt" to "${now - 5 * MINUTE}")
    listOf(1, 2).forEach(::receiveCopy)
    val before = shown()
    assertTrue(before.getValue("note:1").actions.isNotEmpty())
    restart()
    hubTookBack(emptyMap())
    bringBack()
    val after = shown()
    assertEquals(before.mapValues { it.value.look }, after.mapValues { it.value.look })
    assertTrue(after.values.all { it.isSilent })
    assertEquals(listOf(now - 5 * MINUTE, now - MINUTE), listOf("note:1", "notification:1").map { after.getValue(it).`when` })
    assertEquals(listOf("pixel/chat", "pixel/chat"), listOf("notification:1", "notification:2").map { after.getValue(it).group })
    assertTrue(after.getValue("approval:1").timeoutAfter in 28 * MINUTE..29 * MINUTE)
    bringBack()
    assertEquals(after.keys, shown().keys)
  }

  @Test
  fun `what was dealt with on this phone stays away, and only a request is not told to the hub`() {
    receive("approval:1", "category" to "agents", "approvalId" to "1")
    listOf("note:1", "note:2", "note:3").forEach { receive(it, "body" to "Buy milk") }
    listOf(1, 2).forEach(::receiveCopy)
    receive("ring:1", "ring" to "sound")
    swipe(shown().getValue("approval:1"))
    swipe(shown().getValue("note:1"))
    CopyText().onReceive(context, shadowOf(shown().getValue("note:2").actions.first().actionIntent).savedIntent)
    services.current.readMessages.wasOpened(checkNotNull(takeReadMessage(shadowOf(shown().getValue("note:3").contentIntent).savedIntent)))
    services.current.readMessages.bundleWasRead("pixel/chat")
    waitUntil("all are forgotten") { kept().isEmpty() }
    val told = { Removals(ServiceDatabase(context)).next()?.items.orEmpty().map { it.key }.toSet() }
    val read = setOf("note:1", "note:2", "note:3", "notification:1", "notification:2")
    waitUntil("the hub is told") { told() == read }
    restart()
    bringBack()
    assertTrue(shown().isEmpty())
  }

  @Test
  fun `what is over elsewhere does not come back`() {
    receive("note:1", sentAt = now - 9 * MINUTE)
    receive("note:2", sentAt = now - 8 * MINUTE)
    receive("device:1", sentAt = now - 2 * MINUTE)
    receive("approval:1", "approvalId" to "1", "endsIn" to "1")
    receive("note:3", sentAt = now - 7 * MINUTE)
    receive("note:4", sentAt = now)
    services.current.arriving.takeBack(Withdrawal(listOf("note:4"), sentAt = now))
    restart()
    hubTookBack(
      mapOf("note:2" to now - MINUTE, "device:1" to now - 3 * MINUTE),
      mapOf("note:1" to now - 4 * MINUTE),
      mapOf("note:0" to now - 10 * MINUTE),
      mapOf("note:3" to now),
    )
    bringBack()
    assertEquals("a newer message of the same subject stays", setOf("device:1", "note:3"), shown().keys)
    assertEquals(setOf("device:1", "note:3"), kept())
    assertEquals("the hub is not asked for what is older than all messages", 3, services.hub.requests.count { "/withdrawn" in it.path })
  }

  private fun takeAway(key: String, wholeSince: Long, sentAt: Long) = service.onMessageReceived(
    RemoteMessage(
      Bundle().apply {
        putLong("google.sent_time", sentAt)
        putString("withdrawn", key)
        putString("wholeSince", wholeSince.toString())
      },
    ),
  )

  private fun asksForMore() = services.active("what-is-over").isNotEmpty()

  @Test
  fun `a phone that heard nothing for days asks for what the message does not name any more`() {
    listOf("note:1", "note:2", "note:3", "note:4").forEach { receive(it, sentAt = now - 50 * MINUTE) }
    receive("note:4", "id" to "newer", sentAt = now)
    services.current.settings.tookBackAt = now - 60 * MINUTE
    hubTookBack(
      mapOf("note:2" to now - 10 * MINUTE, "note:9" to now - 20 * MINUTE),
      mapOf("note:1" to now - 40 * MINUTE, "note:4" to now - 45 * MINUTE),
    )
    takeAway("note:2", wholeSince = now - 30 * MINUTE, sentAt = now - 9 * MINUTE)
    assertEquals(setOf("note:1", "note:3", "note:4"), shown().keys)
    assertTrue(asksForMore())
    assertTrue(runBlocking { services.current.messagesBack.takeAwayWhatIsOver() })
    assertEquals("a newer message of the same subject stays", setOf("note:3", "note:4"), shown().keys)
    assertEquals(setOf("note:3", "note:4"), kept())
  }

  @Test
  fun `a phone that hears of everything asks for nothing`() {
    receive("note:1")
    services.current.settings.tookBackAt = now - 20 * MINUTE
    takeAway("note:1", wholeSince = now - 30 * MINUTE, sentAt = now)
    assertTrue(shown().isEmpty())
    assertFalse(asksForMore())
  }

  @Test
  fun `the question for what is over is asked again when the hub does not answer`() {
    receive("note:1")
    services.hub.respond = { if ("/withdrawn-messages" in it.path) TestHub.problem(503) else null }
    assertFalse(runBlocking { services.current.messagesBack.takeAwayWhatIsOver() })
    assertEquals(setOf("note:1"), shown().keys)
  }

  @Test
  fun `without the hub everything that is stored comes back soon`() {
    Fixture().use { fixture ->
      fixture.settings.useHub("http://127.0.0.1:1")
      listOf("note:1", "note:2").forEach { receive(it) }
      val back = mutableListOf<String>()
      val begun = System.currentTimeMillis()
      val messages = MessagesBack(
        fixture.settings,
        fixture.link,
        services.current.kept,
        isShown = { true },
        showAgain = { shown -> back += shown.map { it.key } },
        patience = 300,
      )
      runBlocking { messages.bringBack() }
      assertEquals(listOf("note:1", "note:2"), back)
      assertTrue(System.currentTimeMillis() - begun < 10_000)
    }
  }

  @Test
  fun `a phone that may not use the hub any more forgets everything`() {
    receive("note:1")
    restart()
    services.hub.respond = { if (it.path.endsWith("/me")) TestHub.problem(403) else null }
    bringBack()
    assertTrue(shown().isEmpty() && kept().isEmpty())
  }

  @Test
  fun `what arrived before the others are back is not touched`() {
    receive("note:1", "body" to "old")
    receive("note:2")
    restart()
    receive("note:1", "body" to "new", "id" to "newer")
    bringBack()
    val posted = shown()
    assertEquals(setOf("note:1", "note:2"), posted.keys)
    assertEquals("new", posted.getValue("note:1").extras.getString(Notification.EXTRA_TEXT))
    assertFalse(posted.getValue("note:1").isSilent)
  }

  @Test
  fun `of 200 stored ones the newest come back, and all of them can leave at once`() {
    val kept = services.current.kept
    repeat(200) { number ->
      val data = mapOf("key" to "notification:$number", "id" to "$number", "category" to "notification", "givesWay" to "true")
      kept.keep(checkNotNull(readDrawn(data, sentAt = now - MINUTE, onTheWay = 0)).toKeep(now))
    }
    receive("approval:1", "approvalId" to "1")
    restart()
    bringBack()
    val expected = (161..199).map { "notification:$it" }.toSet() + "approval:1"
    assertEquals(expected, shown().keys)
    assertEquals(expected, kept())

    shown().values.forEach(::swipe)
    waitUntil("all are forgotten") { kept().isEmpty() }
  }

  @Test
  fun `a kind that the owner switched off is neither kept nor shown again`() {
    receive("note:1")
    receive("device:1", "category" to "devices")
    notifications.getNotificationChannel("notes").importance = NotificationManager.IMPORTANCE_NONE
    receive("note:2")
    assertEquals(setOf("note:1", "device:1"), kept())
    restart()
    bringBack()
    assertEquals(setOf("device:1"), shown().keys)
    assertEquals(setOf("device:1"), kept())
  }

  @Test
  fun `what made room for others is not kept`() {
    repeat(60) { receive("notification:$it", "givesWay" to "true") }
    assertEquals(shown().keys, kept())
    assertEquals(40, kept().size)
  }

  @Test
  fun `a message with 200 names takes 200 stored ones back`() {
    val kept = services.current.kept
    repeat(200) { kept.keep(checkNotNull(readDrawn(mapOf("key" to "note:$it"), sentAt = now, onTheWay = 0)).toKeep(now)) }
    services.current.arriving.takeBack(Withdrawal(List(200) { "note:$it" }, sentAt = now))
    assertTrue(kept().isEmpty())
  }

  @Test
  fun `a restart of the phone brings them back by itself`() {
    receive("note:1")
    restart()
    RestartReceiver().onReceive(context, Intent(Intent.ACTION_BOOT_COMPLETED))
    waitUntil("it is back") { "note:1" in shown() }
  }
}
