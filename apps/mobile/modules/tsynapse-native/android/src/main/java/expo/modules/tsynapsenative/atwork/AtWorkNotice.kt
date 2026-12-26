package expo.modules.tsynapsenative.atwork

import android.app.Notification
import android.content.Context
import android.os.Build
import android.os.SystemClock
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.push.openAppIntent
import expo.modules.tsynapsenative.push.postNotice
import expo.modules.tsynapsenative.storage.ServiceSettings

private const val TAG = "tsynapse-at-work"
private const val ID = 1
private const val MOST_PARTS = 10
internal const val BETWEEN_DRAWINGS = 300L

internal class AtWorkNotice(
  private val context: Context,
  private val settings: ServiceSettings,
  private val now: () -> Long = System::currentTimeMillis,
) {
  private val notifications = NotificationManagerCompat.from(context)
  private var latest = 0L
  private var drawnAt = 0L

  val isOn: Boolean
    get() = Channels.isShown(context, Channels.AT_WORK)

  @Synchronized
  fun show(work: AgentsAtWork) {
    if (work.sentAt < latest) return
    latest = work.sentAt
    if (work.count == 0) settings.workPutAway = null
    if (work.count == 0 || wasPutAway(work)) return leave()
    if (!isOn) return
    Channels.create(context)
    waitForAndroid()
    postNotice(context, TAG, ID) { draw(work) }
  }

  private fun waitForAndroid() {
    SystemClock.sleep((drawnAt + BETWEEN_DRAWINGS - SystemClock.elapsedRealtime()).coerceAtLeast(0))
    drawnAt = SystemClock.elapsedRealtime()
  }

  @Synchronized
  fun putAway(begun: Long) {
    settings.workPutAway = begun
    leave()
  }

  @Synchronized
  fun forget() {
    latest = 0
    leave()
  }

  private fun leave() = notifications.cancel(TAG, ID)

  private fun wasPutAway(work: AgentsAtWork): Boolean {
    val putAway = settings.workPutAway ?: return false
    val isTheSame = work.begun == putAway || work.goesOn
    settings.workPutAway = work.begun.takeIf { isTheSame }
    return isTheSame
  }

  internal fun draw(work: AgentsAtWork): Notification {
    val text = AtWorkText(context.resources, work)
    val since = work.request?.askedAt ?: work.begun.takeUnless { work.goesOn }
    val until = now() + work.holdsFor
    return NotificationCompat.Builder(context, Channels.AT_WORK)
      .setSmallIcon(R.drawable.tsynapse_notification)
      .setContentTitle(text.title)
      .setContentText(text.text)
      .setSubText(text.others)
      .setShowWhen(since != null)
      .setWhen(since ?: 0)
      .setContentIntent(openAppIntent(context, "$TAG:${work.session?.id}", pageOf(work)))
      .setDeleteIntent(PutAway.bySwipe(context, work.begun, until))
      .addAction(0, context.getString(R.string.tsynapse_at_work_hide), PutAway.byButton(context, work.begun))
      .setCategory(NotificationCompat.CATEGORY_PROGRESS)
      .setPriority(NotificationCompat.PRIORITY_LOW)
      .setOngoing(true)
      .setOnlyAlertOnce(true)
      .setLocalOnly(true)
      .setTimeoutAfter(work.holdsFor)
      .setRequestPromotedOngoing(true)
      .setShortCriticalText(text.inStatusBar)
      .showProgress(work, text.text)
      .build()
  }

  private fun pageOf(work: AgentsAtWork): Map<String, String> =
    mapOf("category" to "agents") + listOfNotNull(work.session?.let { "sessionId" to it.id })
}

private fun NotificationCompat.Builder.showProgress(work: AgentsAtWork, text: String): NotificationCompat.Builder {
  val tasks = work.tasks
  if (tasks != null && Build.VERSION.SDK_INT >= Build.VERSION_CODES.BAKLAVA) return setStyle(partsOf(tasks))
  val textHasRoom = work.waiting == 0
  if (tasks != null && textHasRoom) setProgress(tasks.total, tasks.done, false)
  return setStyle(NotificationCompat.BigTextStyle().bigText(text))
}

private fun partsOf(tasks: TaskCount): NotificationCompat.ProgressStyle {
  val parts = if (tasks.total <= MOST_PARTS) List(tasks.total) { 1 } else listOf(tasks.total)
  return NotificationCompat.ProgressStyle()
    .setProgressSegments(parts.map { NotificationCompat.ProgressStyle.Segment(it) })
    .setProgress(tasks.done)
}
