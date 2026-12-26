package expo.modules.tsynapsenative.bubble

import expo.modules.tsynapsenative.hub.text
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.push.PushedMessage
import org.json.JSONArray
import org.json.JSONException
import org.json.JSONObject

private const val APPROVAL = "approvalId"

internal data class Unread(
  val key: String,
  val id: String?,
  val text: String,
  val at: Long,
  val sentAt: Long,
  val endsAt: Long? = null,
  val messageId: String? = null,
  val approvalId: String? = null,
) {
  fun isOver(now: Long): Boolean = endsAt != null && endsAt <= now

  fun asMessage(session: BubbledSession, channel: String) = PushedMessage(
    key = key,
    id = id,
    title = session.title,
    body = text,
    channel = channel,
    messageId = messageId,
    sentAt = sentAt,
    data = dataOf(session.id, approvalId),
  )
}

internal fun unreadOf(message: PushedMessage, now: Long) = Unread(
  key = message.key,
  id = message.id,
  text = message.body.orEmpty(),
  at = message.happenedAt ?: message.sentAt.takeIf { it > 0 } ?: now,
  sentAt = message.sentAt,
  endsAt = message.endsIn?.let { now + it },
  messageId = message.messageId,
  approvalId = message.data[APPROVAL],
)

internal fun writeUnread(messages: List<Unread>): String = JSONArray(
  messages.map {
    JSONObject()
      .put("key", it.key)
      .putOpt("id", it.id)
      .put("text", it.text)
      .put("at", it.at)
      .put("sentAt", it.sentAt)
      .putOpt("endsAt", it.endsAt)
      .putOpt("messageId", it.messageId)
      .putOpt(APPROVAL, it.approvalId)
  },
).toString()

internal fun readUnread(saved: String?): List<Unread> = try {
  val entries = JSONArray(saved ?: "[]")
  List(entries.length()) { index ->
    val entry = entries.getJSONObject(index)
    Unread(
      key = entry.getString("key"),
      id = entry.text("id"),
      text = entry.getString("text"),
      at = entry.getLong("at"),
      sentAt = entry.getLong("sentAt"),
      endsAt = if (entry.has("endsAt")) entry.getLong("endsAt") else null,
      messageId = entry.text("messageId"),
      approvalId = entry.text(APPROVAL),
    )
  }
} catch (failure: JSONException) {
  logFailure("reading what is new in a bubble", failure)
  emptyList()
}
