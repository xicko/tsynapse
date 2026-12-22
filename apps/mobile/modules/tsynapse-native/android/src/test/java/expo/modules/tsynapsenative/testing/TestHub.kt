package expo.modules.tsynapsenative.testing

import okhttp3.mockwebserver.Dispatcher
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import okhttp3.mockwebserver.RecordedRequest
import okhttp3.mockwebserver.SocketPolicy
import org.json.JSONObject
import java.util.concurrent.CopyOnWriteArrayList

data class ReceivedRequest(val method: String, val path: String, val body: String) {
  val json: JSONObject
    get() = JSONObject(body)
}

class TestHub : AutoCloseable {
  private val server = MockWebServer()

  @Volatile
  var deviceId = "phone-1"

  @Volatile
  var respond: (ReceivedRequest) -> MockResponse? = { null }

  val requests = CopyOnWriteArrayList<ReceivedRequest>()

  val url: String
    get() = server.url("/").toString().removeSuffix("/")

  val mirrored: List<ReceivedRequest>
    get() = requests.filter { it.path.endsWith("/notifications") }

  init {
    server.dispatcher = object : Dispatcher() {
      override fun dispatch(request: RecordedRequest): MockResponse {
        val received = ReceivedRequest(request.method.orEmpty(), request.path.orEmpty(), request.body.readUtf8())
        requests += received
        return respond(received) ?: answer(received)
      }
    }
    server.start()
  }

  private fun answer(request: ReceivedRequest): MockResponse {
    if (request.path == "/api/v1/me") return json("""{"login":"me@example.com","deviceId":"$deviceId"}""")
    if (!request.path.startsWith("/api/v1/devices/$deviceId/")) return problem(403)
    return if (request.path.endsWith("/notifications")) json("""{"outcome":"stored"}""") else noContent()
  }

  override fun close() = server.shutdown()

  companion object {
    fun json(body: String): MockResponse =
      MockResponse().setHeader("Content-Type", "application/json").setBody(body)

    fun noContent(): MockResponse = MockResponse().setResponseCode(204)

    fun problem(status: Int): MockResponse = MockResponse()
      .setResponseCode(status)
      .setHeader("Content-Type", "application/problem+json")
      .setBody("""{"status":$status}""")

    fun silence(): MockResponse = MockResponse().setSocketPolicy(SocketPolicy.NO_RESPONSE)
  }
}
