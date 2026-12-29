package expo.modules.tsynapsenative.push

import android.Manifest
import android.app.Application
import android.app.NotificationManager
import android.content.ClipboardManager
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.waitUntil
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf

@RunWith(RobolectricTestRunner::class)
class CopyTextTest {
  private val services = TestServices()
  private val notifications = context.getSystemService(NotificationManager::class.java)
  private val clipboard = context.getSystemService(ClipboardManager::class.java)

  @Before
  fun allow() = shadowOf(context.applicationContext as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)

  @After
  fun close() = services.close()

  private fun message(category: String, body: String, code: String? = null, key: String = "$category:1") = PushedMessage(
    key = key,
    id = "id-of-$key",
    title = "desk",
    body = body,
    channel = Channels.DEFAULT,
    data = listOfNotNull("category" to category, code?.let { "code" to it }).toMap(),
  )

  private fun press(category: String, body: String, code: String? = null) {
    MessageShade(context).show(message(category, body, code))
    val action = notifications.activeNotifications.single().notification.actions.single()
    assertTrue(action.isAuthenticationRequired)
    CopyText().onReceive(context, shadowOf(action.actionIntent).savedIntent)
  }

  private fun copied() = clipboard.primaryClip?.getItemAt(0)?.text?.toString()

  private fun isSensitive() = clipboard.primaryClipDescription?.extras?.getBoolean("android.content.extra.IS_SENSITIVE")

  @Test
  fun `a note is copied whole, leaves the screen and counts as read`() {
    services.current.settings.useHub(services.hub.url)
    press("note", "first line\nhttps://example.com/a?b=1")
    assertEquals("first line\nhttps://example.com/a?b=1", copied())
    assertEquals(false, isSensitive())
    assertTrue(notifications.activeNotifications.isEmpty())
    waitUntil("it waits for the hub") { services.current.hasNews }
  }

  @Test
  fun `only the code of a mirrored message is copied, and the keyboard does not show it`() {
    press("notification", "123 456 is your sign-in code", code = "123456")
    assertEquals("123456", copied())
    assertEquals(true, isSensitive())
  }

  @Test
  fun `what was cut off or is about something else has nothing to copy`() {
    assertNull(message("note", "the first half of a long text…").copyable)
    assertNull(message("files", "photo 1234.jpg", code = "1234").copyable)
    assertNull(message("notification", "See you at 1800").copyable)
  }
}
