package expo.modules.tsynapsenative.onlookers

import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.hub.readTimestamp
import expo.modules.tsynapsenative.storage.ServiceSettings
import kotlinx.coroutines.delay
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeoutOrNull
import org.json.JSONObject

private const val TIME_FOR_ALL = 18_000L
private const val BETWEEN_TRIES = 3_000L
private const val TRIES = 3

internal data class Onlooker(val name: String?, val onlyWatches: Boolean, val since: Long?)

internal class Onlookers(
  private val settings: ServiceSettings,
  private val hub: HubLink,
  private val notice: OnlookersNotice,
) {
  fun lookNow() = runBlocking {
    withTimeoutOrNull(TIME_FOR_ALL) { askUntilTheHubAnswers() }
    Unit
  }

  private suspend fun askUntilTheHubAnswers() {
    repeat(TRIES) { tried ->
      if (tried > 0) delay(BETWEEN_TRIES)
      val hubUrl = settings.hubUrl ?: return
      val device = hub.thisDevice(hubUrl)
      if (device != null) return notice.show(readOnlookers(device))
    }
  }
}

internal fun readOnlookers(device: JSONObject): List<Onlooker> {
  val listed = device.optJSONArray("controlledBy") ?: return emptyList()
  return List(listed.length()) { listed.getJSONObject(it) }.map {
    Onlooker(
      name = it.optString("name").ifEmpty { null },
      onlyWatches = it.optBoolean("onlyWatches"),
      since = readTimestamp(it.optString("since")),
    )
  }
}
