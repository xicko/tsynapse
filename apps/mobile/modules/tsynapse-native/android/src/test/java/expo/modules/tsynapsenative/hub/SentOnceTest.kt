package expo.modules.tsynapsenative.hub

import android.app.Application
import com.facebook.react.modules.network.OkHttpClientProvider
import expo.modules.tsynapsenative.TsynapseNativePackage
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.transfers.FileApi
import expo.modules.tsynapsenative.wireless.AdbPortCall
import kotlinx.coroutines.runBlocking
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.mockwebserver.Dispatcher
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import okhttp3.mockwebserver.RecordedRequest
import okhttp3.mockwebserver.SocketPolicy
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.shadows.ShadowSystemClock
import java.net.InetAddress
import java.time.Duration
import java.util.concurrent.CopyOnWriteArrayList

@RunWith(RobolectricTestRunner::class)
class SentOnceTest {
  private val server = MockWebServer()
  private val arrived = CopyOnWriteArrayList<RecordedRequest>()
  private val guard = TailnetGuard({ false }, { false })
  private var breaks = true
  private var address = "127.0.0.1"

  private val hubUrl: String
    get() = "http://$address:${server.port}"
  private val calls = HubCalls(guard, { hubUrl }, 2_000)

  init {
    server.dispatcher = object : Dispatcher() {
      override fun dispatch(request: RecordedRequest): MockResponse {
        arrived += request
        val isFirst = arrived.count { it.path == request.path } == 1
        if ("lost" in request.path.orEmpty() && isFirst && breaks) {
          return MockResponse().setSocketPolicy(SocketPolicy.DISCONNECT_AFTER_REQUEST)
        }
        return TestHub.json("{}")
      }
    }
    server.start(InetAddress.getByName("0.0.0.0"), 0)
  }

  @After
  fun close() {
    OkHttpClientProvider.setOkHttpClientFactory(null)
    server.shutdown()
  }

  private fun timesLost() = arrived.count { "lost" in it.path.orEmpty() }

  private fun openConnection() = runBlocking { calls.ask(listOf("open")) {} }

  private fun press() = runBlocking { calls.press("jobs", "lost", "runs") }

  @Test
  fun `a press arrives once on a new connection that breaks`() {
    assertEquals(HubReply.Away, press())
    assertEquals(1, timesLost())
  }

  @Test
  fun `a press arrives once when the hub has two addresses`() {
    address = "localhost"
    press()
    assertEquals(1, timesLost())
  }

  @Test
  fun `a press arrives once on a connection that was used before`() {
    openConnection()
    press()
    assertEquals(1, arrived.first { "lost" in it.path.orEmpty() }.sequenceNumber)
    assertEquals(1, timesLost())
  }

  @Test
  fun `a press after a pause uses a new connection, because the hub may have closed the old one`() {
    breaks = false
    openConnection()
    ShadowSystemClock.advanceBy(Duration.ofSeconds(11))
    assertEquals(HubReply.Given(Unit), press())
    assertEquals(listOf(0, 0), arrived.map { it.sequenceNumber })
  }

  @Test
  fun `what only reads and what has a key arrives again`() {
    openConnection()
    assertEquals(HubReply.Given(Unit), runBlocking { calls.ask(listOf("lost-read")) {} })
    val answer = runBlocking {
      calls.ask(listOf("lost-key"), prepare = { header("Idempotency-Key", "key-0001").post(ByteArray(0).toRequestBody()) }) {}
    }
    assertEquals(HubReply.Given(Unit), answer)
    assertEquals(4, timesLost())
  }

  @Test
  fun `every other way to the hub sends a change once, too`() = runBlocking {
    val api = HubApi(guard, 2_000)
    api.me(hubUrl)
    api.reportPhoneState(hubUrl, "lost", "{}")
    val port = AdbPortCall(guard, 2_000)
    port.report(hubUrl, "phone-1", null)
    port.report(hubUrl, "lost", null)
    val files = FileApi(guard)
    runCatching { files.withdrawOffer(hubUrl, "offer-1") }
    runCatching { files.withdrawOffer(hubUrl, "lost") }
    assertEquals(3, timesLost())
  }

  @Test
  fun `the app sends a change once, with a body and without one`() {
    TsynapseNativePackage().createApplicationLifecycleListeners(context).forEach { it.onCreate(context as Application) }
    val client = OkHttpClientProvider.createClient(context)
    client.send("open") { get() }
    client.send("lost-post") { post("{}".toRequestBody()) }
    client.send("open") { get() }
    client.send("lost-delete") { method("DELETE", null) }
    assertEquals(2, timesLost())
  }

  private fun OkHttpClient.send(path: String, prepare: Request.Builder.() -> Request.Builder) {
    val request = Request.Builder().url("$hubUrl/$path").prepare().build()
    runCatching { newCall(request).execute().close() }
  }
}
