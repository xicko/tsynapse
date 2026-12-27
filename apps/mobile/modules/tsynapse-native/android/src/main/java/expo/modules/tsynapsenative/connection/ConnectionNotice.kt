package expo.modules.tsynapsenative.connection

import android.content.Context
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.push.openAppIntent
import expo.modules.tsynapsenative.push.postNotice
import expo.modules.tsynapsenative.storage.Connection

private const val TAG = "tsynapse-connection"
private const val ID = 1

internal class ConnectionNotice(private val context: Context) : Notice {
  private val notifications = NotificationManagerCompat.from(context)

  override fun mayShow(connection: Connection): Boolean = Channels.isShown(context, channelOf(connection))

  override fun show(connection: Connection) {
    val channel = channelOf(connection)
    when (connection) {
      Connection.OK -> hide()

      Connection.LOST ->
        post(channel, R.string.tsynapse_connection_lost_title, R.string.tsynapse_connection_lost_text)

      Connection.AWAY ->
        post(channel, R.string.tsynapse_connection_away_title, R.string.tsynapse_connection_away_text)

      Connection.REFUSED ->
        post(channel, R.string.tsynapse_connection_refused_title, R.string.tsynapse_connection_refused_text)
    }
  }

  private fun channelOf(connection: Connection) =
    if (connection == Connection.AWAY) Channels.PROBLEMS else Channels.CONNECTION

  fun hide() = notifications.cancel(TAG, ID)

  private fun post(channel: String, title: Int, text: Int) = postNotice(context, TAG, ID) {
    NotificationCompat.Builder(context, channel)
      .setSmallIcon(R.drawable.tsynapse_notification)
      .setContentTitle(context.getString(title))
      .setContentText(context.getString(text))
      .setStyle(NotificationCompat.BigTextStyle().bigText(context.getString(text)))
      .setContentIntent(openAppIntent(context, TAG))
      .setAutoCancel(true)
      .setLocalOnly(true)
      .build()
  }
}
