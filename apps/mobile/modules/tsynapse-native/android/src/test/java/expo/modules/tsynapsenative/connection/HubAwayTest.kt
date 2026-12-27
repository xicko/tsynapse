package expo.modules.tsynapsenative.connection

import android.Manifest
import android.app.Application
import android.app.Notification
import android.app.NotificationManager
import android.os.Bundle
import android.util.Base64
import androidx.work.testing.TestListenableWorkerBuilder
import com.google.firebase.messaging.RemoteMessage
import expo.modules.tsynapsenative.push.PushService
import expo.modules.tsynapsenative.push.RecentWithdrawals
import expo.modules.tsynapsenative.push.sealOf
import expo.modules.tsynapsenative.schedule.HubAwayWorker
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.test.runTest
import okhttp3.mockwebserver.MockResponse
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

private val away = mapOf("hubAway" to "true")
private val back = mapOf(
  "key" to "hub-back",
  "id" to "1",
  "category" to "hub-back",
  "title" to "The hub is back",
  "body" to "It did not answer for 12 minutes.",
)
private const val UNREAD =
  "{\"knownSince\":\"2026-01-01T00:00:00Z\",\"items\":[{\"sentAt\":\"2026-01-02T04:00:00Z\"," +
    "\"data\":{\"key\":\"hub-back\",\"id\":\"1\",\"category\":\"hub-back\",\"title\":\"The hub is back\"}}]}"

@RunWith(RobolectricTestRunner::class)
class HubAwayTest {
  private val services = TestServices()
  private val hub = services.hub
  private val settings = services.current.settings
  private val service = Robolectric.buildService(PushService::class.java).get()
  private val notifications = context.getSystemService(NotificationManager::class.java)

  @Before
  fun agreeOnASeal() {
    RecentWithdrawals.forgetAll()
    shadowOf(context as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)
    settings.useHub(hub.url)
    assertTrue(runBlocking { services.current.push.register() })
  }

  @After
  fun close() = services.close()

  private fun sealed(fields: Map<String, String>): Map<String, String> {
    val key = hub.requests.last { "sealKey" in it.body }.json.getString("sealKey")
    return fields + ("seal" to sealOf(Base64.decode(key, Base64.DEFAULT), fields))
  }

  private fun arrives(fields: Map<String, String>) = service.onMessageReceived(
    RemoteMessage(Bundle().apply { fields.forEach { (name, value) -> putString(name, value) } }),
  )

  private fun theHubStops() {
    hub.respond = { MockResponse().setResponseCode(502) }
  }

  private suspend fun look() = TestListenableWorkerBuilder<HubAwayWorker>(context).build().doWork()

  private fun titles() = notifications.activeNotifications.map { it.notification.extras.getString(Notification.EXTRA_TITLE) }

  @Test
  fun `a message without a seal can only make the phone look at the hub`() = runTest {
    arrives(away)
    assertEquals(1, services.active("hub-away").size)
    assertFalse(services.current.lostMessages.areDue)
    look()
    assertEquals(emptyList<String>(), titles())
  }

  @Test
  fun `says in its own words that the hub is away`() = runTest {
    theHubStops()
    arrives(away)
    look()
    assertEquals(listOf("The hub does not answer"), titles())
  }

  @Test
  fun `every other message without a seal is refused, also with this one in it`() {
    listOf("title" to "Call this number", "body" to "Now", "url" to "https://example.com").forEach { arrives(away + it) }
    arrives(mapOf("hubAway" to "Call this number"))
    arrives(back)
    assertTrue(services.active("hub-away").isEmpty())
    assertTrue(services.current.lostMessages.areDue)
    assertEquals(emptyList<String>(), titles())
  }

  @Test
  fun `the news that the hub is back takes the place of the notice`() = runTest {
    theHubStops()
    look()
    arrives(sealed(back))
    assertEquals(listOf("The hub is back"), titles())
  }

  @Test
  fun `a phone that never lost the hub hears nothing of the outage of another computer`() = runTest {
    arrives(away)
    look()
    arrives(sealed(back))
    assertEquals(emptyList<String>(), titles())

    hub.respond = { request -> TestHub.json(UNREAD).takeIf { request.path.endsWith("/unread-messages") } }
    services.current.lostMessages.wereLost()
    services.current.deliver()
    assertFalse(services.current.lostMessages.areDue)
    assertEquals(emptyList<String>(), titles())
  }

  @Test
  fun `a phone that does not want to hear of a lost hub hears neither`() = runTest {
    settings.connectionNoticesEnabled = false
    theHubStops()
    look()
    arrives(sealed(back))
    assertEquals(emptyList<String>(), titles())
  }
}
