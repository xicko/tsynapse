package expo.modules.tsynapsenative.push

import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.hub.readTimestamp
import expo.modules.tsynapsenative.storage.ServiceSettings
import org.json.JSONObject

internal class LostMessages(
  private val settings: ServiceSettings,
  private val hub: HubLink,
  private val shade: MessageShade,
  private val show: (PushedMessage) -> Unit,
  private val now: () -> Long = System::currentTimeMillis,
) {
  suspend fun bringBack(lastArrivedAt: Long): Boolean {
    val hubUrl = settings.hubUrl ?: return true
    val answer = hub.unreadMessages(hubUrl) ?: return false
    showAll(messagesIn(answer).filterNot { shade.shows(it.key, it.id) || RecentWithdrawals.covers(it) })
    val knownSince = readTimestamp(answer.optString("knownSince"))
    if (knownSince != null && knownSince <= lastArrivedAt) shade.forgetLostMessages() else shade.tellAboutLostMessages()
    return true
  }

  fun giveUp() = shade.tellAboutLostMessages()

  private fun showAll(messages: List<PushedMessage>) {
    val loudest = messages.firstOrNull { !it.isRequest && !it.givesWay }
    messages.asReversed().forEach { show(if (it.isRequest || it === loudest) it else it.copy(channel = Channels.QUIET)) }
  }

  private fun messagesIn(answer: JSONObject): List<PushedMessage> {
    val items = answer.optJSONArray("items") ?: return emptyList()
    return List(items.length()) { items.optJSONObject(it) }.mapNotNull(::read)
  }

  private fun read(item: JSONObject?): PushedMessage? {
    val sentAt = readTimestamp(item?.optString("sentAt").orEmpty()) ?: return null
    val fields = item?.optJSONObject("data") ?: return null
    val message = readDrawn(fields.keys().asSequence().associateWith { fields.optString(it) }, sentAt, onTheWay = 0)
    return message?.copy(happenedAt = message.happenedAt ?: minOf(sentAt, now()))
  }

  private val PushedMessage.isRequest: Boolean
    get() = channel == Channels.APPROVALS
}
