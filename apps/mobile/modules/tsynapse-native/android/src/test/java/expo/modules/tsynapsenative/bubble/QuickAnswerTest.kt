package expo.modules.tsynapsenative.bubble

import android.Manifest
import android.app.Application
import android.app.KeyguardManager
import android.app.Notification
import android.app.NotificationManager
import android.content.Intent
import android.os.Bundle
import androidx.core.app.RemoteInput
import com.google.firebase.messaging.RemoteMessage
import expo.modules.tsynapsenative.push.PushService
import expo.modules.tsynapsenative.push.RecentWithdrawals
import expo.modules.tsynapsenative.storage.Removals
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.testing.FakeSessions
import expo.modules.tsynapsenative.testing.REQUEST
import expo.modules.tsynapsenative.testing.SESSION
import expo.modules.tsynapsenative.testing.TestHub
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
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf

@RunWith(RobolectricTestRunner::class)
class QuickAnswerTest {
  private val services = TestServices()
  private val sessions = FakeSessions(services.hub)
  private val push = Robolectric.buildService(PushService::class.java).get()
  private val notifications = context.getSystemService(NotificationManager::class.java)
  private val keyguard = shadowOf(context.getSystemService(KeyguardManager::class.java))

  @Before
  fun allow() {
    RecentWithdrawals.forgetAll()
    shadowOf(context as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)
    services.current.settings.useHub(services.hub.url)
    services.current.appLock.use(null)
  }

  @After
  fun close() = services.close()

  private fun arrives(key: String = "session:$SESSION", vararg more: Pair<String, String>): Notification {
    val fields = mapOf(
      "category" to "agents",
      "key" to key,
      "id" to "7",
      "title" to "Fix the tests",
      "body" to "Finished on desk",
      "sessionId" to SESSION,
    ) + more
    push.onMessageReceived(
      RemoteMessage(Bundle().apply { fields.forEach { (name, value) -> putString(name, value) } }),
    )
    return shown(key)
  }

  private fun shown(key: String = "session:$SESSION") =
    notifications.activeNotifications.single { it.tag == key }.notification

  private val Notification.text: String?
    get() = extras.getString(Notification.EXTRA_TEXT)

  private fun type(notification: Notification, text: String) {
    val action = notification.actions.single()
    val intent = Intent(shadowOf(action.actionIntent).savedIntent)
    val fields = action.remoteInputs.map { RemoteInput.Builder(it.resultKey).build() }.toTypedArray()
    RemoteInput.addResultsToIntent(fields, intent, Bundle().apply { putCharSequence(fields.single().resultKey, text) })
    QuickAnswer().onReceive(context, intent)
  }

  private fun toldAsRead() =
    Removals(ServiceDatabase(context)).next()?.items.orEmpty().map { "${it.key} ${it.messageId}" }

  @Test
  fun `an answer from the shade goes out once and the message counts as read`() {
    val arrived = arrives()
    assertTrue("the phone has to be unlocked", arrived.actions.single().isAuthenticationRequired)
    type(arrived, "go on")
    waitUntil("it is sent") { shown().text == "Sent" }
    assertEquals(listOf("go on"), sessions.answers)
    assertEquals(0, shown().actions?.size ?: 0)
    assertTrue(shown().timeoutAfter > 0)
    waitUntil("the hub hears it") { toldAsRead() == listOf("session:$SESSION 7") }
  }

  @Test
  fun `an answer that did not go out can be sent again with one press`() {
    sessions.disturb = { if (it.path.endsWith("/messages")) TestHub.problem(503) else null }
    type(arrives(), "go on")
    waitUntil("it says so") { shown().text.orEmpty().startsWith("Not sent") }
    assertEquals("Fix the tests", shown().extras.getString(Notification.EXTRA_TITLE))
    val again = shown().actions.single()
    assertEquals("Send again", again.title.toString())
    assertTrue(again.isAuthenticationRequired)
    sessions.disturb = { null }
    QuickAnswer().onReceive(context, shadowOf(again.actionIntent).savedIntent)
    waitUntil("it is sent") { shown().text == "Sent" }
    assertEquals(listOf("go on"), sessions.answers)
    assertEquals(1, sessions.asked("POST", "/messages").map { it.idempotencyKey }.toSet().size)
  }

  @Test
  fun `nothing goes out while the phone is locked`() {
    keyguard.setIsDeviceLocked(true)
    type(arrives(), "go on")
    waitUntil("it says so") { shown().text.orEmpty().startsWith("Not sent") }
    assertTrue(services.hub.requests.none { it.method == "POST" })
  }

  @Test
  fun `a request has no field, and with the app lock nothing has one`() {
    assertNull(arrives("approval:$REQUEST", "approvalId" to REQUEST).actions)
    services.current.appLock.use(5)
    assertNull(arrives().actions)
  }
}
