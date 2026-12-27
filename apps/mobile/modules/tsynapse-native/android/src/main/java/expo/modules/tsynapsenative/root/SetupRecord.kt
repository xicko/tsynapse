package expo.modules.tsynapsenative.root

import org.json.JSONArray
import org.json.JSONException
import org.json.JSONObject

internal enum class SetupStep(val value: String, val deed: RootDeed) {
  ACCESS("access", RootDeed.ACCESS),
  MESSAGES("messages", RootDeed.MESSAGES),
  BATTERY("battery", RootDeed.BATTERY),
  BACKGROUND_DATA("background-data", RootDeed.BACKGROUND_DATA),
  CODES("codes", RootDeed.CODES),
  UPDATES("updates", RootDeed.UPDATES),
  UNUSED("unused", RootDeed.UNUSED),
  TAILSCALE("tailscale", RootDeed.TAILSCALE),
  ;

  companion object {
    fun of(value: String): SetupStep? = entries.find { it.value == value }
  }
}

internal data class SetupRecord(
  val build: String = "",
  val lookedAt: Long = 0,
  val inPlace: Set<SetupStep> = emptySet(),
  val leftAlone: Set<SetupStep> = emptySet(),
  val failed: Map<SetupStep, Long> = emptyMap(),
) {
  fun write(): String = JSONObject()
    .put("build", build)
    .put("lookedAt", lookedAt)
    .put("inPlace", JSONArray(inPlace.map { it.value }))
    .put("leftAlone", JSONArray(leftAlone.map { it.value }))
    .put("failed", JSONObject(failed.mapKeys { it.key.value }))
    .toString()

  companion object {
    fun read(text: String?): SetupRecord {
      val saved = try {
        JSONObject(text ?: return SetupRecord())
      } catch (_: JSONException) {
        return SetupRecord()
      }
      val failed = saved.optJSONObject("failed") ?: JSONObject()
      return SetupRecord(
        build = saved.optString("build"),
        lookedAt = saved.optLong("lookedAt"),
        inPlace = stepsIn(saved.optJSONArray("inPlace")),
        leftAlone = stepsIn(saved.optJSONArray("leftAlone")),
        failed = SetupStep.entries.filter { failed.has(it.value) }.associateWith { failed.optLong(it.value) },
      )
    }

    private fun stepsIn(names: JSONArray?): Set<SetupStep> =
      names?.let { list -> List(list.length()) { list.optString(it) } }.orEmpty().mapNotNull(SetupStep::of).toSet()
  }
}
