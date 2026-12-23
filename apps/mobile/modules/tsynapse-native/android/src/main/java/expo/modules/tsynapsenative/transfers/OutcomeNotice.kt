package expo.modules.tsynapsenative.transfers

import android.content.Context
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.connection.mayNotify
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.push.openAppIntent

private const val TAG = "tsynapse-transfer-outcome"

internal class OutcomeNotice(private val context: Context) {
  private enum class Kind(val id: Int, val several: Int) {
    ARRIVED(1, R.plurals.tsynapse_transfers_arrived),
    STOPPED(2, R.plurals.tsynapse_transfers_stopped),
    PAUSED(3, R.plurals.tsynapse_transfers_paused),
  }

  private val notifications = NotificationManagerCompat.from(context)
  private val untold = mutableMapOf<Kind, MutableSet<String>>()
  private var isInFront = false

  @Synchronized
  fun appIsInFront(inFront: Boolean) {
    isInFront = inFront
    if (!inFront) return
    untold.clear()
    Kind.entries.forEach { notifications.cancel(TAG, it.id) }
  }

  fun tell(ending: Ending) = when (ending.outcome) {
    Outcome.SENT -> tell(Kind.ARRIVED, ending.transfer, arrivalOf(ending.transfer))
    Outcome.DOWNLOADED -> tell(Kind.ARRIVED, ending.transfer, R.string.tsynapse_transfer_downloaded)
    Outcome.TOO_LATE -> tell(Kind.ARRIVED, ending.transfer, R.string.tsynapse_transfer_too_late)
    Outcome.STOPPED -> tell(Kind.STOPPED, ending.transfer, reasonOf(ending.transfer.problem))
  }

  fun tellPaused(transfer: Transfer) = tell(Kind.PAUSED, transfer, R.string.tsynapse_transfer_paused)

  @Synchronized
  fun forgetPaused() {
    untold.remove(Kind.PAUSED)
    notifications.cancel(TAG, Kind.PAUSED.id)
  }

  @Synchronized
  private fun tell(kind: Kind, transfer: Transfer, text: Int) {
    if (isInFront || !mayNotify(context)) return
    val ids = untold.getOrPut(kind) { mutableSetOf() }
    ids += transfer.id
    val title =
      if (ids.size == 1) transfer.name else context.resources.getQuantityString(kind.several, ids.size, ids.size)
    val notice = NotificationCompat.Builder(context, Channels.TRANSFERS)
      .setSmallIcon(R.drawable.tsynapse_notification)
      .setContentTitle(title)
      .setContentText(if (ids.size == 1) context.getString(text) else transfer.name)
      .setContentIntent(openAppIntent(context, TAG, storagePage))
      .setAutoCancel(true)
      .setOnlyAlertOnce(true)
      .setLocalOnly(true)
    if (kind == Kind.PAUSED) {
      val goOn = TransferAction.CONTINUE.intent(context, ids)
      notice.addAction(0, context.getString(R.string.tsynapse_transfer_continue), goOn)
    }
    notifications.notify(TAG, kind.id, notice.build())
  }

  private fun arrivalOf(transfer: Transfer): Int =
    if (transfer.recipient != null && transfer.way == Way.DIRECT) {
      R.string.tsynapse_transfer_arrived
    } else {
      R.string.tsynapse_transfer_sent
    }

  private fun reasonOf(problem: Problem?): Int = when (problem) {
    Problem.HUB_FULL -> R.string.tsynapse_transfer_hub_full
    Problem.PHONE_FULL -> R.string.tsynapse_transfer_phone_full
    Problem.FILE_CHANGED, Problem.ANOTHER_FILE -> R.string.tsynapse_transfer_file_changed
    Problem.DAMAGED, Problem.MISMATCH -> R.string.tsynapse_transfer_damaged
    Problem.GONE -> R.string.tsynapse_transfer_gone
    Problem.UNREADABLE -> R.string.tsynapse_transfer_unreadable
    Problem.APP_STOPPED -> R.string.tsynapse_transfer_paused
    Problem.REFUSED, null -> R.string.tsynapse_transfer_refused
  }
}
