package expo.modules.tsynapsenative.connection

import android.Manifest
import android.content.Context
import android.content.pm.PackageManager
import android.os.Build
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import androidx.core.content.ContextCompat
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.push.openAppIntent
import expo.modules.tsynapsenative.storage.Connection

private const val TAG = "tsynapse-connection"
private const val ID = 1

internal fun mayNotify(context: Context): Boolean =
  Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU ||
    ContextCompat.checkSelfPermission(context, Manifest.permission.POST_NOTIFICATIONS) ==
    PackageManager.PERMISSION_GRANTED

internal class ConnectionNotice(private val context: Context) : Notice {
  private val notifications = NotificationManagerCompat.from(context)

  override val isAllowed: Boolean
    get() = mayNotify(context) && notifications.areNotificationsEnabled() && !isChannelOff

  private val isChannelOff: Boolean
    get() = notifications.getNotificationChannelCompat(Channels.CONNECTION)?.importance ==
      NotificationManagerCompat.IMPORTANCE_NONE

  override fun show(connection: Connection) {
    when (connection) {
      Connection.OK -> hide()
      Connection.LOST -> post(R.string.tsynapse_connection_lost_title, R.string.tsynapse_connection_lost_text)
      Connection.REFUSED ->
        post(R.string.tsynapse_connection_refused_title, R.string.tsynapse_connection_refused_text)
    }
  }

  fun hide() = notifications.cancel(TAG, ID)

  private fun post(title: Int, text: Int) {
    if (!mayNotify(context)) return
    val notice = NotificationCompat.Builder(context, Channels.CONNECTION)
      .setSmallIcon(R.drawable.tsynapse_notification)
      .setContentTitle(context.getString(title))
      .setContentText(context.getString(text))
      .setStyle(NotificationCompat.BigTextStyle().bigText(context.getString(text)))
      .setContentIntent(openAppIntent(context, TAG))
      .setAutoCancel(true)
      .setLocalOnly(true)
      .build()
    notifications.notify(TAG, ID, notice)
  }
}
