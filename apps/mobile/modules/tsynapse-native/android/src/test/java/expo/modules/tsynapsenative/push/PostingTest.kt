package expo.modules.tsynapsenative.push

import android.Manifest
import android.app.Application
import android.app.Notification
import android.app.NotificationManager
import androidx.core.app.NotificationCompat
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.testing.context
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config

private const val TAG = "posting-test"
private const val ID = 7

@RunWith(RobolectricTestRunner::class)
class PostingTest {
  private val notifications = context.getSystemService(NotificationManager::class.java)
  private var drawn = 0

  @Before
  fun createChannels() = Channels.create(context)

  private fun draw(): Notification {
    drawn += 1
    return NotificationCompat.Builder(context, Channels.DEFAULT).setSmallIcon(R.drawable.tsynapse_notification).build()
  }

  @Test
  fun `posts and says so when the owner allowed it`() {
    shadowOf(context as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)
    assertTrue(postNotice(context, TAG, ID, ::draw))
    assertEquals(TAG, notifications.activeNotifications.single().tag)
  }

  @Test
  fun `draws and posts nothing without the permission`() {
    shadowOf(context as Application).denyPermissions(Manifest.permission.POST_NOTIFICATIONS)
    assertNothingIsPosted()
  }

  @Test
  @Config(sdk = [31])
  fun `counts the switch of the app where Android has no permission for it`() {
    assertTrue(mayNotify(context))
    shadowOf(notifications).setNotificationsEnabled(false)
    assertNothingIsPosted()
  }

  private fun assertNothingIsPosted() {
    assertFalse(mayNotify(context))
    assertFalse(postNotice(context, TAG, ID, ::draw))
    assertEquals(0, drawn)
    assertTrue(notifications.activeNotifications.isEmpty())
  }
}
