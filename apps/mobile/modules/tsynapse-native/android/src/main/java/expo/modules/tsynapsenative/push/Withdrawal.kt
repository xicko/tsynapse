package expo.modules.tsynapsenative.push

import com.google.firebase.messaging.RemoteMessage

private const val MOST_REMEMBERED = 200

internal data class Withdrawal(val keys: List<String>, val sentAt: Long, val wholeSince: Long = 0) {
  fun covers(messageSentAt: Long) = messageSentAt <= sentAt
}

internal fun readWithdrawal(message: RemoteMessage): Withdrawal? {
  val keys = message.data["withdrawn"] ?: return null
  val wholeSince = message.data["wholeSince"]?.toLongOrNull() ?: 0
  return Withdrawal(keys.split(' ').filter { it.isNotEmpty() }, message.sentTime, wholeSince)
}

internal object RecentWithdrawals {
  private val latest = LinkedHashMap<String, Withdrawal>()

  @Synchronized
  fun remember(withdrawal: Withdrawal) {
    withdrawal.keys.forEach { key ->
      latest.remove(key)
      latest[key] = withdrawal
    }
    while (latest.size > MOST_REMEMBERED) latest.remove(latest.keys.first())
  }

  @Synchronized
  fun covers(message: PushedMessage): Boolean = latest[message.key]?.covers(message.sentAt) ?: false

  @Synchronized
  fun forgetAll() = latest.clear()
}
