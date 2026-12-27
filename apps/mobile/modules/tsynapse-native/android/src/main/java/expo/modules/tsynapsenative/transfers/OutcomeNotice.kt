package expo.modules.tsynapsenative.transfers

import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.look.noticeOn
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.push.mayNotify
import expo.modules.tsynapsenative.push.openAppIntent
import expo.modules.tsynapsenative.push.postNotice

private const val TAG = "tsynapse-transfer-outcome"

private const val MOST_SHARED = 50

private class News(
  val key: String,
  val name: String,
  val count: Int,
  val text: String,
  val saved: List<SavedFile> = emptyList(),
  val cameByItself: Boolean = false,
)

internal class OutcomeNotice(private val context: Context) {
  private enum class Kind(val id: Int, val several: Int) {
    ARRIVED(1, R.plurals.tsynapse_transfers_arrived),
    STOPPED(2, R.plurals.tsynapse_transfers_stopped),
    PAUSED(3, R.plurals.tsynapse_transfers_paused),
    RECEIVED(4, R.plurals.tsynapse_files_received),
  }

  private val notifications = NotificationManagerCompat.from(context)
  private val untold = mutableMapOf<Kind, MutableMap<String, News>>()
  private var isInFront = false

  @Synchronized
  fun appIsInFront(inFront: Boolean) {
    isInFront = inFront
    if (!inFront) return
    untold.clear()
    Kind.entries.filterNot(::cameByItself).forEach { notifications.cancel(TAG, it.id) }
  }

  fun tell(ending: Ending) {
    val transfer = ending.transfer
    when (ending.outcome) {
      Outcome.SENT -> tell(Kind.ARRIVED, newsOf(transfer, context.getString(arrivalOf(transfer))))
      Outcome.DOWNLOADED -> tell(Kind.RECEIVED, newsOf(transfer, placeOf(transfer)))
      Outcome.TOO_LATE -> tell(Kind.ARRIVED, newsOf(transfer, context.getString(R.string.tsynapse_transfer_too_late)))
      Outcome.STOPPED -> tell(Kind.STOPPED, newsOf(transfer, context.getString(reasonOf(transfer.problem))))
      Outcome.DROPPED -> Unit
    }
  }

  fun tell(state: GroupState) {
    val first = state.members.firstOrNull() ?: return
    val files = filesOf(state)
    val stopped = state.stopped.firstOrNull()
    val (kind, text) = when {
      stopped != null ->
        Kind.STOPPED to
          context.getString(R.string.tsynapse_group_stopped, files, context.getString(reasonOf(stopped.problem)))

      first.isUpload -> Kind.ARRIVED to context.getString(arrivalOfAll(state.members), files)

      else -> Kind.RECEIVED to placeOf(state, files)
    }
    val saved = state.finished.mapNotNull { it.savedFile }
    tell(kind, News(first.entryKey, state.group.name, state.arrived, text, saved, state.isForThisPhone))
  }

  fun tellPaused(transfers: List<Transfer>) {
    val text = context.getString(R.string.tsynapse_transfer_paused)
    val paused = transfers.groupBy { it.entryKey }.map { (key, together) ->
      News(key, together.first().let { it.group?.name ?: it.name }, together.size, text)
    }
    if (paused.isNotEmpty()) tell(Kind.PAUSED, *paused.toTypedArray())
  }

  @Synchronized
  fun forgetPaused() {
    untold.remove(Kind.PAUSED)
    notifications.cancel(TAG, Kind.PAUSED.id)
  }

  @Synchronized
  private fun tell(kind: Kind, vararg news: News) {
    if (isInFront || !mayNotify(context)) return
    val told = untold.getOrPut(kind) { mutableMapOf() }
    news.associateByTo(told) { it.key }
    val last = news.last()
    val count = told.values.sumOf { it.count }
    val title = if (told.size == 1) last.name else context.resources.getQuantityString(kind.several, count, count)
    val notice = noticeOn(context, channelOf(kind, told.values))
      .setContentTitle(title)
      .setContentText(if (told.size == 1) last.text else last.name)
      .setContentIntent(pageOf(kind, told.values) ?: openAppIntent(context, TAG, storagePage))
      .setAutoCancel(true)
      .setOnlyAlertOnce(true)
      .setLocalOnly(true)
    if (kind == Kind.PAUSED) {
      val goOn = TransferAction.CONTINUE.intent(context, told.keys)
      notice.addAction(0, context.getString(R.string.tsynapse_transfer_continue), goOn)
    }
    if (kind == Kind.RECEIVED) addActions(notice, told.values.flatMap { it.saved })
    postNotice(context, TAG, kind.id, notice::build)
  }

  private fun cameByItself(kind: Kind): Boolean = kind == Kind.RECEIVED && notifications.activeNotifications.any {
    it.tag == TAG && it.id == kind.id && NotificationCompat.getChannelId(it.notification) == Channels.FILES
  }

  private fun channelOf(kind: Kind, told: Collection<News>): String =
    if (kind == Kind.RECEIVED && told.any { it.cameByItself }) Channels.FILES else Channels.TRANSFERS

  private fun placeOf(transfer: Transfer): String {
    val folder = transfer.savedIn ?: return context.getString(R.string.tsynapse_transfer_downloaded)
    return context.getString(R.string.tsynapse_file_saved_in, folder)
  }

  private fun placeOf(state: GroupState, files: String): String {
    if (state.places.isEmpty()) return context.getString(R.string.tsynapse_group_downloaded, files)
    return context.getString(R.string.tsynapse_group_saved_in, files, state.places.joinToString(", "))
  }

  private fun filesOf(state: GroupState): String {
    val count = state.group.count
    val files = context.resources.getQuantityString(R.plurals.tsynapse_transfers, count, count)
    return if (state.isComplete) files else context.getString(R.string.tsynapse_group_part, state.arrived, files)
  }

  private fun newsOf(transfer: Transfer, text: String) =
    News(transfer.id, transfer.name, 1, text, listOfNotNull(transfer.savedFile), transfer.isForThisPhone)

  private fun addActions(notice: NotificationCompat.Builder, saved: List<SavedFile>) {
    if (saved.isEmpty() || saved.size > MOST_SHARED) return
    saved.singleOrNull()?.let {
      notice.addAction(0, context.getString(R.string.tsynapse_file_open), pageOf(it) ?: start(1, openIntent(it)))
    }
    notice.addAction(0, context.getString(R.string.tsynapse_file_share), start(2, shareIntent(saved)))
  }

  private fun pageOf(kind: Kind, told: Collection<News>): PendingIntent? {
    if (kind != Kind.RECEIVED) return null
    return told.flatMap { it.saved }.singleOrNull()?.let(::pageOf)
  }

  private fun pageOf(file: SavedFile): PendingIntent? = file.pageId?.let {
    openAppIntent(context, "$TAG page", storagePage + mapOf("fileId" to it, "shows" to "page"))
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

  private fun arrivalOfAll(transfers: List<Transfer>): Int =
    if (transfers.all { it.recipient != null && it.way == Way.DIRECT }) {
      R.string.tsynapse_group_arrived
    } else {
      R.string.tsynapse_group_sent
    }

  private fun reasonOf(problem: Problem?): Int = when (problem) {
    Problem.HUB_FULL -> R.string.tsynapse_transfer_hub_full
    Problem.PHONE_FULL -> R.string.tsynapse_transfer_phone_full
    Problem.FILE_CHANGED, Problem.ANOTHER_FILE -> R.string.tsynapse_transfer_file_changed
    Problem.DAMAGED, Problem.MISMATCH -> R.string.tsynapse_transfer_damaged
    Problem.GONE, Problem.GROUP_GONE -> R.string.tsynapse_transfer_gone
    Problem.SENDER_GONE -> R.string.tsynapse_transfer_sender_gone
    Problem.UNREADABLE -> R.string.tsynapse_transfer_unreadable
    Problem.APP_STOPPED -> R.string.tsynapse_transfer_paused
    Problem.REFUSED, null -> R.string.tsynapse_transfer_refused
  }
}
