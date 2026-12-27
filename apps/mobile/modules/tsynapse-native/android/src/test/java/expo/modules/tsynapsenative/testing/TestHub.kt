package expo.modules.tsynapsenative.testing

import okhttp3.mockwebserver.Dispatcher
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import okhttp3.mockwebserver.RecordedRequest
import okhttp3.mockwebserver.SocketPolicy
import okio.GzipSource
import okio.buffer
import org.json.JSONObject
import java.util.concurrent.CopyOnWriteArrayList

data class ReceivedRequest(
  val method: String,
  val path: String,
  val body: String,
  val idempotencyKey: String? = null,
  val language: String? = null,
) {
  val json: JSONObject
    get() = JSONObject(body)

  val isBatch: Boolean
    get() = path.endsWith("/notifications/batch")

  val notifications: List<JSONObject>
    get() = when {
      isBatch -> json.getJSONArray("items").let { items -> List(items.length()) { items.getJSONObject(it) } }
      path.endsWith("/notifications") -> listOf(json)
      else -> emptyList()
    }
}

class TestHub : AutoCloseable {
  private val server = MockWebServer()
  private val lastSequences = mutableMapOf<String, Long>()

  @Volatile
  var deviceId = "phone-1"

  @Volatile
  var hubId: String? = "hub-1"

  @Volatile
  var takesBatches = true

  @Volatile
  var respond: (ReceivedRequest) -> MockResponse? = { null }

  val requests = CopyOnWriteArrayList<ReceivedRequest>()

  val stored = CopyOnWriteArrayList<JSONObject>()

  val url: String
    get() = server.url("/").toString().removeSuffix("/")

  val mirrored: List<ReceivedRequest>
    get() = requests.filter { it.notifications.isNotEmpty() }

  val batchSizes: List<Int>
    get() = requests.filter { it.isBatch }.map { it.notifications.size }

  init {
    server.dispatcher = object : Dispatcher() {
      override fun dispatch(request: RecordedRequest): MockResponse {
        val isZipped = request.getHeader("Content-Encoding") == "gzip"
        val body = if (isZipped) GzipSource(request.body).buffer().readUtf8() else request.body.readUtf8()
        val received = ReceivedRequest(
          request.method.orEmpty(),
          request.path.orEmpty(),
          body,
          request.getHeader("Idempotency-Key"),
          request.getHeader("Accept-Language"),
        )
        requests += received
        return respond(received) ?: answer(received)
      }
    }
    server.start()
  }

  fun storedText(field: String): List<String> = stored.map { it.optString(field) }

  @Synchronized
  fun store(batch: ReceivedRequest): MockResponse {
    val queue = batch.json.getString("queueId")
    for (item in batch.notifications) {
      if (item.getLong("sequence") <= lastSequences.getOrDefault(queue, 0)) continue
      stored += item
      lastSequences[queue] = item.getLong("sequence")
    }
    return json("""{"lastSequence":${lastSequences.getOrDefault(queue, 0)},"results":[]}""")
  }

  private fun answer(request: ReceivedRequest): MockResponse = when {
    request.path == "/api/v1/me" -> json(JSONObject().put("deviceId", deviceId).putOpt("hubId", hubId).toString())

    !request.path.startsWith("/api/v1/devices/$deviceId/") -> problem(403)

    request.isBatch -> if (takesBatches) store(request) else problem(404)

    request.path.endsWith("/notifications") -> {
      stored += request.json
      json("""{"outcome":"stored"}""")
    }

    else -> noContent()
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
