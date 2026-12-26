package expo.modules.tsynapsenative.locked

import android.content.Context
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.connection.mayNotify
import expo.modules.tsynapsenative.push.Channels

private const val TAG = "tsynapse-before-unlock"
private const val ID = 1

internal class WaitingLine(private val context: Context) {
  private val notifications = NotificationManagerCompat.from(context)

  val isShown: Boolean
    get() = notifications.activeNotifications.any { it.tag == TAG }

  fun show(aloud: Boolean) {
    if (!mayNotify(context)) return
    Channels.create(context)
    val line = context.getString(R.string.tsynapse_before_unlock)
    notifications.notify(
      TAG,
      ID,
      NotificationCompat.Builder(context, Channels.BEFORE_UNLOCK)
        .setSmallIcon(R.drawable.tsynapse_notification)
        .setContentText(line)
        .setStyle(NotificationCompat.BigTextStyle().bigText(line))
        .setPriority(Channels.priorityOf(Channels.BEFORE_UNLOCK))
        .setVisibility(NotificationCompat.VISIBILITY_PUBLIC)
        .setShowWhen(false)
        .setLocalOnly(true)
        .setSilent(!aloud)
        .build(),
    )
  }

  fun hide() = notifications.cancel(TAG, ID)
}
