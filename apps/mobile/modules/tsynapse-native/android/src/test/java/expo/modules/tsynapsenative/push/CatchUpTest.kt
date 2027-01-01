package expo.modules.tsynapsenative.push

import android.Manifest
import android.app.Application
import android.app.NotificationManager
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.waitUntil
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf

private const val LAST_ARRIVED = 1_767_323_045_678L
private const val UNREAD =
  "{\"knownSince\":\"2026-01-01T00:00:00Z\",\"items\":[" +
    "{\"sentAt\":\"2026-01-02T04:00:00Z\",\"data\":{\"key\":\"note:1\",\"id\":\"1\",\"category\":\"note\"}}]}"

@RunWith(RobolectricTestRunner::class)
class CatchUpTest {
  private val services = TestServices()
  private val hub = services.hub
  private val settings = services.current.settings
  private val push = services.current.push
  private val lostMessages = services.current.lostMessages
  private val service = Robolectric.buildService(PushService::class.java).get()
  private val notifications = context.getSystemService(NotificationManager::class.java)
  private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
  private val lock = services.current.lockFromElsewhere
  private val catchUp = CatchUp(push, lostMessages, lock, services.current.mockLocations, scope, pauses = listOf(50, 50, 50))

  @Volatile
  private var hubIsAway = true

  @Before
  fun prepare() {
    RecentWithdrawals.forgetAll()
    shadowOf(context as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)
    settings.useHub(hub.url)
    settings.lastMessageAt = LAST_ARRIVED
    hub.respond = {
      when {
        hubIsAway -> TestHub.problem(503)
        it.path.endsWith("/unread-messages") -> TestHub.json(UNREAD)
        else -> null
      }
    }
  }

  @After
  fun close() {
    scope.cancel()
    services.close()
  }

  private fun asked(end: String) = hub.requests.count { it.path.endsWith(end) }

  private fun shown() = notifications.activeNotifications.map { it.tag }.toSet()

  private fun settle() = Thread.sleep(500)

  @Test
  fun `lost messages and the push token do not wait once the hub is back, and nothing goes twice`() {
    service.onDeletedMessages()
    lostMessages.giveUp()
    assertEquals(setOf("lost-messages"), shown())
    hubIsAway = false
    repeat(5) { catchUp.networkArrived() }
    waitUntil("the lost one is there") { shown() == setOf("note:1") }
    waitUntil("the token is sent") { !push.isDue }
    repeat(2) {
      settle()
      catchUp.networkArrived()
    }
    settle()
    assertEquals(1, asked("/unread-messages"))
    assertEquals(1, asked("/push-tokens/fcm"))
  }

  @Test
  fun `a hub that does not answer is asked a few times and then left alone`() {
    service.onDeletedMessages()
    catchUp.networkArrived()
    waitUntil("both are asked for three times") { hub.requests.size == 6 }
    settle()
    assertEquals(6, hub.requests.size)
    assertTrue(lostMessages.areDue)
  }

  @Test
  fun `a new push token is due until the hub has it`() {
    hubIsAway = false
    catchUp.networkArrived()
    waitUntil("the first one is sent") { !push.isDue }
    services.tokens.token = "push-token-2"
    service.onNewToken("push-token-2")
    assertTrue(push.isDue)
    catchUp.networkArrived()
    waitUntil("the second one is sent") { !push.isDue }
    assertEquals(2, asked("/push-tokens/fcm"))
  }

  @Test
  fun `the first loss counts until the messages are there, and only for this hub`() {
    service.onDeletedMessages()
    settings.lastMessageAt = LAST_ARRIVED + 60_000
    service.onDeletedMessages()
    assertEquals(LAST_ARRIVED, settings.messagesLostSince)
    settings.useHub("http://127.0.0.1:1")
    assertNull(settings.messagesLostSince)
  }
}
