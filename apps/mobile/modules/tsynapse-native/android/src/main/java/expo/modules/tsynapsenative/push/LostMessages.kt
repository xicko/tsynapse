package expo.modules.tsynapsenative.push

import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.hub.readTimestamp
import expo.modules.tsynapsenative.storage.RemovalKind
import expo.modules.tsynapsenative.storage.Removals
import expo.modules.tsynapsenative.storage.ServiceSettings
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import org.json.JSONObject
import java.util.concurrent.atomic.AtomicInteger

internal class LostMessages(
  private val settings: ServiceSettings,
  private val hub: HubLink,
  private val shade: MessageShade,
  private val removals: Removals,
  private val show: (PushedMessage) -> Unit,
  private val now: () -> Long = System::currentTimeMillis,
) {
  private val turn = Mutex()
  private val losses = AtomicInteger()

  val areDue: Boolean
    get() = settings.messagesLostSince != null

  fun wereLost() {
    losses.incrementAndGet()
    if (!areDue) settings.messagesLostSince = settings.lastMessageAt ?: 0
  }

  suspend fun bringBack(): Boolean = turn.withLock {
    val hubUrl = settings.hubUrl
    val lastArrivedAt = settings.messagesLostSince
    if (hubUrl == null || lastArrivedAt == null) return@withLock true
    val lossesBefore = losses.get()
    val readBefore = notYetTold()
    val answer = hub.unreadMessages(hubUrl) ?: return@withLock false
    if (settings.hubUrl != hubUrl) return@withLock true
    val read = readBefore + notYetTold()
    showAll(
      messagesIn(answer).filterNot {
        shade.shows(it.key, it.id) || RecentWithdrawals.covers(it) || (it.key to it.id.orEmpty()) in read
      },
    )
    val knownSince = readTimestamp(answer.optString("knownSince"))
    if (knownSince != null && knownSince <= lastArrivedAt) shade.forgetLostMessages() else shade.tellAboutLostMessages()
    val isAll = losses.get() == lossesBefore
    if (isAll) settings.messagesLostSince = null
    isAll
  }

  fun giveUp() {
    if (areDue) shade.tellAboutLostMessages()
  }

  private fun notYetTold() = removals.waiting(RemovalKind.PUSHED)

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
