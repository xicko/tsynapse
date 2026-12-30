package expo.modules.tsynapsenative.shelves

import org.json.JSONException
import org.json.JSONObject

internal data class Picture(val id: String, val name: String, val size: Long, val takenAt: Long)

internal enum class Reason(val value: String) {
  NO_ACCESS("no-access"),
  HUB_AWAY("hub-away"),
  HUB_TOO_OLD("hub-too-old"),
  COMPUTER_AWAY("computer-away"),
  COMPUTER_GONE("computer-gone"),
  COMPUTER_TOO_OLD("computer-too-old"),
  COMPUTER_REFUSES("computer-refuses"),
  WIFI("wifi"),
  CHARGER("charger"),
}

internal data class Obstacle(val reason: Reason, val waiting: Int = 0, val detail: String? = null) {
  fun write(): String = JSONObject().put("reason", reason.value).put("waiting", waiting).putOpt("detail", detail).toString()

  fun toMap(): Map<String, Any?> = mapOf("reason" to reason.value, "waiting" to waiting, "detail" to detail)

  companion object {
    fun read(saved: String?): Obstacle? = saved?.readAsObject {
      val reason = getString("reason")
      Reason.entries.find { it.value == reason }?.let { Obstacle(it, getInt("waiting"), optString("detail").ifEmpty { null }) }
    }
  }
}

internal data class Sent(val count: Int, val lastAt: Long?)

internal fun <T> String.readAsObject(parse: JSONObject.() -> T?): T? = try {
  JSONObject(this).parse()
} catch (_: JSONException) {
  null
}
