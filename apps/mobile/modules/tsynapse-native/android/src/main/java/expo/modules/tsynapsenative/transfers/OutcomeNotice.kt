package expo.modules.tsynapsenative.transfers

import android.app.PendingIntent
import android.content.Context
import android.content.Intent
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
    RECEIVED(4, R.plurals.tsynapse_files_received),
  }

  private val notifications = NotificationManagerCompat.from(context)
  private val untold = mutableMapOf<Kind, MutableMap<String, Transfer>>()
  private var isInFront = false

  @Synchronized
  fun appIsInFront(inFront: Boolean) {
    isInFront = inFront
    if (!inFront) return
    untold.clear()
    Kind.entries.filterNot(::cameByItself).forEach { notifications.cancel(TAG, it.id) }
  }

  fun tell(ending: Ending) = when (ending.outcome) {
    Outcome.SENT -> tell(Kind.ARRIVED, ending.transfer, context.getString(arrivalOf(ending.transfer)))
    Outcome.DOWNLOADED -> tell(Kind.RECEIVED, ending.transfer, placeOf(ending.transfer))
    Outcome.TOO_LATE -> tell(Kind.ARRIVED, ending.transfer, context.getString(R.string.tsynapse_transfer_too_late))
    Outcome.STOPPED -> tell(Kind.STOPPED, ending.transfer, context.getString(reasonOf(ending.transfer.problem)))
    Outcome.DROPPED -> Unit
  }

  fun tellPaused(transfer: Transfer) =
    tell(Kind.PAUSED, transfer, context.getString(R.string.tsynapse_transfer_paused))

  @Synchronized
  fun forgetPaused() {
    untold.remove(Kind.PAUSED)
    notifications.cancel(TAG, Kind.PAUSED.id)
  }

  @Synchronized
  private fun tell(kind: Kind, transfer: Transfer, text: String) {
    if (isInFront || !mayNotify(context)) return
    val told = untold.getOrPut(kind) { mutableMapOf() }
    told[transfer.id] = transfer
    val title =
      if (told.size == 1) transfer.name else context.resources.getQuantityString(kind.several, told.size, told.size)
    val notice = NotificationCompat.Builder(context, channelOf(kind, told.values))
      .setSmallIcon(R.drawable.tsynapse_notification)
      .setContentTitle(title)
      .setContentText(if (told.size == 1) text else transfer.name)
      .setContentIntent(openAppIntent(context, TAG, storagePage))
      .setAutoCancel(true)
      .setOnlyAlertOnce(true)
      .setLocalOnly(true)
    if (kind == Kind.PAUSED) {
      val goOn = TransferAction.CONTINUE.intent(context, told.keys)
      notice.addAction(0, context.getString(R.string.tsynapse_transfer_continue), goOn)
    }
    if (kind == Kind.RECEIVED) told.values.mapNotNull { it.savedFile }.let { addActions(notice, it) }
    notifications.notify(TAG, kind.id, notice.build())
  }

  private fun cameByItself(kind: Kind): Boolean = kind == Kind.RECEIVED && notifications.activeNotifications.any {
    it.tag == TAG && it.id == kind.id && NotificationCompat.getChannelId(it.notification) == Channels.FILES
  }

  private fun channelOf(kind: Kind, told: Collection<Transfer>): String =
    if (kind == Kind.RECEIVED && told.any { it.isForThisPhone }) Channels.FILES else Channels.TRANSFERS

  private fun placeOf(transfer: Transfer): String {
    val saved = transfer.savedFile ?: return context.getString(R.string.tsynapse_transfer_downloaded)
    return context.getString(R.string.tsynapse_file_saved_in, PhoneFolders.nameOf(saved.uri))
  }

  private fun addActions(notice: NotificationCompat.Builder, saved: List<SavedFile>) {
    if (saved.isEmpty()) return
    saved.singleOrNull()?.let {
      notice.addAction(0, context.getString(R.string.tsynapse_file_open), start(1, openIntent(it)))
    }
    notice.addAction(0, context.getString(R.string.tsynapse_file_share), start(2, shareIntent(saved)))
  }

  private fun start(request: Int, intent: Intent): PendingIntent {
    val flags = PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
    return PendingIntent.getActivity(context, "$TAG $request".hashCode(), intent, flags)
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
