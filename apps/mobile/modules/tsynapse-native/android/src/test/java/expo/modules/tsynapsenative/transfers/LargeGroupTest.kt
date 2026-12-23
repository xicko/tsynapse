package expo.modules.tsynapsenative.transfers

import android.Manifest
import android.app.Application
import android.app.NotificationManager
import androidx.core.app.NotificationCompat
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.waitUntil
import kotlinx.coroutines.async
import kotlinx.coroutines.awaitAll
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf

@RunWith(RobolectricTestRunner::class)
class LargeGroupTest {
  private val test = TransfersFixture()

  @Before
  fun mayNotify() = shadowOf(context as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)

  @After
  fun close() = test.close()

  @Test
  fun `500 files are sent and told as one`() {
    val many = SentGroup("many-0001", "Photos", 500, 500)
    val small = bytes(1)
    runBlocking {
      (1..500).map { number ->
        async { test.transfers.upload("photo-$number", test.store("$number.jpg", small), Delivery(group = many)) }
      }.awaitAll()
    }
    test.hold()
    waitUntil("all are there", seconds = 90) { test.hub.uploads.size == 500 && test.table.all().isEmpty() }
    val manager = context.getSystemService(NotificationManager::class.java)
    waitUntil("it is told") { manager.activeNotifications.isNotEmpty() }
    val shown = manager.activeNotifications.single().notification.extras
    assertEquals("Photos", shown.getCharSequence(NotificationCompat.EXTRA_TITLE))
    assertEquals("500 files uploaded to the hub", shown.getCharSequence(NotificationCompat.EXTRA_TEXT))
  }
}
