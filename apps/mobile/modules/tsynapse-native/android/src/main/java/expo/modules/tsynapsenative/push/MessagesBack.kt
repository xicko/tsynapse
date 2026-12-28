package expo.modules.tsynapsenative.push

import expo.modules.tsynapsenative.hub.HubAnswer
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.hub.readTimestamp
import expo.modules.tsynapsenative.hub.text
import expo.modules.tsynapsenative.storage.KeptMessages
import expo.modules.tsynapsenative.storage.ServiceSettings
import kotlinx.coroutines.delay
import kotlinx.coroutines.withTimeoutOrNull
import org.json.JSONObject

private const val PATIENCE = 10_000L
private const val PAUSE = 2_000L
private const val REST_OF_THE_SECOND = 999L

internal class MessagesBack(
  private val settings: ServiceSettings,
  private val hub: HubLink,
  private val kept: KeptMessages,
  private val isShown: (PushedMessage) -> Boolean,
  private val showAgain: (List<PushedMessage>) -> Unit,
  private val takeBack: (Withdrawal) -> Unit = {},
  private val patience: Long = PATIENCE,
  private val now: () -> Long = System::currentTimeMillis,
) {
  suspend fun bringBack() {
    val hubUrl = settings.hubUrl ?: return
    if (kept.all().isEmpty()) return
    withTimeoutOrNull(patience) { askWhatIsOver(hubUrl) }
    val (messages, switchedOff) = kept.all().mapNotNull { it.toShow(now()) }.partition(isShown)
    val first = messages.asReversed().sortedBy { it.givesWay }
    val withoutRoom = first.drop(MOST_SHOWN).toSet()
    kept.forget((withoutRoom + switchedOff).associate { it.key to it.id.orEmpty() })
    showAgain(messages - withoutRoom)
  }

  suspend fun takeAwayWhatIsOver(): Boolean {
    val hubUrl = settings.hubUrl ?: return true
    val keys = kept.all().map { it.key }.toSet()
    return keys.isEmpty() || readWhatIsOver(hubUrl) { moments ->
      moments.filterKeys(keys::contains).forEach { (key, moment) -> takeBack(Withdrawal(listOf(key), moment)) }
    }
  }

  private suspend fun askWhatIsOver(hubUrl: String) {
    while (true) {
      val answer = hub.identify(hubUrl)
      if (answer is HubAnswer.Accepted) {
        readWhatIsOver(hubUrl, kept::forgetSentUntil)
        return
      }
      if (answer is HubAnswer.Refused && answer.isAboutThisDevice) return
      delay(PAUSE)
    }
  }

  private suspend fun readWhatIsOver(hubUrl: String, take: (Map<String, Long>) -> Unit): Boolean {
    val oldest = kept.all().minOfOrNull { it.sentAt } ?: return true
    var cursor: String? = null
    do {
      val page = hub.withdrawnMessages(hubUrl, cursor) ?: return false
      val moments = momentsIn(page)
      take(moments)
      cursor = page.text("nextCursor")
    } while (cursor != null && moments.values.all { it >= oldest })
    return true
  }

  private fun momentsIn(page: JSONObject): Map<String, Long> {
    val items = page.optJSONArray("items") ?: return emptyMap()
    return List(items.length()) { items.getJSONObject(it) }
      .mapNotNull { item -> readTimestamp(item.optString("withdrawnAt"))?.let { item.optString("key") to it + REST_OF_THE_SECOND } }
      .toMap()
  }
}
