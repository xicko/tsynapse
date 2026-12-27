package expo.modules.tsynapsenative.push

import expo.modules.tsynapsenative.testing.FakePushTokens
import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.TestHub
import kotlinx.coroutines.async
import kotlinx.coroutines.awaitAll
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.shadows.ShadowLog
import java.io.IOException

@RunWith(RobolectricTestRunner::class)
class PushRegistrationTest {
  private val fixture = Fixture()
  private val hub = fixture.hub
  private val settings = fixture.settings
  private val tokens = FakePushTokens()
  private var now = 1_767_323_045_678L
  private var showsWork = false
  private val push = PushRegistration(settings, fixture.link, tokens, PushSeal(settings), { showsWork }, now = { now })

  @After
  fun close() = fixture.close()

  private fun register() = runBlocking { push.register() }

  private fun TestHub.savedTokens() =
    requests.filter { it.path.endsWith("/push-tokens/fcm") }.map { it.json.getString("token") }

  @Test
  fun `sends the token once`() {
    assertTrue(register())
    assertTrue(register())
    assertEquals(listOf("push-token-1"), hub.savedTokens())
  }

  @Test
  fun `says that this app draws messages itself`() {
    register()
    assertEquals("data", hub.requests.last().json.getString("accepts"))
  }

  @Test
  fun `an older hub gets the token without what it does not understand, until it does`() {
    hub.respond = { if ("accepts" in it.body) TestHub.problem(422) else null }
    assertTrue(register())
    assertFalse(hub.requests.last().json.has("accepts"))
    hub.respond = { null }
    assertTrue(register())
    assertEquals("data", hub.requests.last().json.getString("accepts"))
    val asked = hub.requests.size
    assertTrue(register())
    assertEquals(asked, hub.requests.size)
  }

  @Test
  fun `says whether this phone shows the agents at work, and says it again when that changes`() {
    register()
    showsWork = true
    repeat(2) { register() }
    showsWork = false
    register()
    assertEquals(listOf(false, true, false), hub.requests.filter { "push-tokens" in it.path }.map { it.json.optBoolean("showsWork") })
  }

  @Test
  fun `a hub that does not know the agents at work still sends messages that the app draws`() {
    showsWork = true
    hub.respond = { if ("showsWork" in it.body) TestHub.problem(422) else null }
    repeat(2) { assertTrue(register()) }
    assertEquals(3, hub.savedTokens().size)
    assertEquals("data", hub.requests.last().json.getString("accepts"))
  }

  @Test
  fun `sends a new token and sends again after a restart of the services`() {
    register()
    tokens.token = "push-token-2"
    register()
    settings.forgetSentPushToken()
    register()
    assertEquals(listOf("push-token-1", "push-token-2", "push-token-2"), hub.savedTokens())
  }

  @Test
  fun `sends the token again once a day, for a hub that lost it`() {
    val hour = 3_600_000L
    register()
    now += 23 * hour
    register()
    assertEquals(1, hub.savedTokens().size)
    now += 2 * hour
    repeat(2) { register() }
    assertEquals(2, hub.savedTokens().size)
    now -= 48 * hour
    repeat(2) { register() }
    assertEquals(3, hub.savedTokens().size)
  }

  @Test
  fun `sends the token again for a new device id`() {
    register()
    hub.deviceId = "phone-2"
    runBlocking { fixture.link.identify(hub.url) }
    register()
    assertEquals("/api/v1/devices/phone-2/push-tokens/fcm", hub.requests.last().path)
    assertEquals(2, hub.savedTokens().size)
  }

  @Test
  fun `does nothing when push is not set up`() {
    tokens.isSetUp = false
    tokens.failure = IOException("must not be asked")
    assertTrue(register())
    assertTrue(hub.requests.isEmpty())
  }

  @Test
  fun `tries again when the token or the hub is not available`() {
    tokens.failure = IOException("SERVICE_NOT_AVAILABLE")
    assertFalse(register())
    tokens.failure = null
    hub.respond = { TestHub.problem(503) }
    assertFalse(register())
    hub.respond = { null }
    assertTrue(register())
    assertEquals(listOf("push-token-1"), hub.savedTokens().distinct())
  }

  @Test
  fun `the next hub gets another token, so the previous one cannot push any more`() {
    register()
    TestHub().use { other ->
      settings.useHub(other.url)
      tokens.failure = IOException("offline")
      assertFalse(register())
      assertTrue(settings.pushTokenIsOutdated)
      tokens.failure = null
      assertTrue(register())
      assertTrue(register())
      assertEquals(1, tokens.replaced)
      assertEquals(listOf("replacement-1"), other.savedTokens())
      assertEquals(listOf("push-token-1"), hub.savedTokens())
    }
  }

  @Test
  fun `a hub that was left during the registration gets no token`() {
    tokens.beforeAnswer = { settings.useHub("http://127.0.0.1:1") }
    assertFalse(register())
    assertTrue(hub.requests.isEmpty())
  }

  @Test
  fun `two registrations at the same time send once`() = runBlocking {
    List(3) { async { push.register() } }.awaitAll()
    assertEquals(1, hub.savedTokens().size)
  }

  @Test
  fun `never logs or stores the token`() {
    hub.respond = { if (it.path.endsWith("/me")) null else TestHub.problem(422) }
    register()
    hub.respond = { null }
    register()
    assertFalse(ShadowLog.getLogs().any { "push-token-1" in it.msg })
    fixture.database.readableDatabase.rawQuery("SELECT value FROM settings", null).use { rows ->
      while (rows.moveToNext()) assertFalse("push-token-1" in rows.getString(0))
    }
  }
}
