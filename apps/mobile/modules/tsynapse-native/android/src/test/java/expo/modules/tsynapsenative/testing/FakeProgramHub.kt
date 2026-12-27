package expo.modules.tsynapsenative.testing

import okhttp3.mockwebserver.Dispatcher
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import okhttp3.mockwebserver.RecordedRequest
import okhttp3.mockwebserver.SocketPolicy
import okio.Buffer
import okio.GzipSink
import okio.buffer
import org.json.JSONObject
import java.util.concurrent.CopyOnWriteArrayList

internal class FakeProgramHub(var app: ByteArray) : AutoCloseable {
  private val server = MockWebServer()

  @Volatile
  var list: () -> MockResponse = { TestHub.problem(404) }

  @Volatile
  var breaksOffAfter: Int? = null

  @Volatile
  var isPacked = false

  @Volatile
  var beforeContent: () -> Unit = {}

  @Volatile
  var turn: () -> MockResponse = { TestHub.problem(404) }

  val runs = CopyOnWriteArrayList<JSONObject>()

  val ranges = CopyOnWriteArrayList<String>()

  val url: String
    get() = server.url("/").toString().removeSuffix("/")

  init {
    server.dispatcher = object : Dispatcher() {
      override fun dispatch(request: RecordedRequest): MockResponse = when (request.path) {
        "/api/v1/programs" -> list()
        "/api/v1/me" -> TestHub.json("""{"deviceId":"phone-1","hubId":"hub-1"}""")
        "/api/v1/devices/phone-1/app-run" -> turnFor(request)
        else -> content(request)
      }
    }
    server.start()
  }

  private fun turnFor(request: RecordedRequest): MockResponse {
    runs += JSONObject(request.body.readUtf8())
    return turn()
  }

  private fun content(request: RecordedRequest): MockResponse {
    beforeContent()
    val range = request.getHeader("Range").orEmpty()
    ranges += range
    val offset = range.removePrefix("bytes=").removeSuffix("-").toIntOrNull() ?: 0
    val answer = MockResponse()
    val travelsPacked = isPacked && request.getHeader("Accept-Encoding") == "gzip"
    val rest = if (travelsPacked) packed() else app.copyOfRange(offset, app.size)
    answer.setBody(Buffer().write(rest))
    if (travelsPacked) answer.setHeader("Content-Encoding", "gzip")
    if (offset > 0) answer.setResponseCode(206).setHeader("Content-Range", "bytes $offset-${app.size - 1}/${app.size}")
    val shorter = breaksOffAfter?.takeIf { it < rest.size } ?: return answer
    breaksOffAfter = null
    return answer.setBody(Buffer().write(rest, 0, shorter))
      .setHeader("Content-Length", rest.size)
      .setSocketPolicy(SocketPolicy.DISCONNECT_AT_END)
  }

  fun packed(): ByteArray = Buffer().also { packed -> GzipSink(packed).buffer().use { it.write(app) } }.readByteArray()

  override fun close() = server.shutdown()
}
