package expo.modules.tsynapsenative.atwork

import android.Manifest
import android.app.Application
import android.app.Notification
import android.app.NotificationManager
import android.content.ComponentName
import android.content.Intent
import android.content.IntentFilter
import android.os.Bundle
import android.os.SystemClock
import androidx.core.app.NotificationCompat
import com.google.firebase.messaging.RemoteMessage
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.push.PushService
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
import java.util.concurrent.TimeUnit

private val holds = TimeUnit.MINUTES.toMillis(20)
private val oneWorks = mapOf(
  "atWork" to "1",
  "waiting" to "0",
  "begun" to "1000",
  "sessionId" to "session-1",
  "title" to "Fix the login",
  "computer" to "desk",
)
private val oneWaits = mapOf(
  "atWork" to "3",
  "waiting" to "1",
  "begun" to "1000",
  "sessionId" to "session-2",
  "title" to "Write the docs",
  "computer" to "laptop",
  "asks" to "permission",
  "tool" to "Bash",
  "since" to "5000",
)
private val nobodyWorks = mapOf("atWork" to "0")

@RunWith(RobolectricTestRunner::class)
class AtWorkNoticeTest {
  private val services = TestServices()
  private val service = Robolectric.buildService(PushService::class.java).get()
  private val notifications = context.getSystemService(NotificationManager::class.java)
  private val now = System.currentTimeMillis()

  private val shown: Notification?
    get() = notifications.activeNotifications.singleOrNull()?.notification

  @Before
  fun allow() = shadowOf(context as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)

  @After
  fun close() = services.close()

  private fun hear(data: Map<String, String>, sentAt: Long = now) = service.onMessageReceived(
    RemoteMessage(
      Bundle().apply {
        (data + ("endsIn" to holds.toString())).forEach { (name, value) -> putString(name, value) }
        putLong("google.sent_time", sentAt)
      },
    ),
  )

  private fun Notification.text(name: String) = extras.getCharSequence(name)?.toString()

  private fun press(intent: Intent) = PutAway().onReceive(context, intent)

  private fun Notification.hide() = press(shadowOf(actions.single().actionIntent).savedIntent)

  @Test
  fun `one agent at work is named, makes no sound and stays until it ends`() {
    hear(oneWorks + mapOf("tasksDone" to "3", "tasksTotal" to "7"))
    val notice = checkNotNull(shown)
    assertEquals("Fix the login", notice.text(Notification.EXTRA_TITLE))
    assertEquals("At work on desk, 3 of 7 tasks done", notice.text(Notification.EXTRA_TEXT))
    assertEquals(3 to 7, notice.extras.getInt(Notification.EXTRA_PROGRESS) to notice.extras.getInt(Notification.EXTRA_PROGRESS_MAX))
    assertEquals(1000L, notice.`when`)
    assertTrue(notice.flags and Notification.FLAG_ONGOING_EVENT != 0)
    assertTrue(NotificationCompat.isRequestPromotedOngoing(notice))
    assertEquals("3/7", NotificationCompat.getShortCriticalText(notice))
    assertEquals(NotificationManager.IMPORTANCE_LOW, notifications.getNotificationChannel(notice.channelId).importance)
    hear(nobodyWorks)
    assertNull(shown)
  }

  @Test
  fun `the one that waits comes first, with what it wants and since when`() {
    hear(oneWaits)
    val notice = checkNotNull(shown)
    assertEquals("Write the docs", notice.text(Notification.EXTRA_TITLE))
    assertEquals("Waits for you on laptop: wants to use Bash", notice.text(Notification.EXTRA_TEXT))
    assertEquals("2 more at work", notice.text(Notification.EXTRA_SUB_TEXT))
    assertEquals(5000L, notice.`when`)
    assertEquals("Waits", NotificationCompat.getShortCriticalText(notice))
  }

  @Test
  fun `a bar never hides which one waits`() {
    hear(oneWaits + mapOf("waiting" to "2", "tasksDone" to "3", "tasksTotal" to "7"))
    val notice = checkNotNull(shown)
    assertEquals(0, notice.extras.getInt(Notification.EXTRA_PROGRESS_MAX))
    assertEquals("2 agents wait for you", notice.text(Notification.EXTRA_TITLE))
    assertEquals("Write the docs: wants to use Bash", notice.text(Notification.EXTRA_TEXT))
  }

  @Test
  fun `a press opens the session, or the list when several work`() {
    val screen = ComponentName(context, "Screen")
    shadowOf(context.packageManager).run {
      addActivityIfNotPresent(screen)
      addIntentFilterForActivity(screen, IntentFilter(Intent.ACTION_MAIN).apply { addCategory(Intent.CATEGORY_LAUNCHER) })
    }
    fun opened() = shadowOf(checkNotNull(shown).contentIntent).savedIntent.extras
    hear(oneWaits)
    assertEquals("agents" to "session-2", opened()?.getString("category") to opened()?.getString("sessionId"))
    hear(mapOf("atWork" to "2", "waiting" to "0", "begun" to "1000"))
    assertEquals("2 agents at work", shown?.text(Notification.EXTRA_TITLE))
    assertEquals("agents" to null, opened()?.getString("category") to opened()?.getString("sessionId"))
  }

  @Test
  fun `it holds only as long as the hub said, counted from when it was sent`() {
    hear(oneWorks, sentAt = now - holds / 2)
    val left = checkNotNull(shown).timeoutAfter
    assertTrue("$left", left in 1..holds / 2)
  }

  @Test
  fun `an older state never replaces a newer one`() {
    hear(nobodyWorks, sentAt = now)
    hear(oneWorks, sentAt = now - 1)
    assertNull(shown)
  }

  @Test
  fun `states that come all at once are drawn slowly enough for Android to take each`() {
    hear(oneWorks)
    val first = SystemClock.elapsedRealtime()
    for (done in 1..4) hear(oneWorks + mapOf("tasksDone" to "$done", "tasksTotal" to "7"))
    assertEquals("At work on desk, 4 of 7 tasks done", shown?.text(Notification.EXTRA_TEXT))
    assertEquals(4 * BETWEEN_DRAWINGS, SystemClock.elapsedRealtime() - first)
  }

  @Test
  fun `hidden stays hidden until work starts again`() {
    hear(oneWorks)
    checkNotNull(shown).hide()
    waitUntil("it is gone") { shown == null }
    hear(oneWaits)
    hear(oneWorks + mapOf("begun" to "2000", "goesOn" to "true"))
    hear(oneWorks + mapOf("begun" to "2000"))
    assertNull(shown)
    hear(oneWorks + mapOf("begun" to "3000"))
    assertEquals("Fix the login", shown?.text(Notification.EXTRA_TITLE))
  }

  @Test
  fun `a swipe hides it, but its own end does not`() {
    hear(oneWorks)
    val swiped = shadowOf(checkNotNull(shown).deleteIntent).savedIntent
    press(Intent(swiped).putExtra("tsynapse.at-work.until", now - 1))
    assertNull(services.current.settings.workPutAway)
    press(swiped)
    waitUntil("it is gone") { shown == null }
    assertEquals(1000L, services.current.settings.workPutAway)
  }

  @Test
  fun `turned off in Android it shows nothing and the hub is told`() {
    assertTrue(services.current.atWork.isOn)
    notifications.getNotificationChannel(Channels.AT_WORK).importance = NotificationManager.IMPORTANCE_NONE
    assertFalse(services.current.atWork.isOn)
    hear(oneWorks)
    assertNull(shown)
    waitUntil("the hub is told") { services.active("delivery").isNotEmpty() }
  }
}
