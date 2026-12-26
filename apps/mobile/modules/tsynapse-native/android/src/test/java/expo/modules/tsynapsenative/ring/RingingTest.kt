package expo.modules.tsynapsenative.ring

import android.Manifest
import android.app.Application
import android.app.Notification
import android.app.NotificationManager
import android.hardware.camera2.CameraCharacteristics
import android.hardware.camera2.CameraManager
import android.media.AudioAttributes
import android.os.Bundle
import androidx.work.ListenableWorker
import androidx.work.testing.TestListenableWorkerBuilder
import com.google.firebase.messaging.RemoteMessage
import expo.modules.tsynapsenative.push.PushService
import expo.modules.tsynapsenative.push.RecentWithdrawals
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.waitUntil
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.async
import kotlinx.coroutines.runBlocking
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
import org.robolectric.shadows.ShadowCameraCharacteristics

private const val CAMERA = "back"

@RunWith(RobolectricTestRunner::class)
class RingingTest {
  private val services = TestServices()
  private val service = Robolectric.buildService(PushService::class.java).get()
  private val notifications = context.getSystemService(NotificationManager::class.java)
  private val cameras = context.getSystemService(CameraManager::class.java)
  private val now = System.currentTimeMillis()

  private val shown: Notification?
    get() = notifications.activeNotifications.singleOrNull()?.notification

  @Before
  fun allow() {
    RecentWithdrawals.forgetAll()
    shadowOf(context as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)
  }

  @After
  fun close() = services.close()

  private fun hear(vararg data: Pair<String, String>) = service.onMessageReceived(
    RemoteMessage(
      Bundle().apply {
        data.forEach { (name, value) -> putString(name, value) }
        putLong("google.sent_time", now)
      },
    ),
  )

  private fun ring(way: String) = hear(
    "ring" to way,
    "key" to "ring:phone-1",
    "id" to "id-1",
    "category" to "ring",
    "channel" to "urgent",
    "title" to "Desk looks for this phone",
    "body" to "It rings until you press Stop, or for 2 minutes",
    "endsIn" to "120000",
  )

  @Test
  fun `rings as an alarm, again and again, until somebody presses stop`() {
    ring("sound")
    val notice = checkNotNull(shown)
    assertTrue(notice.flags and Notification.FLAG_INSISTENT != 0)
    assertEquals(Notification.CATEGORY_ALARM, notice.category)
    assertTrue(notice.timeoutAfter in 1..120_000)
    val channel = notifications.getNotificationChannel(notice.channelId)
    assertEquals(NotificationManager.IMPORTANCE_HIGH, channel.importance)
    assertEquals(AudioAttributes.USAGE_ALARM, channel.audioAttributes.usage)
    assertEquals(alarmSound, channel.sound)
    val stop = shadowOf(notice.actions.single().actionIntent).savedIntent
    StopRinging().onReceive(context, stop)
    assertNull(shown)
  }

  @Test
  fun `stops when the one who asked says so, also when that comes first`() {
    ring("sound")
    hear("withdrawn" to "ring:phone-1")
    assertNull(shown)
    ring("sound")
    assertNull(shown)
  }

  @Test
  fun `the light blinks without a sound until it is stopped`() {
    shadowOf(cameras).addCamera(
      CAMERA,
      ShadowCameraCharacteristics.newCameraCharacteristics().also {
        shadowOf(it).set(CameraCharacteristics.FLASH_INFO_AVAILABLE, true)
      },
    )
    ring("light")
    val notice = checkNotNull(shown)
    assertFalse(notice.flags and Notification.FLAG_INSISTENT != 0)
    assertEquals(1, services.work("blink").size)
    val worker = TestListenableWorkerBuilder<BlinkWorker>(context).setInputData(blinksFor("ring:phone-1")).build()
    runBlocking {
      val blinking = async(Dispatchers.IO) { worker.doWork() }
      waitUntil("the light is on") { shadowOf(cameras).getTorchMode(CAMERA) }
      notifications.cancelAll()
      assertEquals(ListenableWorker.Result.success(), blinking.await())
    }
    assertFalse(shadowOf(cameras).getTorchMode(CAMERA))
  }

  @Test
  fun `a phone without a light only shows the message`() = runBlocking {
    ring("light")
    val worker = TestListenableWorkerBuilder<BlinkWorker>(context).setInputData(blinksFor("ring:phone-1")).build()
    assertEquals(ListenableWorker.Result.success(), worker.doWork())
  }
}
