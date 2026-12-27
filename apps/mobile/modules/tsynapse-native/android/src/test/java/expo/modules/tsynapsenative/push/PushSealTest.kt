package expo.modules.tsynapsenative.push

import android.Manifest
import android.app.Application
import android.app.NotificationManager
import android.content.Intent
import android.os.Bundle
import android.util.Base64
import com.google.firebase.messaging.RemoteMessage
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertArrayEquals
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

private const val LAST_ARRIVED = 1_767_323_045_678L
private const val UNREAD =
  "{\"knownSince\":\"2026-01-01T00:00:00Z\",\"items\":[" +
    "{\"sentAt\":\"2026-01-02T04:00:00Z\",\"data\":{\"key\":\"note:9\",\"id\":\"9\",\"title\":\"from the hub\"}}]}"

@RunWith(RobolectricTestRunner::class)
class PushSealTest {
  private val services = TestServices()
  private val hub = services.hub
  private val settings = services.current.settings
  private val service = Robolectric.buildService(PushService::class.java).get()
  private val notifications = context.getSystemService(NotificationManager::class.java)
  private var knowsSeals = true

  @Before
  fun prepare() {
    RecentWithdrawals.forgetAll()
    shadowOf(context as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)
    settings.useHub(hub.url)
    settings.lastMessageAt = LAST_ARRIVED
    hub.respond = {
      when {
        !knowsSeals && "sealKey" in it.body -> TestHub.problem(422)
        it.path.endsWith("/unread-messages") -> TestHub.json(UNREAD)
        else -> null
      }
    }
    register()
  }

  @After
  fun close() = services.close()

  private fun register() = assertTrue(runBlocking { services.current.push.register() })

  private fun sentKeys() = hub.requests.filter { "sealKey" in it.body }.map { Base64.decode(it.json.getString("sealKey"), Base64.DEFAULT) }

  private fun note(id: Int) = mapOf("key" to "note:$id", "id" to "$id", "title" to "desk", "body" to "Grüße 👋")

  private fun sealed(fields: Map<String, String>, key: ByteArray = sentKeys().last()) = fields + ("seal" to sealOf(key, fields))

  private fun bundle(fields: Map<String, String>) = Bundle().apply { fields.forEach { (name, value) -> putString(name, value) } }

  private fun arrives(fields: Map<String, String>) = service.onMessageReceived(RemoteMessage(bundle(fields)))

  private fun shown() = notifications.activeNotifications.map { it.tag }.toSet()

  private fun askTheHub() = runBlocking { services.current.deliver() }

  @Test
  fun `the seal is the one that the hub makes`() {
    val key = ByteArray(32) { it.toByte() }
    val data = mapOf("title" to "Grüße 👋", "body" to "", "key" to "note:1", "category" to "notes")
    assertEquals("hrUhFuC_0rzxtIxJs4xABsrOb1gPlOIZQjGuXED0bws", sealOf(key, data))
    assertEquals(sealOf(key, data), sealOf(key, sealed(data, key)))
  }

  @Test
  fun `only what the hub sealed is shown`() {
    arrives(sealed(note(1)))
    arrives(note(2))
    arrives(sealed(note(3), key = ByteArray(32)))
    arrives(sealed(note(4)) + ("body" to "another text"))
    arrives(sealed(note(5)) + ("url" to "https://example.com"))
    arrives(mapOf("withdrawn" to "note:1"))
    assertEquals(setOf("note:1"), shown())
    arrives(sealed(mapOf("withdrawn" to "note:1")) + ("google.sent_time" to "1"))
    assertEquals(32, sentKeys().single().size)
  }

  @Test
  fun `what Firebase would draw by itself is refused, too`() {
    val drawn = bundle(mapOf("gcm.n.e" to "1", "gcm.n.title" to "desk", "gcm.n.body" to "any text", "google.message_id" to "1"))
    service.handleIntent(Intent("com.google.android.c2dm.intent.RECEIVE").putExtras(drawn))
    assertEquals(emptySet<String>(), shown())
    assertTrue(services.current.lostMessages.areDue)
  }

  @Test
  fun `after a wrong seal the phone asks the hub and gives it the same key again`() {
    arrives(sealed(note(1), key = ByteArray(32)))
    assertTrue(services.current.lostMessages.areDue)
    assertTrue(services.current.push.isDue)
    askTheHub()
    assertEquals(setOf("note:9"), shown())
    assertFalse(services.current.push.isDue)
    val (first, second) = sentKeys()
    assertArrayEquals(first, second)
    arrives(sealed(note(1)))
    assertEquals(setOf("note:1", "note:9"), shown())
  }

  @Test
  fun `a hub that went back to a version without seals is believed again`() {
    knowsSeals = false
    arrives(note(1))
    assertEquals(emptySet<String>(), shown())
    askTheHub()
    assertNull(settings.pushSealKey)
    arrives(note(2))
    assertEquals(setOf("note:2", "note:9"), shown())
  }

  @Test
  fun `each hub gets a key of its own`() {
    TestHub().use { other ->
      settings.useHub(other.url)
      assertNull(settings.pushSealKey)
      register()
      val given = other.requests.last { "sealKey" in it.body }.json.getString("sealKey")
      assertFalse(sentKeys().single().contentEquals(Base64.decode(given, Base64.DEFAULT)))
    }
  }
}
