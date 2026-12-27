package expo.modules.tsynapsenative.testing

import expo.modules.tsynapsenative.testing.TestHub.Companion.json
import expo.modules.tsynapsenative.testing.TestHub.Companion.noContent
import expo.modules.tsynapsenative.testing.TestHub.Companion.problem
import okhttp3.mockwebserver.Dispatcher
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import okhttp3.mockwebserver.RecordedRequest
import okhttp3.mockwebserver.SocketPolicy
import okio.Buffer
import org.json.JSONArray
import org.json.JSONObject
import java.io.ByteArrayOutputStream
import java.security.MessageDigest
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.CopyOnWriteArrayList

internal fun hashOf(content: ByteArray): String =
  MessageDigest.getInstance("SHA-256").digest(content).joinToString("") { "%02x".format(it) }

internal class FakeFileHub(private val receiverKey: String? = null) : AutoCloseable {
  class Stored(val id: String, val name: String, val size: Long, val sha256: String?, val group: JSONObject? = null) {
    val received = ByteArrayOutputStream()

    val isComplete: Boolean
      get() = received.size().toLong() == size
  }

  class Made(val id: String, val port: Int) {
    val fetchKey = "fetch-$id-$port"
    val proofKey = "proof-$id-$port"

    @Volatile
    var state = "open"

    @Volatile
    var problem: String? = null
  }

  private val server = MockWebServer()
  private val byKey = ConcurrentHashMap<String, Stored>()

  val uploads = ConcurrentHashMap<String, Stored>()
  val files = ConcurrentHashMap<String, ByteArray>()
  val thumbnails = ConcurrentHashMap<String, ByteArray>()
  val calls = CopyOnWriteArrayList<String>()
  val sizesOfChunks = CopyOnWriteArrayList<Int>()

  val waiting = CopyOnWriteArrayList<JSONObject>()
  val deliveries = CopyOnWriteArrayList<Pair<String, String?>>()
  val offers = ConcurrentHashMap<String, JSONObject>()
  val made = ConcurrentHashMap<String, Made>()

  @Volatile
  var recipientAddress: String? = "127.0.0.1"

  val computers = CopyOnWriteArrayList<JSONObject>()
  val shelves = CopyOnWriteArrayList<JSONObject>()

  @Volatile
  var knowsShelves = true

  @Volatile
  var mostPerChunk = 1_000L

  @Volatile
  var introduces: FakeFileHub? = null

  @Volatile
  var before: (RecordedRequest) -> MockResponse? = { null }

  @Volatile
  var cutsNextBody = false

  @Volatile
  var answersWith = receiverKey

  val url: String
    get() = server.url("/").toString().removeSuffix("/")

  init {
    server.dispatcher = object : Dispatcher() {
      override fun peek(): MockResponse {
        val policy = if (cutsNextBody) SocketPolicy.DISCONNECT_DURING_REQUEST_BODY else SocketPolicy.KEEP_OPEN
        return MockResponse().setSocketPolicy(policy)
      }

      override fun dispatch(request: RecordedRequest): MockResponse {
        cutsNextBody = false
        calls += "${request.method} ${request.path}"
        val answer = before(request) ?: answer(request)
        return answersWith?.let { answer.setHeader("Upload-Receiver", it) } ?: answer
      }
    }
    server.start()
  }

  fun putFor(
    recipientId: String,
    fileId: String,
    name: String,
    mediaType: String,
    content: ByteArray,
    more: JSONObject.() -> Unit = {},
  ) {
    files[fileId] = content
    waiting += JSONObject()
      .put("id", fileId)
      .put("name", name)
      .put("mediaType", mediaType)
      .put("sizeBytes", content.size)
      .put("sha256", hashOf(content))
      .put("recipientId", recipientId)
      .apply(more)
  }

  fun offerFor(
    recipientId: String,
    fileId: String,
    name: String,
    content: ByteArray,
    sender: FakeFileHub,
    senderKey: String = "sender-key",
  ) {
    withdraw(fileId)
    sender.files[fileId] = content
    putFor(recipientId, fileId, name, "video/mp4", content) { put("offer", JSONObject()) }
    files.remove(fileId)
    offers[fileId] = JSONObject().put("url", sender.url).put("fetchKey", senderKey).put("proofKey", sender.receiverKey)
  }

  fun withdraw(fileId: String) {
    offers.remove(fileId)
    waiting.removeIf { it.getString("id") == fileId }
  }

  fun calls(start: String): List<String> = calls.filter { it.startsWith(start) }

  fun content(name: String): ByteArray? = uploads.values.find { it.name == name }?.received?.toByteArray()

  @Synchronized
  fun create(key: String, name: String, size: Long, sha256: String?, group: JSONObject? = null): Stored =
    byKey.getOrPut(key) { Stored("upload-${byKey.size + 1}", name, size, sha256, group).also { uploads[it.id] = it } }

  fun lose(uploadId: String) {
    uploads.remove(uploadId)
    byKey.values.removeAll { it.id == uploadId }
  }

  override fun close() = server.shutdown()

  private fun answer(request: RecordedRequest): MockResponse {
    val path = request.path.orEmpty().substringBefore("?").removePrefix("/api/v1/").split("/")
    return when ("${request.method} ${path[0]}") {
      "GET me" -> json("""{"deviceId":"phone-1","hubId":"hub-1"}""")
      "POST uploads" -> describe(open(request))
      "GET uploads" -> uploads[path[1]]?.let(::describe) ?: problem(404)
      "PATCH uploads" -> uploads[path[1]]?.let { append(it, request) } ?: problem(404)
      "DELETE uploads" -> discard(path[1])
      "GET waiting-files" -> json(JSONObject().put("items", JSONArray(waiting.toList())).toString())
      "POST file-offers" -> if (path.size == 1) offer(request) else made[path[1]]?.let(::describe) ?: problem(404)
      "DELETE file-offers" -> noContent().also { made[path[1]]?.let { if (it.state == "open") it.state = "closed" } }
      "GET file-offers" -> offers[path[1]]?.let { json(JSONObject().put("source", it).toString()) } ?: problem(404)
      "PUT files" -> if (path[2] == "thumbnail") picture(path[1], request) else deliver(path[1], request)
      "GET files" -> files[path[1]]?.let { content(it, request) } ?: problem(404)
      "POST upload-introductions" -> introduce(request)
      "GET nodes" -> json(JSONObject().put("items", JSONArray(computers.toList())).toString())
      else -> problem(404)
    }
  }

  private fun picture(uploadId: String, request: RecordedRequest): MockResponse {
    if (!uploads.containsKey(uploadId)) return problem(404)
    thumbnails[uploadId] = request.body.readByteArray()
    return noContent()
  }

  private fun deliver(fileId: String, request: RecordedRequest): MockResponse {
    val problem = JSONObject(request.body.readUtf8()).optString("problem").ifEmpty { null }
    deliveries += fileId to problem
    if (problem == null) {
      waiting.removeIf { it.getString("id") == fileId }
    } else {
      waiting.find { it.getString("id") == fileId }?.put("deliveryProblem", problem)
    }
    return noContent()
  }

  private fun open(request: RecordedRequest): Stored {
    val body = JSONObject(request.body.readUtf8())
    val key = checkNotNull(request.getHeader("Idempotency-Key"))
    val sha256 = body.optString("sha256").ifBlank { null }
    body.optJSONObject("shelf")?.let(shelves::add)
    return create(key, body.getString("name"), body.getLong("sizeBytes"), sha256, body.optJSONObject("group"))
  }

  @Synchronized
  private fun offer(request: RecordedRequest): MockResponse {
    val id = "offer-${checkNotNull(request.getHeader("Idempotency-Key"))}"
    val port = JSONObject(request.body.readUtf8()).getInt("port")
    val known = made[id]?.takeIf { it.state == "taken" || (it.state == "open" && it.port == port) }
    return describe(known ?: Made(id, port).also { made[id] = it })
  }

  private fun describe(offer: Made): MockResponse {
    val answer = JSONObject().put("id", offer.id).put("state", offer.state).putOpt("problem", offer.problem)
    if (offer.state == "open") {
      answer.put("fetchKey", offer.fetchKey).put("proofKey", offer.proofKey).putOpt("recipientAddress", recipientAddress)
    }
    return json(answer.toString())
  }

  private fun introduce(request: RecordedRequest): MockResponse {
    val computer = introduces ?: return problem(503)
    val upload = computer.open(request)
    return json(
      JSONObject()
        .put("computerUrl", computer.url)
        .put("uploadId", upload.id)
        .put("senderKey", "sender-key")
        .put("receiverKey", computer.receiverKey)
        .put("expiresAt", "2026-01-02T03:04:05Z")
        .put("shelved", computer.knowsShelves)
        .toString(),
    )
  }

  @Synchronized
  private fun append(upload: Stored, request: RecordedRequest): MockResponse {
    if (request.getHeader("Upload-Offset") != upload.received.size().toString()) return problem(409).at(upload)
    val piece = request.body.readByteArray()
    sizesOfChunks += piece.size
    upload.received.write(piece)
    val isWrong = upload.isComplete && upload.sha256 != null && hashOf(upload.received.toByteArray()) != upload.sha256
    if (isWrong) lose(upload.id)
    return if (isWrong) problem(422) else noContent().at(upload)
  }

  private fun discard(uploadId: String): MockResponse {
    val upload = uploads[uploadId] ?: return problem(404)
    if (upload.isComplete) return problem(409)
    lose(uploadId)
    return noContent()
  }

  private fun MockResponse.at(upload: Stored) = setHeader("Upload-Offset", upload.received.size())

  private fun describe(upload: Stored) = json(
    JSONObject()
      .put("id", upload.id)
      .put("receivedBytes", upload.received.size())
      .put("maxChunkBytes", mostPerChunk)
      .put("expiresAt", "2026-01-02T03:04:05Z")
      .toString(),
  )

  private fun content(file: ByteArray, request: RecordedRequest): MockResponse {
    val offset = request.getHeader("Range")?.removePrefix("bytes=")?.removeSuffix("-")?.toInt() ?: 0
    val answer = MockResponse().setBody(Buffer().write(file, offset, file.size - offset))
    if (offset == 0) return answer
    return answer.setResponseCode(206).setHeader("Content-Range", "bytes $offset-${file.size - 1}/${file.size}")
  }
}
