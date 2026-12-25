package expo.modules.tsynapsenative.bubble

import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.storage.ServiceSettings
import expo.modules.tsynapsenative.storage.SettingName
import org.json.JSONArray
import org.json.JSONException
import org.json.JSONObject

internal const val MOST_BUBBLES = 4

internal data class BubbledSession(val id: String, val title: String, val usedAt: Long)

internal class BubbleStore(private val settings: ServiceSettings) {
  val sessions: List<BubbledSession>
    get() = try {
      val saved = JSONArray(settings.listing(SettingName.BUBBLES) ?: "[]")
      List(saved.length()) { index ->
        val entry = saved.getJSONObject(index)
        BubbledSession(entry.getString("id"), entry.getString("title"), entry.getLong("usedAt"))
      }
    } catch (failure: JSONException) {
      logFailure("reading which sessions are bubbles", failure)
      emptyList()
    }

  fun find(sessionId: String): BubbledSession? = sessions.find { it.id == sessionId }

  fun put(session: BubbledSession): List<BubbledSession> {
    val newestFirst = (sessions.filter { it.id != session.id } + session).sortedByDescending { it.usedAt }
    write(newestFirst.take(MOST_BUBBLES))
    return newestFirst.drop(MOST_BUBBLES)
  }

  fun remove(sessionId: String) = write(sessions.filter { it.id != sessionId })

  private fun write(kept: List<BubbledSession>) {
    val hubUrl = settings.hubUrl ?: return
    val entries = kept.map { JSONObject().put("id", it.id).put("title", it.title).put("usedAt", it.usedAt) }
    settings.rememberListing(hubUrl, SettingName.BUBBLES, JSONArray(entries).toString())
  }
}
