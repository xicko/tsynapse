package expo.modules.tsynapsenative.push

import android.content.Context
import android.database.sqlite.SQLiteException
import expo.modules.tsynapsenative.bubble.Bubbles
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.ring.RingWay
import expo.modules.tsynapsenative.ring.ringing
import expo.modules.tsynapsenative.storage.KeptMessages
import expo.modules.tsynapsenative.storage.ServiceSettings

internal class ArrivingMessages(
  private val context: Context,
  private val kept: KeptMessages,
  private val shade: MessageShade,
  private val bubbles: Bubbles,
  private val receipts: Receipts,
  private val wasRead: (ReadMessage) -> Unit,
  private val endsAnOutage: () -> Boolean,
  private val blink: (key: String) -> Unit,
  private val settings: ServiceSettings,
  private val askWhatIsOver: () -> Unit,
) {
  fun show(message: PushedMessage) {
    if (message.saysThatTheHubIsBack && !endsAnOutage()) return
    val isOnPage = bubbles.isOnPage(message) || OnScreen.shows(message)
    if (isOnPage) message.asRead()?.let(wasRead)
    if (isOnPage || showInShade(message)) receipts.arrived(message)
    if (message.ringing == RingWay.LIGHT) blink(message.key)
  }

  fun showAgain(messages: List<PushedMessage>) =
    bubbles.showAgain(messages).forEach { shade.show(it, again = true) }

  fun takeBack(withdrawal: Withdrawal) {
    takeAway(withdrawal)
    val isAll = withdrawal.wholeSince <= settings.tookBackAt
    settings.tookBackAt = maxOf(settings.tookBackAt, withdrawal.sentAt)
    if (!isAll) askWhatIsOver()
  }

  fun takeAway(withdrawal: Withdrawal) {
    shade.takeBack(withdrawal)
    bubbles.takeBack(withdrawal)
    kept.forgetSentUntil(withdrawal.keys.associateWith { withdrawal.sentAt })
  }

  private fun showInShade(message: PushedMessage): Boolean {
    if (message.ringing == null && Channels.isShown(context, message.channel)) keep(message)
    val isShown = bubbles.show(message) || shade.show(message)
    if (!isShown) kept.forget(message.key, message.id.orEmpty())
    return isShown
  }

  private fun keep(message: PushedMessage) {
    try {
      kept.keep(message.toKeep(System.currentTimeMillis()))
    } catch (failure: SQLiteException) {
      logFailure("keeping a message for after a restart", failure)
    }
  }
}
