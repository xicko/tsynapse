package expo.modules.tsynapsenative.mirror

import expo.modules.tsynapsenative.hub.timestamp
import org.json.JSONObject

private const val LONGEST_NAME = 255
internal const val LONGEST_TITLE = 1_000
private const val LONGEST_BODY = 10_000

internal data class MirroredNotification(
  val appId: String,
  val appName: String,
  val title: String,
  val body: String,
  val conversation: String,
  val postedAt: Long,
  val offer: OfferedActions = OfferedActions.none,
  val channelId: String = "",
  val channelName: String = "",
  val category: String = "",
) {
  fun toJson(): String = JSONObject()
    .put("platform", "android")
    .put("appId", appId)
    .put("postedAt", timestamp(postedAt))
    .putText("appName", appName, LONGEST_NAME)
    .putText("title", title, LONGEST_TITLE)
    .putText("body", body, LONGEST_BODY)
    .putText("conversation", conversation, LONGEST_TITLE)
    .putText("channelId", channelId, LONGEST_NAME)
    .putText("channelName", channelName, LONGEST_NAME)
    .putText("category", category, LONGEST_NAME)
    .let(offer::addTo)
    .toString()

  private fun JSONObject.putText(name: String, text: String, limit: Int): JSONObject =
    if (text.isBlank()) this else put(name, text.shortenedTo(limit))
}

internal fun String.shortenedTo(limit: Int): String {
  if (codePointCount(0, length) <= limit) return this
  return substring(0, offsetByCodePoints(0, limit - 1)) + "…"
}
