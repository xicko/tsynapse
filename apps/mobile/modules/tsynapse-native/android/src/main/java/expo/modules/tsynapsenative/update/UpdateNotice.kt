package expo.modules.tsynapsenative.update

import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.net.Uri
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.look.noticeOn
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.push.openAppIntent
import expo.modules.tsynapsenative.push.postNotice
import java.util.concurrent.TimeUnit

private const val TAG = "tsynapse-update"
private const val ID = 1
private const val VERSION_PAGE = "tsynapse://settings/about"
private val longestRun = TimeUnit.MINUTES.toMillis(10)

internal class UpdateNotice(private val context: Context) {
  private val notifications = NotificationManagerCompat.from(context)

  fun ask(offer: OfferedApp, isByItself: Boolean, isRepair: Boolean): Boolean {
    val title = if (isRepair) R.string.tsynapse_update_repair_title else R.string.tsynapse_update_ask_title
    val text = if (isByItself) R.string.tsynapse_update_ask_text_by_itself else R.string.tsynapse_update_ask_text
    return show(title, text, offer.release, openAppIntent(context, TAG)) {
      setSilent(isByItself && !isRepair)
      addAction(0, context.getString(R.string.tsynapse_update_now), UpdateAction.NOW.intent(context, offer))
      addAction(0, context.getString(R.string.tsynapse_update_later), UpdateAction.LATER.intent(context, offer))
    }
  }

  fun askAboutUnfinishedWork(offer: OfferedApp) {
    val open = openAppIntent(context, TAG)
    show(R.string.tsynapse_update_unfinished_title, R.string.tsynapse_update_unfinished_text, offer.release, open) {
      addAction(0, context.getString(R.string.tsynapse_update_anyway), UpdateAction.ANYWAY.intent(context, offer))
      addAction(0, context.getString(R.string.tsynapse_update_later), UpdateAction.LATER.intent(context, offer))
    }
  }

  fun askToInstall(release: String, confirmation: Intent) {
    val flags = PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
    val install = PendingIntent.getActivity(context, TAG.hashCode(), confirmation, flags)
    show(R.string.tsynapse_update_ready_title, R.string.tsynapse_update_ready_text, release, install)
  }

  fun tellThatItRuns(release: String) {
    show(R.string.tsynapse_update_runs_title, R.string.tsynapse_update_runs_text, release, openAppIntent(context, TAG)) {
      setSilent(true)
      setProgress(0, 0, true)
      setTimeoutAfter(longestRun)
    }
  }

  fun tellThatItFailed() {
    val version = openAppIntent(context, "$TAG-failed") {
      action = Intent.ACTION_VIEW
      data = Uri.parse(VERSION_PAGE)
    }
    show(R.string.tsynapse_update_failed_title, R.string.tsynapse_update_failed_text, "", version)
  }

  fun tellThatItIsDone(release: String) {
    show(R.string.tsynapse_update_done_title, R.string.tsynapse_update_done_text, release, openAppIntent(context, TAG))
  }

  fun hide() = notifications.cancel(TAG, ID)

  private fun show(
    title: Int,
    text: Int,
    release: String,
    press: PendingIntent?,
    more: NotificationCompat.Builder.() -> Unit = {},
  ): Boolean = postNotice(context, TAG, ID) {
    val said = context.getString(text, release)
    noticeOn(context, Channels.PROBLEMS)
      .setContentTitle(context.getString(title))
      .setContentText(said)
      .setStyle(NotificationCompat.BigTextStyle().bigText(said))
      .setContentIntent(press)
      .setAutoCancel(true)
      .setOnlyAlertOnce(true)
      .setLocalOnly(true)
      .apply(more)
      .build()
  }
}
