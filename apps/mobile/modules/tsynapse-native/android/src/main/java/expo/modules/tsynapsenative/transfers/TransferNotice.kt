package expo.modules.tsynapsenative.transfers

import android.app.Notification
import android.content.Context
import androidx.annotation.StringRes
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.connection.mayNotify
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.push.openAppIntent
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.withContext

private const val NOTICE = 9_401
private const val TAG = "tsynapse-transfers"
private const val FULL = 100

internal val storagePage = mapOf("category" to "files")

internal class TransferNotice(
  private val context: Context,
  private val transfers: () -> List<Pictured>,
  private val beforeFirst: Long = 1_500,
  private val betweenLooks: Long = 1_000,
) {
  private val notifications = NotificationManagerCompat.from(context)

  @Volatile
  private var shown: Content? = null

  suspend fun follow(attach: suspend (id: Int, notification: Notification) -> Unit) {
    delay(beforeFirst)
    val first = contentOf(read())
    attach(NOTICE, draw(first))
    shown = first
    while (true) {
      delay(betweenLooks)
      val content = contentOf(read())
      if (content == shown) continue
      shown = content
      if (mayNotify(context)) notifications.notify(NOTICE, draw(content))
    }
  }

  private suspend fun read() = withContext(Dispatchers.IO) { transfers() }

  internal data class Content(
    val title: String,
    val text: String,
    val percent: Int?,
    val about: String? = null,
    val onlyEntry: String? = null,
    val canPause: Boolean = true,
  )

  internal fun contentOf(all: List<Pictured>): Content {
    val running = all.filter { it.transfer.isRunnable && it.shown.phase != Phase.WAITING_FOR_WIFI }
    val moving = running.filter { it.shown.phase == Phase.MOVING }
    val busy = running.filter { it.shown.phase != Phase.QUEUED }
    val only = running.map { it.transfer.entryKey }.distinct().singleOrNull()
    val together = all.filter { it.transfer.entryKey == only }
    val group = together.firstOrNull()?.transfer?.group?.let { GroupState(it, together.map(Pictured::transfer)) }
    if (running.isEmpty()) return Content(text(R.string.tsynapse_transfers_ending), "", null, canPause = false)
    val progress = if (group == null) Progress(running) else Progress(together, group.bytesBeyond)
    val state = when {
      moving.isNotEmpty() -> movementOf(progress)
      busy.any { it.shown.phase == Phase.CHECKING } -> text(R.string.tsynapse_transfer_checking)
      busy.any { it.shown.phase == Phase.CONNECTING } -> text(R.string.tsynapse_transfer_connecting)
      busy.isNotEmpty() -> text(R.string.tsynapse_transfer_waiting)
      else -> null
    }
    return Content(
      title = running.first().transfer.takeIf { only != null }?.let { it.group?.name ?: it.name }
        ?: context.resources.getQuantityString(R.plurals.tsynapse_transfers, running.size, running.size),
      text = listOfNotNull("${progress.percent}%", state).joinToString(", "),
      percent = progress.percent,
      about = only?.let { listOfNotNull(directionOf(running.first().transfer), group?.let(::filesOf)).joinToString(", ") },
      onlyEntry = only,
    )
  }

  private fun directionOf(transfer: Transfer): String =
    text(if (transfer.isUpload) R.string.tsynapse_upload else R.string.tsynapse_download)

  private fun filesOf(state: GroupState): String {
    val count = state.group.count
    val files = context.resources.getQuantityString(R.plurals.tsynapse_transfers, count, count)
    return context.getString(R.string.tsynapse_group_part, state.arrived, files)
  }

  private fun movementOf(progress: Progress): String? {
    val speed = progress.bytesPerSecond ?: return null
    val left = progress.secondsLeft?.let { context.getString(R.string.tsynapse_transfer_left, formatSpan(it)) }
    return listOfNotNull("${formatBytes(speed)}/s", left).joinToString(", ")
  }

  private fun draw(content: Content): Notification {
    val builder = NotificationCompat.Builder(context, Channels.TRANSFERS)
      .setSmallIcon(R.drawable.tsynapse_notification)
      .setContentTitle(content.title)
      .setContentText(content.text)
      .setSubText(content.about)
      .setContentIntent(openAppIntent(context, TAG, storagePage))
      .setCategory(NotificationCompat.CATEGORY_PROGRESS)
      .setForegroundServiceBehavior(NotificationCompat.FOREGROUND_SERVICE_IMMEDIATE)
      .setPriority(NotificationCompat.PRIORITY_LOW)
      .setOngoing(true)
      .setOnlyAlertOnce(true)
      .setShowWhen(false)
      .setLocalOnly(true)
      .setProgress(FULL, content.percent ?: 0, content.percent == null)
    if (!content.canPause) return builder.build()
    val only = listOfNotNull(content.onlyEntry)
    if (only.isEmpty()) {
      builder.addAction(0, text(R.string.tsynapse_transfers_pause), TransferAction.PAUSE.intent(context, emptyList()))
    } else {
      builder.addAction(0, text(R.string.tsynapse_transfer_pause), TransferAction.PAUSE.intent(context, only))
      builder.addAction(0, text(R.string.tsynapse_transfer_cancel), TransferAction.CANCEL.intent(context, only))
    }
    return builder.build()
  }

  private fun text(@StringRes id: Int) = context.getString(id)
}
