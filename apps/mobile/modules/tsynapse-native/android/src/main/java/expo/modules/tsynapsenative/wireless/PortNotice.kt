package expo.modules.tsynapsenative.wireless

import android.content.Context
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.connection.mayNotify
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.push.openAppIntent

private const val TAG = "tsynapse-adb-port"
private const val ID = 1

internal class PortNotice(private val context: Context) {
  private val notifications = NotificationManagerCompat.from(context)

  fun show(port: Int): Boolean {
    if (!mayNotify(context) || !notifications.areNotificationsEnabled()) return false
    val text = context.getString(R.string.tsynapse_adb_open_text, port)
    val notice = NotificationCompat.Builder(context, Channels.DEVICES)
      .setSmallIcon(R.drawable.tsynapse_notification)
      .setContentTitle(context.getString(R.string.tsynapse_adb_open_title))
      .setContentText(text)
      .setStyle(NotificationCompat.BigTextStyle().bigText(text))
      .setContentIntent(openAppIntent(context, TAG))
      .setAutoCancel(true)
      .setLocalOnly(true)
      .build()
    notifications.notify(TAG, ID, notice)
    return true
  }

  fun hide() = notifications.cancel(TAG, ID)
}
