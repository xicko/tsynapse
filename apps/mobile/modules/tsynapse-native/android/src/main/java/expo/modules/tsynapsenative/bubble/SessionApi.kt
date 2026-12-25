package expo.modules.tsynapsenative.bubble

import android.util.JsonReader
import android.util.JsonToken
import expo.modules.tsynapsenative.hub.TailnetGuard
import expo.modules.tsynapsenative.hub.answerWith
import expo.modules.tsynapsenative.hub.readTimestamp
import okhttp3.HttpUrl
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response
import org.json.JSONException
import org.json.JSONObject
import java.io.IOException
import java.net.Proxy
import java.util.concurrent.TimeUnit

private const val LONGEST_ANSWER = 1024L * 1024
private const val LONGEST_PROBLEM = 64L * 1024
private const val LONGEST_DETAIL = 300
private const val LONGEST_TEXT = 4_000
private const val MOST_REQUESTS = 50

private val jsonType = "application/json".toMediaType()
private val shownKinds = mapOf("message" to LineKind.AGENT, "error" to LineKind.PROBLEM)

internal enum class LineKind { OWNER, HUB, AGENT, PROBLEM }

internal data class SessionLine(val sequence: Long, val kind: LineKind, val text: String)

internal data class SessionNow(
  val title: String,
  val state: String,
  val failure: String?,
  val lastSequence: Long,
  val seenThrough: Long,
  val removedThrough: Long,
  val isArchived: Boolean,
)

internal data class PendingRequest(
  val id: String,
  val kind: String,
  val tool: String,
  val summary: String,
  val endsAt: Long?,
)

internal class SessionApi(
  tailnetGuard: TailnetGuard,
  private val hubUrl: () -> String?,
  readMillis: Long = 10_000,
  sendMillis: Long = 20_000,
) {
  private val reading = OkHttpClient.Builder()
    .callTimeout(readMillis, TimeUnit.MILLISECONDS)
    .followRedirects(false)
    .proxy(Proxy.NO_PROXY)
    .addNetworkInterceptor(tailnetGuard)
    .build()
  private val sending = reading.newBuilder()
    .callTimeout(sendMillis, TimeUnit.MILLISECONDS)
    .readTimeout(sendMillis, TimeUnit.MILLISECONDS)
    .build()

  suspend fun session(sessionId: String): HubReply<SessionNow> =
    ask(reading, listOf("agent-sessions", sessionId)) { readSession(readObject(it)) }

  suspend fun lines(sessionId: String, after: Long, most: Int): HubReply<List<SessionLine>> = ask(
    reading,
    listOf("agent-sessions", sessionId, "events"),
    mapOf("after" to after.toString(), "limit" to most.toString()),
  ) { response -> JsonReader(response.body?.charStream() ?: throw IOException("no events")).use(::readLines) }

  suspend fun requests(sessionId: String): HubReply<List<PendingRequest>> =
    ask(reading, listOf("agent-approvals"), mapOf("status" to "pending", "limit" to MOST_REQUESTS.toString())) {
      val items = readObject(it).getJSONArray("items")
      List(items.length()) { index -> items.getJSONObject(index) }
        .filter { request -> request.getString("sessionId") == sessionId }
        .map(::readRequest)
    }

  suspend fun answer(sessionId: String, text: String, key: String): HubReply<Boolean> =
    ask(sending, listOf("agent-sessions", sessionId, "messages"), prepare = {
      header("Idempotency-Key", key).post(json(JSONObject().put("text", text)))
    }) { readObject(it).optBoolean("queued") }

  suspend fun deny(requestId: String): HubReply<Unit> =
    ask(sending, listOf("agent-approvals", requestId, "decision"), prepare = {
      post(json(JSONObject().put("decision", "deny")))
    }) { }

  suspend fun saw(sessionId: String, sequence: Long): HubReply<Unit> =
    ask(reading, listOf("agent-sessions", sessionId, "seen"), prepare = {
      put(json(JSONObject().put("sequence", sequence)))
    }) { }

  private fun json(body: JSONObject) = body.toString().toRequestBody(jsonType)

  private suspend fun <T> ask(
    client: OkHttpClient,
    path: List<String>,
    query: Map<String, String> = emptyMap(),
    prepare: Request.Builder.() -> Request.Builder = { get() },
    read: (Response) -> T,
  ): HubReply<T> {
    val address = address(path, query) ?: return HubReply.Away
    return try {
      client.newCall(Request.Builder().url(address).prepare().build()).answerWith { response ->
        when {
          response.isSuccessful && (response.code == 204 || typeOf(response) == "application/json") ->
            HubReply.Given(understand(response, read))
          response.code >= 400 && typeOf(response) == "application/problem+json" -> refusal(response)
          else -> HubReply.Away
        }
      }
    } catch (_: IOException) {
      HubReply.Away
    }
  }

  private fun <T> understand(response: Response, read: (Response) -> T): T = try {
    read(response)
  } catch (failure: JSONException) {
    throw IOException("the answer is not from a hub", failure)
  } catch (failure: IllegalStateException) {
    throw IOException("the answer has another shape", failure)
  }

  private fun address(path: List<String>, query: Map<String, String>): HttpUrl? {
    val address = hubUrl()?.toHttpUrlOrNull()?.newBuilder()?.addPathSegments("api/v1") ?: return null
    path.forEach { address.addPathSegment(it) }
    query.forEach { (name, value) -> address.addQueryParameter(name, value) }
    return address.build()
  }

  private fun typeOf(response: Response): String? = response.body?.contentType()?.let { "${it.type}/${it.subtype}" }

  private fun readObject(response: Response) = JSONObject(response.peekBody(LONGEST_ANSWER).string())

  private fun refusal(response: Response): HubReply.Refused {
    val problem = runCatching { JSONObject(response.peekBody(LONGEST_PROBLEM).string()) }.getOrDefault(JSONObject())
    val detail = problem.optString("detail").ifBlank { problem.optString("title") }
    return HubReply.Refused(response.code, detail.take(LONGEST_DETAIL).ifBlank { null })
  }

  private fun readSession(session: JSONObject) = SessionNow(
    title = session.getString("title"),
    state = session.getString("state"),
    failure = session.text("failure"),
    lastSequence = session.getLong("lastSequence"),
    seenThrough = session.optLong("seenThrough"),
    removedThrough = session.optLong("removedThrough"),
    isArchived = session.optBoolean("archived"),
  )

  private fun readRequest(request: JSONObject) = PendingRequest(
    id = request.getString("id"),
    kind = request.text("kind") ?: PERMISSION,
    tool = request.getString("tool"),
    summary = request.getString("summary"),
    endsAt = readTimestamp(request.getString("expiresAt")),
  )

  private fun readLines(events: JsonReader): List<SessionLine> {
    val lines = mutableListOf<SessionLine>()
    events.beginObject()
    while (events.hasNext()) {
      if (events.nextName() != "items") {
        events.skipValue()
        continue
      }
      events.beginArray()
      while (events.hasNext()) readLine(events)?.let(lines::add)
      events.endArray()
    }
    events.endObject()
    return lines
  }

  private fun readLine(event: JsonReader): SessionLine? {
    var sequence = 0L
    val texts = mutableMapOf<String, String>()
    event.beginObject()
    while (event.hasNext()) {
      val name = event.nextName()
      when {
        name == "sequence" -> sequence = event.nextLong()
        name in wantedTexts && event.peek() == JsonToken.STRING -> texts[name] = event.nextString()
        else -> event.skipValue()
      }
    }
    event.endObject()
    val kind = kindOf(texts) ?: return null
    val text = texts["text"].orEmpty()
    return if (text.isBlank()) null else SessionLine(sequence, kind, shorten(text))
  }

  private fun kindOf(texts: Map<String, String>): LineKind? = when (val kind = texts["kind"]) {
    "prompt" -> if (texts["detail"] == "automatic") LineKind.HUB else LineKind.OWNER
    else -> shownKinds[kind]
  }

  companion object {
    const val PERMISSION = "permission"
    const val QUESTION = "question"
    const val PLAN = "plan"
    private val wantedTexts = setOf("kind", "text", "detail")

    fun shorten(text: String): String {
      if (text.length <= LONGEST_TEXT) return text
      val end = if (text[LONGEST_TEXT - 1].isHighSurrogate()) LONGEST_TEXT - 1 else LONGEST_TEXT
      return text.substring(0, end) + "…"
    }
  }
}

internal fun JSONObject.text(name: String): String? = if (has(name) && !isNull(name)) getString(name) else null
