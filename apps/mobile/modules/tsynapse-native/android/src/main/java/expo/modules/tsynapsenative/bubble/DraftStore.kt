package expo.modules.tsynapsenative.bubble

import expo.modules.tsynapsenative.hub.text
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.storage.ServiceSettings
import expo.modules.tsynapsenative.storage.SettingName
import org.json.JSONException
import org.json.JSONObject

private const val MOST_DRAFTS = 20

internal data class Draft(val text: String, val key: String?, val at: Long)

internal data class Drafts(val hubUrl: String?, val byPlace: Map<String, Draft>)

internal class DraftStore(private val settings: ServiceSettings) {
  fun read() = Drafts(settings.hubUrl, saved())

  fun write(drafts: Drafts) {
    val hubUrl = drafts.hubUrl ?: return
    val entries = JSONObject()
    drafts.byPlace.entries.sortedByDescending { it.value.at }.take(MOST_DRAFTS).forEach { (place, draft) ->
      entries.put(place, JSONObject().put("text", draft.text).putOpt("key", draft.key).put("at", draft.at))
    }
    settings.rememberListing(hubUrl, SettingName.BUBBLE_ANSWERS, entries.toString())
  }

  private fun saved(): Map<String, Draft> = try {
    val saved = JSONObject(settings.listing(SettingName.BUBBLE_ANSWERS) ?: "{}")
    saved.keys().asSequence().associateWith { place ->
      val entry = saved.getJSONObject(place)
      Draft(entry.getString("text"), entry.text("key"), entry.getLong("at"))
    }
  } catch (failure: JSONException) {
    logFailure("reading the answers that are not sent", failure)
    emptyMap()
  }
}
