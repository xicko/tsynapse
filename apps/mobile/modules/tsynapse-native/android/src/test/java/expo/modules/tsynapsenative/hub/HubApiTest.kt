package expo.modules.tsynapsenative.hub

import expo.modules.tsynapsenative.battery.Battery
import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.TestHub
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.async
import kotlinx.coroutines.cancelAndJoin
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import okhttp3.mockwebserver.MockResponse
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.net.InetAddress
import java.net.ServerSocket
import java.util.concurrent.TimeUnit

@RunWith(RobolectricTestRunner::class)
class HubApiTest {
  private val fixture = Fixture(limitMillis = 500)
  private val hub = fixture.hub
  private val api = fixture.api

  @After
  fun close() = fixture.close()

  private suspend fun askWhoThisIs() = withTimeout(5_000) { api.me(hub.url) }

  @Test
  fun `asks the hub who this device is`() = runBlocking {
    val answer = api.me(hub.url) as HubAnswer.Accepted
    assertEquals("phone-1", answer.deviceId)
    assertEquals("hub-1", answer.hubId)
    assertEquals("GET /api/v1/me", hub.requests.single().let { "${it.method} ${it.path}" })
  }

  @Test
  fun `reports the battery`() = runBlocking {
    val answer = api.reportBattery(hub.url, "phone-1", Battery(83, true, 1_767_323_045_678))
    assertEquals(HubAnswer.Accepted(null, onTailnet = false), answer)
    val request = hub.requests.single()
    assertEquals("PUT /api/v1/devices/phone-1/battery", "${request.method} ${request.path}")
    assertEquals(83, request.json.getInt("level"))
    assertEquals(true, request.json.getBoolean("charging"))
    assertEquals("2026-01-02T03:04:05.678Z", request.json.getString("measuredAt"))
    assertEquals(3, request.json.length())
  }

  @Test
  fun `sends a notification`() = runBlocking {
    api.mirror(hub.url, "phone-1", """{"appId":"org.example.chat"}""")
    val request = hub.requests.single()
    assertEquals("POST /api/v1/devices/phone-1/notifications", "${request.method} ${request.path}")
    assertEquals("org.example.chat", request.json.getString("appId"))
  }

  @Test
  fun `sends a batch compressed and reads how far the hub got`() = runBlocking {
    hub.respond = { TestHub.json("""{"lastSequence":4294967297,"results":[{"lastSequence":1}]}""") }
    val batch = """{"queueId":"q","items":[{"sequence":4294967297,"body":"Чай?"}]}"""
    val answer = api.mirrorBatch(hub.url, "phone-1", batch)
    assertEquals(HubAnswer.Accepted(null, onTailnet = false, lastSequence = 4_294_967_297), answer)
    val request = hub.requests.single()
    assertEquals("POST /api/v1/devices/phone-1/notifications/batch", "${request.method} ${request.path}")
    assertEquals(batch, request.body)
  }

  @Test
  fun `a batch may take longer than a small request`() = runBlocking {
    hub.respond = { TestHub.json("""{"lastSequence":1}""").setHeadersDelay(800, TimeUnit.MILLISECONDS) }
    assertEquals(HubAnswer.Unreachable, askWhoThisIs())
    assertEquals(
      HubAnswer.Accepted(null, onTailnet = false, lastSequence = 1),
      api.mirrorBatch(hub.url, "phone-1", "{}"),
    )
  }

  @Test
  fun `saves a push token`() = runBlocking {
    api.savePushToken(hub.url, "phone-1", "token:1")
    val request = hub.requests.single()
    assertEquals("PUT /api/v1/devices/phone-1/push-tokens/fcm", "${request.method} ${request.path}")
    assertEquals("""{"token":"token:1"}""", request.body)
  }

  @Test
  fun `a device id cannot change the path`() = runBlocking {
    api.mirror(hub.url, "../../me", "{}")
    assertEquals("/api/v1/devices/..%2F..%2Fme/notifications", hub.requests.single().path)
  }

  @Test
  fun `passes on what the hub refuses`() = runBlocking {
    for (status in listOf(400, 401, 403, 404, 409, 422, 429, 500, 503)) {
      hub.respond = { TestHub.problem(status) }
      assertEquals(HubAnswer.Refused(status), api.me(hub.url))
    }
  }

  @Test
  fun `only a hub can accept or refuse`() = runBlocking {
    val strangers = listOf(
      MockResponse().setHeader("Content-Type", "text/html").setBody("<html>Sign in to this network</html>"),
      MockResponse().setResponseCode(302).setHeader("Location", "http://portal.test/"),
      MockResponse().setResponseCode(404).setHeader("Content-Type", "text/html").setBody("not here"),
      MockResponse().setResponseCode(502).setBody("bad gateway"),
      MockResponse().setHeader("Content-Type", "text/plain").setBody("""{"deviceId":"phone-1"}"""),
      TestHub.json("{ not json"),
    )
    for (stranger in strangers) {
      hub.respond = { stranger }
      assertEquals(HubAnswer.Unreachable, api.mirror(hub.url, "phone-1", "{}"))
    }
    assertEquals(strangers.size, hub.requests.size)
  }

  @Test
  fun `reads the ids and nothing else`() = runBlocking {
    val answers = mapOf(
      """{"tags":["a"],"device":{"deviceId":"nested"},"deviceId":"phone-1","login":null}""" to "phone-1",
      """{"deviceId":"phone-1","hubId":null,"lastSequence":"7"}""" to "phone-1",
      """{"deviceId":""}""" to null,
      """{"deviceId":null}""" to null,
      """{"deviceId":{"deviceId":"phone-1"}}""" to null,
      "{}" to null,
    )
    for ((body, deviceId) in answers) {
      hub.respond = { TestHub.json(body) }
      assertEquals(body, HubAnswer.Accepted(deviceId, onTailnet = false), askWhoThisIs())
    }
  }

  @Test
  fun `an answer that is not one whole object is no answer`() = runBlocking {
    val answers = listOf("", "[]", "\"phone-1\"", """{"deviceId":"phone-1"""", """{"deviceId":"phone-1"} {}""")
    for (body in answers) {
      hub.respond = { TestHub.json(body) }
      assertEquals(body, HubAnswer.Unreachable, askWhoThisIs())
    }
  }

  @Test
  fun `a deeply nested answer does not end the app`() = runBlocking {
    for (depth in listOf(5_000, 30_000, 65_000)) {
      hub.respond = { TestHub.json("""{"a":""" + "[".repeat(depth)) }
      assertEquals(HubAnswer.Unreachable, askWhoThisIs())
      hub.respond = { TestHub.json("""{"a":""" + "[".repeat(depth) + "]".repeat(depth) + "}") }
      assertEquals(depth < 32_000, askWhoThisIs() is HubAnswer.Accepted)
    }
  }

  @Test
  fun `gives up on a hub that does not answer`() = runBlocking {
    hub.respond = { TestHub.silence() }
    assertEquals(HubAnswer.Unreachable, askWhoThisIs())
  }

  @Test
  fun `an address that is not an address is unreachable`() = runBlocking {
    assertEquals(HubAnswer.Unreachable, api.me("not an address"))
    assertEquals(HubAnswer.Unreachable, api.me("ftp://hub.test"))
  }

  @Test
  fun `closes the connection when the work is cancelled`() = runBlocking {
    Fixture(limitMillis = 60_000).use { patient ->
      ServerSocket(0, 1, InetAddress.getLoopbackAddress()).use { server ->
        val asking = async(Dispatchers.IO) { patient.api.me("http://127.0.0.1:${server.localPort}") }
        server.accept().use { connection ->
          connection.soTimeout = 5_000
          val request = connection.getInputStream().bufferedReader()
          while (request.readLine().isNotEmpty()) continue
          asking.cancelAndJoin()
          assertNull(request.readLine())
        }
      }
    }
  }
}
