package expo.modules.tsynapsenative.explorer

import android.app.Notification
import android.content.Context
import androidx.core.app.NotificationCompat
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.look.noticeOn
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.push.openAppIntent
import expo.modules.tsynapsenative.push.postNotice
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.conflate
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.mapNotNull

private const val NOTICE = 9_402
private const val TAG = "tsynapse-files"
private const val FULL = 100
private const val BETWEEN_LOOKS = 1_000L

internal data class JobsShown(val kind: JobKind, val percent: Int?, val name: String?, val ids: List<String>)

internal fun shownOf(jobs: Collection<ExplorerJob>): JobsShown? {
  val working = jobs.filter(ExplorerJob::isWorking).sortedBy(ExplorerJob::startedAt)
  val first = working.firstOrNull() ?: return null
  val bytes = working.map { it.bytes ?: 0 }
  val percent = if (bytes.all { it > 0 }) (working.sumOf(ExplorerJob::doneBytes) * FULL / bytes.sum()).toInt() else null
  return JobsShown(first.kind, percent?.coerceAtMost(FULL), first.current, working.map(ExplorerJob::id))
}

internal class ExplorerNotice(private val context: Context, private val jobs: Flow<Map<String, ExplorerJob>>) {
  suspend fun follow(attach: suspend (id: Int, notification: Notification) -> Unit) {
    var isAttached = false
    jobs.mapNotNull { shownOf(it.values) }.distinctUntilChanged().conflate().collect { shown ->
      if (isAttached) postNotice(context, null, NOTICE) { draw(shown) } else attach(NOTICE, draw(shown))
      isAttached = true
      delay(BETWEEN_LOOKS)
    }
  }

  private fun draw(shown: JobsShown): Notification = noticeOn(context, Channels.TRANSFERS)
    .setContentTitle(context.getString(titleOf(shown.kind)))
    .setContentText(listOfNotNull(shown.percent?.let { "$it%" }, shown.name).joinToString(", "))
    .setContentIntent(openAppIntent(context, TAG, emptyMap()))
    .setCategory(NotificationCompat.CATEGORY_PROGRESS)
    .setForegroundServiceBehavior(NotificationCompat.FOREGROUND_SERVICE_IMMEDIATE)
    .setPriority(NotificationCompat.PRIORITY_LOW)
    .setOngoing(true)
    .setOnlyAlertOnce(true)
    .setShowWhen(false)
    .setLocalOnly(true)
    .setProgress(FULL, shown.percent ?: 0, shown.percent == null)
    .addAction(0, context.getString(R.string.tsynapse_files_stop), StopJobs.intent(context, shown.ids))
    .build()

  private fun titleOf(kind: JobKind): Int = when (kind) {
    JobKind.COPY -> R.string.tsynapse_files_copying
    JobKind.MOVE, JobKind.TRASH, JobKind.RESTORE -> R.string.tsynapse_files_moving
    JobKind.DELETE -> R.string.tsynapse_files_deleting
    JobKind.UNZIP -> R.string.tsynapse_files_unpacking
    JobKind.MEASURE -> R.string.tsynapse_files_counting
  }
}
