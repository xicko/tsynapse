package expo.modules.tsynapsenative.push

import android.Manifest
import android.app.Application
import android.app.NotificationManager
import androidx.work.ListenableWorker.Result
import androidx.work.testing.TestListenableWorkerBuilder
import expo.modules.tsynapsenative.hub.timestamp
import expo.modules.tsynapsenative.schedule.LostMessagesWorker
import expo.modules.tsynapsenative.storage.RemovalKind
import expo.modules.tsynapsenative.storage.Removals
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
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
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf

private const val HOUR = 3_600_000L

@RunWith(RobolectricTestRunner::class)
class LostMessagesTest {
  private val services = TestServices()
  private val notifications = context.getSystemService(NotificationManager::class.java)
  private val now = System.currentTimeMillis() / 1_000 * 1_000

  @Before
  fun prepare() {
    RecentWithdrawals.forgetAll()
    shadowOf(context as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)
    services.current.settings.useHub(services.hub.url)
  }

  @After
  fun close() = services.close()

  private fun sent(key: String, vararg values: Pair<String, String>, at: Long = now - HOUR) = JSONObject()
    .put("sentAt", timestamp(at))
    .put("data", JSONObject(mapOf("key" to key, "id" to "id-of-$key", "title" to "desk", "channel" to "urgent") + values))

  private fun hubKnows(vararg messages: JSONObject, since: Long = now - 48 * HOUR) =
    hubAnswers(answerOf(*messages, since = since))

  private fun answerOf(vararg messages: JSONObject, since: Long = now - 48 * HOUR) =
    TestHub.json(JSONObject().put("knownSince", timestamp(since)).put("items", JSONArray(messages.toList())).toString())

  private fun hubAnswers(answer: MockResponse) {
    services.hub.respond = { if (it.path.endsWith("/devices/phone-1/unread-messages")) answer else null }
  }

  private fun bringBack(): Boolean {
    services.current.settings.messagesLostSince = now - 24 * HOUR
    return runBlocking { services.current.lostMessages.bringBack() }
  }

  private fun resultAfter(failedAttempts: Int) = runBlocking {
    TestListenableWorkerBuilder<LostMessagesWorker>(context).setRunAttemptCount(failedAttempts).build().doWork()
  }

  private fun shown() = notifications.activeNotifications.associate { it.tag to it.notification.channelId }

  @Test
  fun `requests ring, one of the others too, and the rest is silent`() {
    hubKnows(
      sent("approval:1", "category" to "agents", "approvalId" to "1", "endsIn" to "60000"),
      sent("note:1", "category" to "note"),
      sent("job:1", "category" to "jobs"),
      sent("notification:1", "category" to "notification", "givesWay" to "true", at = now),
    )
    assertTrue(bringBack())
    assertEquals(
      mapOf("approval:1" to "approvals", "note:1" to "notes", "job:1" to "quiet", "notification:1" to "quiet"),
      shown(),
    )
    val drawn = notifications.activeNotifications.associate { it.tag to it.notification }
    assertEquals(now - HOUR, drawn.getValue("note:1").`when`)
    assertEquals(60_000L, drawn.getValue("approval:1").timeoutAfter)
  }

  @Test
  fun `what is on the screen or was taken back stays as it is`() {
    hubKnows(sent("job:1", "category" to "jobs"), sent("note:1", "category" to "note"), sent("note:2", "category" to "note"))
    services.current.arriving.show(checkNotNull(readDrawn(mapOf("key" to "job:1", "id" to "id-of-job:1", "category" to "jobs"), now, 0)))
    MessageShade(context).takeBack(Withdrawal(listOf("note:1"), sentAt = now))
    assertTrue(bringBack())
    assertEquals(mapOf("job:1" to "jobs", "note:2" to "notes"), shown())
  }

  @Test
  fun `what was swiped away without the hub stays away, and what is newer comes`() {
    val removals = Removals(ServiceDatabase(context))
    removals.addAll(RemovalKind.PUSHED, mapOf("note:1" to "id-of-note:1", "note:2" to "older"))
    val answer = answerOf(sent("note:1", "category" to "note"), sent("note:2", "category" to "note"))
    services.hub.respond = {
      removals.next()?.let(removals::settle)
      if (it.path.endsWith("/unread-messages")) answer else null
    }
    assertTrue(bringBack())
    assertEquals(setOf("note:2"), shown().keys)
  }

  @Test
  fun `another hub does not show the messages of the one before`() {
    val answer = answerOf(sent("note:1", "category" to "note"))
    services.hub.respond = {
      if (it.path.endsWith("/unread-messages")) {
        services.current.settings.useHub("http://127.0.0.1:1")
        answer
      } else {
        null
      }
    }
    assertTrue(bringBack())
    assertTrue(shown().isEmpty())
  }

  @Test
  fun `a loss during the answer is asked for again`() {
    val answer = answerOf(sent("note:1", "category" to "note"))
    services.hub.respond = {
      if (it.path.endsWith("/unread-messages")) {
        services.current.lostMessages.wereLost()
        answer
      } else {
        null
      }
    }
    assertFalse(bringBack())
    assertTrue(services.current.lostMessages.areDue)
  }

  @Test
  fun `a phone that was sent away stops asking`() {
    services.current.settings.messagesLostSince = now
    services.hub.respond = { TestHub.problem(403) }
    runBlocking { services.current.connection.watch.check() }
    assertFalse(services.current.lostMessages.areDue)
  }

  @Test
  fun `says that messages are missing when the hub cannot know them`() {
    hubKnows(sent("note:1", "category" to "note"), since = now - HOUR)
    assertTrue(bringBack())
    assertEquals(setOf("note:1", "lost-messages"), shown().keys)
  }

  @Test
  fun `an older hub is asked once`() {
    hubAnswers(TestHub.problem(404))
    assertTrue(bringBack())
    assertEquals(setOf("lost-messages"), shown().keys)
  }

  @Test
  fun `only the last attempt without an answer says so, and that leaves when everything is there`() {
    services.current.settings.messagesLostSince = now - 24 * HOUR
    hubAnswers(TestHub.problem(503))
    for (failedAttempts in 0..4) {
      assertEquals(Result.retry(), resultAfter(failedAttempts))
      assertEquals(emptySet<String>(), shown().keys)
    }
    assertEquals(Result.success(), resultAfter(failedAttempts = 5))
    assertEquals(setOf("lost-messages"), shown().keys)
    hubKnows(sent("note:1", "category" to "note"))
    runBlocking { services.current.deliver() }
    assertEquals(setOf("note:1"), shown().keys)
    assertFalse(services.current.lostMessages.areDue)
  }
}
