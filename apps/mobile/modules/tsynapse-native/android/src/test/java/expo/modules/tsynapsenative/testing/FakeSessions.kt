package expo.modules.tsynapsenative.testing

import okhttp3.mockwebserver.MockResponse
import org.json.JSONArray
import org.json.JSONObject
import java.util.concurrent.CopyOnWriteArrayList

internal const val SESSION = "0197a000-0000-7000-8000-000000000001"
internal const val OTHER_SESSION = "0197a000-0000-7000-8000-000000000002"
internal const val REQUEST = "0197a000-0000-7000-8000-000000000101"

internal class FakeSessions(private val hub: TestHub) {
  private val events = CopyOnWriteArrayList<JSONObject>()
  private val answered = mutableMapOf<String, String>()
  val requests = CopyOnWriteArrayList<JSONObject>()
  val answers = CopyOnWriteArrayList<String>()
  val gone = CopyOnWriteArrayList<String>()

  @Volatile
  var state = "idle"

  @Volatile
  var title = "Fix the tests"

  @Volatile
  var isArchived = false

  @Volatile
  var isQueued = false

  @Volatile
  var losesReplies = false

  @Volatile
  var disturb: (ReceivedRequest) -> MockResponse? = { null }

  init {
    hub.respond = { request -> disturb(request) ?: answer(request) }
  }

  fun says(kind: String, text: String, detail: String? = null) = apply {
    events += JSONObject()
      .put("sequence", events.size + 1L)
      .put("kind", kind)
      .put("text", text)
      .putOpt("detail", detail)
      .put("changes", JSONArray().put(JSONObject().put("path", "a")))
      .put("at", "2026-01-02T03:04:05Z")
  }

  fun asks(id: String = REQUEST, kind: String = "permission", summary: String = "rm -rf build", of: String = SESSION) {
    state = "waiting"
    requests += JSONObject()
      .put("id", id)
      .put("sessionId", of)
      .put("tool", "Bash")
      .put("summary", summary)
      .put("status", "pending")
      .put("kind", kind)
      .put("expiresAt", "2026-01-02T03:14:05Z")
  }

  fun asked(method: String, end: String): List<ReceivedRequest> =
    hub.requests.filter { it.method == method && it.path.substringBefore('?').endsWith(end) }

  private fun answer(request: ReceivedRequest): MockResponse? {
    val path = request.path.substringBefore('?').removePrefix("/api/v1/").split('/')
    return when (path.first()) {
      "agent-sessions" -> if (path[1] in gone) TestHub.problem(404) else aboutSession(request, path)
      "agent-approvals" -> aboutRequest(request, path)
      else -> null
    }
  }

  private fun aboutSession(request: ReceivedRequest, path: List<String>): MockResponse? = when (path.getOrNull(2)) {
    null -> TestHub.json(session(path[1]).toString())
    "events" -> TestHub.json(JSONObject().put("items", JSONArray(eventsFor(request.path))).toString())
    "seen" -> TestHub.noContent()
    "messages" -> take(request)
    else -> null
  }

  private fun session(id: String) = JSONObject()
    .put("id", id)
    .put("title", title)
    .put("state", state)
    .put("lastSequence", events.size)
    .put("archived", isArchived)

  private fun eventsFor(path: String): List<JSONObject> {
    val query = path.substringAfter('?').split('&')
      .associate { it.substringBefore('=') to it.substringAfter('=').toLong() }
    return events.filter { it.getLong("sequence") > query.getValue("after") }.take(query.getValue("limit").toInt())
  }

  @Synchronized
  private fun take(request: ReceivedRequest): MockResponse {
    val key = request.idempotencyKey ?: return TestHub.problem(422)
    val text = request.json.getString("text")
    val known = answered.putIfAbsent(key, text)
    if (known != null && known != text) return TestHub.problem(409)
    if (known == null) answers += text
    if (losesReplies) return TestHub.silence()
    return TestHub.json(JSONObject().put("queued", isQueued).toString()).setResponseCode(202)
  }

  private fun aboutRequest(request: ReceivedRequest, path: List<String>): MockResponse {
    if (request.method == "GET") return TestHub.json(JSONObject().put("items", JSONArray(requests.toList())).toString())
    val found = requests.find { it.getString("id") == path[1] } ?: return TestHub.problem(409)
    requests -= found
    if (requests.isEmpty()) state = "working"
    return TestHub.json(found.put("status", "denied").toString())
  }
}
