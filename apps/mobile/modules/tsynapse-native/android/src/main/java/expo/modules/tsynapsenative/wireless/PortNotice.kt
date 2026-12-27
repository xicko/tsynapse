package expo.modules.tsynapsenative.wireless

import android.content.Context
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.look.noticeOn
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.push.openAppIntent
import expo.modules.tsynapsenative.push.postNotice

private const val TAG = "tsynapse-adb-port"
private const val ID = 1

internal class PortNotice(private val context: Context) {
  private val notifications = NotificationManagerCompat.from(context)

  fun show(port: Int): Boolean = postNotice(context, TAG, ID) {
    val text = context.getString(R.string.tsynapse_adb_open_text, port)
    noticeOn(context, Channels.DEVICES)
      .setContentTitle(context.getString(R.string.tsynapse_adb_open_title))
      .setContentText(text)
      .setStyle(NotificationCompat.BigTextStyle().bigText(text))
      .setContentIntent(openAppIntent(context, TAG))
      .setAutoCancel(true)
      .setLocalOnly(true)
      .build()
  }

  fun hide() = notifications.cancel(TAG, ID)
}
