package expo.modules.tsynapsenative.mirror

import android.app.Notification
import androidx.core.app.NotificationCompat
import expo.modules.tsynapsenative.testing.posted
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class NotificationFilterTest {
  private val filter = NotificationFilter(ownPackage = "org.example.mirror")

  @Test
  fun `accepts a message`() {
    assertTrue(filter.accepts(posted()))
    assertTrue(filter.accepts(posted { setCategory(NotificationCompat.CATEGORY_MESSAGE) }))
    assertTrue(filter.accepts(posted { setGroup("chat") }))
  }

  @Test
  fun `skips apps that show pushed messages and the system`() {
    for (app in listOf("org.example.mirror", "io.heckel.ntfy", "com.xicko.tsync", "com.android.systemui")) {
      assertFalse(app, filter.accepts(posted(app = app)))
    }
  }

  @Test
  fun `skips what is ongoing, a summary, playing or in progress`() {
    val skipped = mapOf(
      "ongoing" to posted { setOngoing(true) },
      "summary" to posted { setGroup("chat").setGroupSummary(true) },
      "playing" to posted { setCategory(NotificationCompat.CATEGORY_TRANSPORT) },
      "progress" to posted { setCategory(NotificationCompat.CATEGORY_PROGRESS) },
      "service" to posted().apply {
        notification.flags = notification.flags or Notification.FLAG_FOREGROUND_SERVICE
      },
    )
    skipped.forEach { (kind, notification) -> assertFalse(kind, filter.accepts(notification)) }
  }
}
