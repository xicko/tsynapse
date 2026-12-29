package expo.modules.tsynapsenative.shell

import android.app.Notification
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import androidx.core.app.NotificationCompat
import androidx.core.net.toUri
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.look.noticeOn
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.push.openAppIntent

private const val TAG = "tsynapse-shells"
private const val TERMINALS_PAGE = "tsynapse://terminal"

internal fun shellNotice(context: Context, count: Int, withRoot: Int): Notification =
  noticeOn(context, Channels.SHELLS)
    .setContentTitle(context.resources.getQuantityString(R.plurals.tsynapse_shells_open, count, count))
    .setContentText(if (withRoot > 0) context.getString(R.string.tsynapse_shells_with_root, withRoot) else null)
    .setContentIntent(
      openAppIntent(context, TAG) {
        action = Intent.ACTION_VIEW
        data = TERMINALS_PAGE.toUri()
      },
    )
    .addAction(0, context.getString(R.string.tsynapse_shells_close), closeAll(context))
    .setForegroundServiceBehavior(NotificationCompat.FOREGROUND_SERVICE_IMMEDIATE)
    .setOngoing(true)
    .setOnlyAlertOnce(true)
    .setLocalOnly(true)
    .build()

private fun closeAll(context: Context): PendingIntent {
  val intent = Intent(context, ShellService::class.java).setAction(ShellService.CLOSE_ALL)
  return PendingIntent.getService(context, 0, intent, PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE)
}
