package expo.modules.tsynapsenative.bubble

import android.util.JsonReader
import android.util.JsonToken
import expo.modules.tsynapsenative.hub.HubCalls
import expo.modules.tsynapsenative.hub.HubReply
import expo.modules.tsynapsenative.hub.TailnetGuard
import expo.modules.tsynapsenative.hub.bodyOf
import expo.modules.tsynapsenative.hub.readObject
import expo.modules.tsynapsenative.hub.readTimestamp
import expo.modules.tsynapsenative.hub.text
import org.json.JSONObject
import java.io.IOException

private const val LONGEST_TEXT = 4_000
private const val MOST_REQUESTS = 50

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
  hubUrl: () -> String?,
  readMillis: Long = 10_000,
  sendMillis: Long = 20_000,
) {
  private val reading = HubCalls(tailnetGuard, hubUrl, readMillis)
  private val sending = reading.within(sendMillis)

  suspend fun session(sessionId: String): HubReply<SessionNow> =
    reading.ask(listOf("agent-sessions", sessionId)) { readSession(readObject(it)) }

  suspend fun lines(sessionId: String, after: Long, most: Int): HubReply<List<SessionLine>> = reading.ask(
    listOf("agent-sessions", sessionId, "events"),
    mapOf("after" to after.toString(), "limit" to most.toString()),
  ) { response -> JsonReader(response.body?.charStream() ?: throw IOException("no events")).use(::readLines) }

  suspend fun requests(sessionId: String): HubReply<List<PendingRequest>> =
    reading.ask(listOf("agent-approvals"), mapOf("status" to "pending", "limit" to MOST_REQUESTS.toString())) {
      val items = readObject(it).getJSONArray("items")
      List(items.length()) { index -> items.getJSONObject(index) }
        .filter { request -> request.getString("sessionId") == sessionId }
        .map(::readRequest)
    }

  suspend fun answer(sessionId: String, text: String, key: String): HubReply<Boolean> =
    sending.ask(listOf("agent-sessions", sessionId, "messages"), prepare = {
      header("Idempotency-Key", key).post(bodyOf(JSONObject().put("text", text)))
    }) { readObject(it).optBoolean("queued") }

  suspend fun deny(requestId: String): HubReply<Unit> =
    sending.ask(listOf("agent-approvals", requestId, "decision"), prepare = {
      post(bodyOf(JSONObject().put("decision", "deny")))
    }) { }

  suspend fun saw(sessionId: String, sequence: Long): HubReply<Unit> =
    reading.ask(listOf("agent-sessions", sessionId, "seen"), prepare = {
      put(bodyOf(JSONObject().put("sequence", sequence)))
    }) { }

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
