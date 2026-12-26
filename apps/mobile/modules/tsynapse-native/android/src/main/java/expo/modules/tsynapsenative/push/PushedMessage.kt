package expo.modules.tsynapsenative.push

import com.google.firebase.messaging.RemoteMessage

private const val LATE_AFTER = 10 * 60 * 1000L

internal data class PushedMessage(
  val key: String,
  val id: String?,
  val title: String?,
  val body: String?,
  val channel: String,
  val givesWay: Boolean = false,
  val happenedAt: Long? = null,
  val period: Pair<Long, Long>? = null,
  val endsIn: Long? = null,
  val messageId: String? = null,
  val sentAt: Long = 0,
  val data: Map<String, String> = emptyMap(),
) {
  val isGoneOnceRead: Boolean
    get() = id != null && "approvalId" !in data
}

internal fun RemoteMessage.timeOnTheWay(now: Long): Long = (now - sentTime).takeIf { sentTime > 0 && it > 0 } ?: 0

internal fun whatIsLeftOf(life: Long, onTheWay: Long): Long = (life - onTheWay).takeIf { it > 0 } ?: life

internal fun readPushed(message: RemoteMessage, now: Long): PushedMessage? {
  val shown = message.notification ?: return readData(message, now)
  return PushedMessage(
    key = shown.tag ?: message.messageId ?: return null,
    id = message.messageId,
    title = shown.title,
    body = shown.body,
    channel = Channels.forMessage(shown.channelId, message.data),
    happenedAt = shown.eventTime,
    messageId = message.messageId,
    sentAt = message.sentTime,
    data = message.data,
  )
}

private fun readData(message: RemoteMessage, now: Long): PushedMessage? {
  val data = message.data
  val key = data["key"] ?: return null
  val onTheWay = message.timeOnTheWay(now)
  val givesWay = data["givesWay"] == "true"
  val since = data["since"]?.toLongOrNull()
  val until = data["until"]?.toLongOrNull()
  return PushedMessage(
    key = key,
    id = data["id"],
    title = data["title"],
    body = data["body"],
    channel = if (givesWay && onTheWay > LATE_AFTER) Channels.QUIET else Channels.forMessage(data["channel"], data),
    givesWay = givesWay,
    happenedAt = data["happenedAt"]?.toLongOrNull(),
    period = if (since != null && until != null) since to until else null,
    endsIn = data["endsIn"]?.toLongOrNull()?.let { whatIsLeftOf(it, onTheWay) },
    messageId = message.messageId,
    sentAt = message.sentTime,
    data = data,
  )
}
