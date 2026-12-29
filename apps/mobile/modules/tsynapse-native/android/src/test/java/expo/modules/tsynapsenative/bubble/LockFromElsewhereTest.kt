package expo.modules.tsynapsenative.bubble

import android.app.KeyguardManager
import android.app.NotificationManager
import android.os.Bundle
import com.google.firebase.messaging.RemoteMessage
import expo.modules.tsynapsenative.push.PushService
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import kotlinx.coroutines.runBlocking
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

@RunWith(RobolectricTestRunner::class)
class LockFromElsewhereTest {
  private val services = TestServices()
  private val lock = services.current.appLock
  private val fromElsewhere = services.current.lockFromElsewhere
  private val service = Robolectric.buildService(PushService::class.java).get()

  @Before
  fun prepare() {
    services.current.settings.useHub(services.hub.url)
    lock.use(null)
  }

  @After
  fun close() = services.close()

  private fun hasScreenLock(isSecure: Boolean) =
    shadowOf(context.getSystemService(KeyguardManager::class.java)).setIsDeviceSecure(isSecure)

  private fun nudge() = service.onMessageReceived(RemoteMessage(Bundle().apply { putString("nudge", "lock") }))

  private fun told() = services.hub.requests.filter { it.path.endsWith("/app-lock") }

  private fun tell() = runBlocking { fromElsewhere.tell() }

  @Test
  fun `a nudge locks the app, shows nothing, and the hub hears it once`() {
    hasScreenLock(true)
    nudge()
    assertFalse(lock.isOpen)
    assertTrue(context.getSystemService(NotificationManager::class.java).activeNotifications.isEmpty())
    assertEquals(1, services.work("delivery").size)
    assertTrue(tell())
    assertTrue(tell())
    val request = told().single()
    assertEquals("PUT", request.method)
    assertTrue(request.json.getBoolean("locked"))
  }

  @Test
  fun `a phone without a screen lock stays open and says so`() {
    hasScreenLock(false)
    nudge()
    assertTrue(lock.isOpen)
    assertTrue(tell())
    assertFalse(told().single().json.getBoolean("locked"))
  }

  @Test
  fun `the answer waits for the hub, and for the access that was taken away`() {
    hasScreenLock(true)
    fromElsewhere.carryOut()
    services.hub.respond = { TestHub.problem(503) }
    assertFalse(tell())
    services.hub.respond = { if (it.path.endsWith("/app-lock")) TestHub.problem(403) else null }
    assertTrue(tell())
    assertTrue(fromElsewhere.isUntold)
    services.hub.respond = { null }
    assertTrue(tell())
    assertFalse(fromElsewhere.isUntold)
  }
}
