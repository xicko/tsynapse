package expo.modules.tsynapsenative.onlookers

import android.Manifest
import android.app.Application
import android.app.Notification
import android.app.NotificationManager
import android.content.ComponentName
import android.content.Intent
import android.content.IntentFilter
import android.os.Bundle
import com.google.firebase.messaging.RemoteMessage
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.push.PushService
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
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

private const val CONTROLLED = """{"name":"laptop","way":"scrcpy","since":"2026-01-02T03:04:05Z"}"""

@RunWith(RobolectricTestRunner::class)
class OnlookersTest {
  private val services = TestServices()
  private val service = Robolectric.buildService(PushService::class.java).get()
  private val notifications = context.getSystemService(NotificationManager::class.java)

  private val shown: Notification?
    get() = notifications.activeNotifications.singleOrNull()?.notification

  @Before
  fun prepare() {
    shadowOf(context as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)
    services.current.settings.useHub(services.hub.url)
  }

  @After
  fun close() = services.close()

  private fun hearThat(vararg onlookers: String) {
    services.hub.respond = { request ->
      if ("/devices/" in request.path) TestHub.json("""{"controlledBy":[${onlookers.joinToString()}]}""") else null
    }
    service.onMessageReceived(RemoteMessage(Bundle().apply { putString("nudge", "onlookers") }))
  }

  private fun titleOf(notice: Notification?) = notice?.extras?.getCharSequence(Notification.EXTRA_TITLE)?.toString()

  @Test
  fun `a small silent sign stays while the phone is controlled`() {
    hearThat(CONTROLLED)
    val notice = checkNotNull(shown)
    assertEquals("Controlled by laptop", titleOf(notice))
    assertEquals(1_767_323_045_000, notice.`when`)
    assertTrue(notice.flags and Notification.FLAG_ONGOING_EVENT != 0)
    assertEquals(NotificationManager.IMPORTANCE_LOW, notifications.getNotificationChannel(Channels.ONLOOKERS).importance)
    hearThat()
    assertNull(shown)
  }

  @Test
  fun `a press opens the page of this phone`() {
    val screen = ComponentName(context, "Screen")
    shadowOf(context.packageManager).run {
      addActivityIfNotPresent(screen)
      addIntentFilterForActivity(screen, IntentFilter(Intent.ACTION_MAIN).apply { addCategory(Intent.CATEGORY_LAUNCHER) })
    }
    hearThat(CONTROLLED)
    val opened = shadowOf(checkNotNull(shown).contentIntent).savedIntent.extras
    assertEquals("devices", opened?.getString("category"))
    assertEquals(checkNotNull(services.current.settings.deviceId), opened?.getString("deviceId"))
  }

  @Test
  fun `everybody who looks is named, also one that only watches or is unknown`() {
    hearThat(CONTROLLED, """{"name":"desk","way":"scrcpy","onlyWatches":true}""", """{"way":"scrcpy"}""")
    assertEquals("Controlled by laptop, Watched by desk, Controlled by an unknown device", titleOf(shown))
  }
}
