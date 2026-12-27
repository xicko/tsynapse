package expo.modules.tsynapsenative

import android.Manifest
import android.app.Application
import android.app.NotificationManager
import android.provider.Settings
import android.service.notification.NotificationListenerService
import androidx.work.testing.TestListenableWorkerBuilder
import expo.modules.tsynapsenative.bubble.AnswerPlace
import expo.modules.tsynapsenative.mirror.MirrorListener
import expo.modules.tsynapsenative.push.PushService
import expo.modules.tsynapsenative.schedule.ConnectionWorker
import expo.modules.tsynapsenative.storage.Connection
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.posted
import expo.modules.tsynapsenative.testing.waitUntil
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.shadows.ShadowNotificationListenerService

@RunWith(RobolectricTestRunner::class)
class ServicesTest {
  private val test = TestServices()
  private val hub = test.hub
  private val services = test.current
  private val notifications = context.getSystemService(NotificationManager::class.java)

  @Before
  fun allowNotifications() =
    shadowOf(context as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)

  @After
  fun close() = test.close()

  private fun bodies() = hub.storedText("body")

  private fun checkConnection() = runBlocking {
    TestListenableWorkerBuilder<ConnectionWorker>(context).build().doWork()
  }

  private fun refuse() {
    hub.respond = { TestHub.problem(403) }
  }

  private fun shownNotices() = notifications.activeNotifications.size

  @Test
  fun `the listener passes on what Android posts and removes`() {
    services.settings.useHub(hub.url)
    val listener = Robolectric.buildService(MirrorListener::class.java).get()
    listener.onNotificationPosted(posted())
    listener.onNotificationPosted(posted())
    listener.onNotificationRemoved(posted())
    listener.onNotificationPosted(posted())
    listener.onNotificationPosted(posted(text = "end", id = 9))
    waitUntil("the last one arrives") { bodies().lastOrNull() == "end" }
    assertEquals(listOf("Lunch?", "Lunch?", "end"), bodies())
  }

  @Test
  fun `the hub hears what the owner removed, and nothing of the apps it does not know`() {
    services.settings.useHub(hub.url)
    val listener = Robolectric.buildService(MirrorListener::class.java).get()
    listener.onNotificationPosted(posted())
    waitUntil("it arrives") { bodies().isNotEmpty() }
    listener.onNotificationRemoved(posted(app = context.packageName), null, NotificationListenerService.REASON_CANCEL)
    listener.onNotificationRemoved(posted(id = 2), null, NotificationListenerService.REASON_TIMEOUT)
    listener.onNotificationRemoved(posted(), null, NotificationListenerService.REASON_CLICK)
    val told = { hub.requests.filter { it.path.endsWith("/notification-removals") } }
    waitUntil("the hub hears of it") { told().isNotEmpty() }
    val removed = told().single().json.getJSONArray("items")
    assertEquals(1, removed.length())
    assertEquals(hub.storedText("shownAs").single(), removed.getJSONObject(0).getString("shownAs"))
  }

  @Test
  fun `sends what appeared while the listener was away, but nothing from before the first access`() {
    services.settings.useHub(hub.url)
    val before = posted(text = "before", id = 1, postTime = System.currentTimeMillis() - 60_000)
    services.listenerConnected(listOf(before))

    test.startProcess()
    val missed = posted(text = "missed", id = 2, postTime = System.currentTimeMillis() + 1_000)
    test.current.listenerConnected(listOf(before, missed))
    waitUntil("the missed one arrives") { bodies().isNotEmpty() }

    test.startProcess()
    val end = posted(text = "end", id = 3, postTime = System.currentTimeMillis() + 2_000)
    test.current.listenerConnected(listOf(before, missed, end))
    waitUntil("the last one arrives") { bodies().lastOrNull() == "end" }
    assertEquals(listOf("missed", "end"), bodies())
  }

  @Test
  fun `asks Android for the listener again, but only with access`() {
    val before = ShadowNotificationListenerService.getRebindRequestCount()
    services.useHub(hub.url)
    assertEquals(before, ShadowNotificationListenerService.getRebindRequestCount())
    Settings.Secure.putString(
      context.contentResolver,
      "enabled_notification_listeners",
      MirrorListener.component(context).flattenToString(),
    )
    services.start()
    assertEquals(before + 1, ShadowNotificationListenerService.getRebindRequestCount())
  }

  @Test
  fun `a new push token is sent soon`() {
    services.settings.useHub(hub.url)
    Robolectric.buildService(PushService::class.java).get().onNewToken("push-token-2")
    assertEquals(1, test.active("delivery").size)
  }

  @Test
  fun `the push token is sent again after every start`() = runBlocking {
    services.useHub(hub.url)
    repeat(2) { assertTrue(services.deliver()) }
    services.start()
    assertTrue(services.deliver())
    assertEquals(2, hub.requests.count { it.path.endsWith("/push-tokens/fcm") })
  }

  @Test
  fun `an answer that is not sent goes along only with the same hub, whatever the new address says`() = runBlocking {
    val place = AnswerPlace("session-1")
    val otherAddress = hub.url.replace("localhost", "127.0.0.1")
    services.useHub(hub.url)
    assertTrue(services.deliver())
    services.answers.write(place, "run it again")
    services.answers.saved()
    services.useHub(otherAddress, before = hub.url)
    assertEquals("run it again", services.answers.draft(place))
    services.useHub(hub.url)
    assertTrue(services.deliver())
    assertEquals("", services.answers.draft(place))
  }

  @Test
  fun `shows the notice of an outage again after a restart of the phone`() {
    services.settings.useHub(hub.url)
    refuse()
    repeat(2) { checkConnection() }
    assertEquals(1, shownNotices())

    notifications.cancelAll()
    checkConnection()
    assertEquals(0, shownNotices())

    test.startProcess().startAfterRestart()
    checkConnection()
    assertEquals(1, shownNotices())
  }

  @Test
  fun `takes the notice back with what it was about`() {
    val endings = listOf<() -> Unit>(
      { services.useHub("http://other.test:7420") },
      { services.useConnectionService(false) },
      { services.useConnectionNotices(false) },
    )
    for (end in endings) {
      services.settings.useHub(hub.url)
      services.settings.connectionServiceEnabled = true
      services.settings.connectionNoticesEnabled = true
      refuse()
      checkConnection()
      assertEquals(1, shownNotices())
      end()
      assertEquals(0, shownNotices())
      assertEquals(Connection.OK, services.settings.announcedConnection)
    }
  }

  @Test
  fun `a notice that was switched off and on during an outage comes back`() {
    services.settings.useHub(hub.url)
    refuse()
    checkConnection()
    services.useConnectionNotices(false)
    services.useConnectionNotices(true)
    checkConnection()
    assertEquals(1, shownNotices())
  }

  @Test
  fun `the hub hears that the phone is in use, and that phones ring as always`() {
    services.settings.useHub(hub.url)
    services.appIsInFront(true)
    services.use.switch(true)
    val told = { hub.requests.filter { it.path == "/api/v1/devices/phone-1/activity" } }
    waitUntil("the hub hears it") { told().isNotEmpty() }
    services.use.switch(false)
    waitUntil("the hub hears the end") { told().size == 2 }
    val (began, ended) = told().map { it.json }
    assertTrue(began.getBoolean("inUse") && began.getBoolean("phonesRing"))
    assertEquals(600, began.getInt("seconds"))
    assertEquals(false, ended.getBoolean("inUse"))
  }
}
