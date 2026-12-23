package expo.modules.tsynapsenative.testing

import okhttp3.mockwebserver.Dispatcher
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import okhttp3.mockwebserver.RecordedRequest
import okhttp3.mockwebserver.SocketPolicy
import okio.Buffer
import java.util.concurrent.CopyOnWriteArrayList

internal class FakeProgramHub(var app: ByteArray) : AutoCloseable {
  private val server = MockWebServer()

  @Volatile
  var list: () -> MockResponse = { TestHub.problem(404) }

  @Volatile
  var breaksOffAfter: Int? = null

  @Volatile
  var beforeContent: () -> Unit = {}

  val ranges = CopyOnWriteArrayList<String>()

  val url: String
    get() = server.url("/").toString().removeSuffix("/")

  init {
    server.dispatcher = object : Dispatcher() {
      override fun dispatch(request: RecordedRequest): MockResponse =
        if (request.path == "/api/v1/programs") list() else content(request)
    }
    server.start()
  }

  private fun content(request: RecordedRequest): MockResponse {
    beforeContent()
    val range = request.getHeader("Range").orEmpty()
    ranges += range
    val offset = range.removePrefix("bytes=").removeSuffix("-").toIntOrNull() ?: 0
    val rest = app.copyOfRange(offset, app.size)
    val answer = MockResponse().setBody(Buffer().write(rest))
    if (offset > 0) answer.setResponseCode(206).setHeader("Content-Range", "bytes $offset-${app.size - 1}/${app.size}")
    val shorter = breaksOffAfter?.takeIf { it < rest.size } ?: return answer
    breaksOffAfter = null
    return answer.setBody(Buffer().write(rest, 0, shorter))
      .setHeader("Content-Length", rest.size)
      .setSocketPolicy(SocketPolicy.DISCONNECT_AT_END)
  }

  override fun close() = server.shutdown()
}
