package expo.modules.tsynapsenative.push

import expo.modules.tsynapsenative.hub.text
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.storage.KeptMessage
import org.json.JSONException
import org.json.JSONObject

private const val SESSION = "sessionId"

internal fun PushedMessage.toKeep(now: Long) = KeptMessage(
  key = key,
  messageId = id.orEmpty(),
  sentAt = sentAt,
  shownAt = now,
  endsAt = endsIn?.let { now + it },
  sessionId = data[SESSION],
  content = JSONObject()
    .putOpt("title", title)
    .putOpt("body", body)
    .put("channel", channel)
    .put("givesWay", givesWay)
    .putOpt("bundle", bundle)
    .put("happenedAt", happenedAt ?: sentAt.takeIf { it in 1..now } ?: now)
    .putOpt("since", period?.first)
    .putOpt("until", period?.second)
    .putOpt("messageId", messageId)
    .put("data", JSONObject(data))
    .toString(),
)

internal fun KeptMessage.toShow(now: Long): PushedMessage? = try {
  val kept = JSONObject(content)
  val data = kept.getJSONObject("data")
  PushedMessage(
    key = key,
    id = messageId.ifEmpty { null },
    title = kept.text("title"),
    body = kept.text("body"),
    channel = kept.getString("channel"),
    givesWay = kept.getBoolean("givesWay"),
    bundle = kept.text("bundle"),
    happenedAt = kept.getLong("happenedAt"),
    period = if (kept.has("since")) kept.getLong("since") to kept.getLong("until") else null,
    endsIn = endsAt?.let { it - now },
    messageId = kept.text("messageId"),
    sentAt = sentAt,
    data = data.keys().asSequence().associateWith(data::getString),
  )
} catch (failure: JSONException) {
  logFailure("reading a message that was shown before", failure)
  null
}
