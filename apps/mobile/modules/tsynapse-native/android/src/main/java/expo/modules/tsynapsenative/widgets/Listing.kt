package expo.modules.tsynapsenative.widgets

import expo.modules.tsynapsenative.commands.COMMAND
import expo.modules.tsynapsenative.commands.asksFirst
import expo.modules.tsynapsenative.hub.text
import expo.modules.tsynapsenative.storage.SettingName
import org.json.JSONArray
import org.json.JSONException
import org.json.JSONObject

internal const val ASKS_FIRST = "asksFirst"
internal const val STATUS = "status"
internal const val RAN_AT = "ranAt"
internal const val CHARACTER = "character"
internal const val WAITS = "waits"

internal enum class WidgetSource(
  val kind: String,
  val setting: String,
  val path: String,
  val query: Map<String, String>,
  private val pick: (JSONObject) -> JSONObject?,
) {
  DEVICES(
    kind = "devices",
    setting = SettingName.WIDGET_DEVICES,
    path = "devices",
    query = emptyMap(),
    pick = ::deviceIn,
  ),
  AGENTS(
    kind = "agents",
    setting = SettingName.WIDGET_AGENTS,
    path = "agents-at-work",
    query = emptyMap(),
    pick = ::agentIn,
  ),
  REQUESTS(
    kind = "requests",
    setting = SettingName.WIDGET_REQUESTS,
    path = "agent-approvals",
    query = mapOf("status" to "pending", "limit" to "50"),
    pick = { JSONObject(it, arrayOf("id", "sessionId", "tool", "kind", "createdAt", "expiresAt")) },
  ),
  COMMANDS(
    kind = "commands",
    setting = SettingName.WIDGET_COMMANDS,
    path = "jobs",
    query = mapOf("limit" to "100"),
    pick = ::commandIn,
  ),
  ;

  fun take(answer: JSONObject, takenAt: Long): Listing {
    val items = answer.optJSONArray("items")?.objects() ?: return Listing(takenAt, emptyList(), unknown = true)
    return Listing(takenAt, items.mapNotNull(pick))
  }
}

internal data class Listing(
  val takenAt: Long,
  val items: List<JSONObject>,
  val missed: Boolean = false,
  val unknown: Boolean = false,
) {
  fun toJson(): String = JSONObject()
    .put("takenAt", takenAt)
    .put("missed", missed)
    .put("unknown", unknown)
    .put("items", JSONArray(items))
    .toString()

  companion object {
    fun read(saved: String): Listing? = try {
      val listing = JSONObject(saved)
      Listing(
        takenAt = listing.getLong("takenAt"),
        items = listing.getJSONArray("items").objects(),
        missed = listing.getBoolean("missed"),
        unknown = listing.optBoolean("unknown"),
      )
    } catch (_: JSONException) {
      null
    }
  }
}

private fun deviceIn(device: JSONObject): JSONObject =
  JSONObject(device, arrayOf("id", "displayName", "online", "current", "lastSeenAt", "battery")).apply {
    device.optJSONObject("config")?.optString(CHARACTER)?.takeIf(String::isNotEmpty)?.let { put(CHARACTER, it) }
  }

private fun agentIn(agent: JSONObject): JSONObject =
  JSONObject(agent, arrayOf("sessionId", "title", "computer", "since")).put(WAITS, agent.has("request"))

private fun commandIn(job: JSONObject): JSONObject? {
  if (job.optString("kind") != COMMAND || job.optBoolean("waitsForYes")) return null
  val run = job.optJSONObject("lastRun")
  return JSONObject(job, arrayOf("id", "name"))
    .put(ASKS_FIRST, asksFirst(job))
    .putOpt(STATUS, run?.text("status"))
    .putOpt(RAN_AT, run?.text("startedAt"))
}

private fun JSONArray.objects(): List<JSONObject> = List(length(), ::optJSONObject).filterNotNull()
