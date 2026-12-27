package expo.modules.tsynapsenative.widgets

import expo.modules.tsynapsenative.storage.SettingName
import org.json.JSONArray
import org.json.JSONException
import org.json.JSONObject

internal const val CHARACTER = "character"

internal enum class Source(
  val kind: String,
  val setting: String,
  val path: String,
  val query: Map<String, String>,
  private val fields: Array<String>,
) {
  DEVICES(
    kind = "devices",
    setting = SettingName.WIDGET_DEVICES,
    path = "devices",
    query = emptyMap(),
    fields = arrayOf("id", "displayName", "online", "current", "lastSeenAt", "battery"),
  ),
  REQUESTS(
    kind = "requests",
    setting = SettingName.WIDGET_REQUESTS,
    path = "agent-approvals",
    query = mapOf("status" to "pending", "limit" to "50"),
    fields = arrayOf("id", "sessionId", "tool", "kind", "createdAt", "expiresAt"),
  ),
  ;

  private fun keep(item: JSONObject): JSONObject = JSONObject(item, fields).apply {
    item.optJSONObject("config")?.optString(CHARACTER)?.takeIf(String::isNotEmpty)?.let { put(CHARACTER, it) }
  }

  fun take(answer: JSONObject, takenAt: Long): Listing? {
    val items = answer.optJSONArray("items")?.objects() ?: return null
    return Listing(takenAt, items.map(::keep))
  }
}

internal data class Listing(val takenAt: Long, val items: List<JSONObject>, val missed: Boolean = false) {
  fun toJson(): String =
    JSONObject().put("takenAt", takenAt).put("missed", missed).put("items", JSONArray(items)).toString()

  companion object {
    fun read(saved: String): Listing? = try {
      val listing = JSONObject(saved)
      Listing(listing.getLong("takenAt"), listing.getJSONArray("items").objects(), listing.getBoolean("missed"))
    } catch (_: JSONException) {
      null
    }
  }
}

private fun JSONArray.objects(): List<JSONObject> = List(length(), ::optJSONObject).filterNotNull()
