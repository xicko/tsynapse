package expo.modules.tsynapsenative.push

import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import com.google.firebase.messaging.FirebaseMessagingService
import com.google.firebase.messaging.RemoteMessage
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.connection.mayNotify
import expo.modules.tsynapsenative.schedule.WorkSchedule

internal class PushService : FirebaseMessagingService() {
  override fun onNewToken(token: String) = WorkSchedule(this).deliver()

  override fun onMessageReceived(message: RemoteMessage) {
    val shown = message.notification ?: return
    if (!mayNotify(this)) return
    val tag = shown.tag ?: message.messageId ?: return
    val channel = Channels.forMessage(shown.channelId)
    val notification = NotificationCompat.Builder(this, channel)
      .setSmallIcon(R.drawable.tsynapse_notification)
      .setContentTitle(shown.title)
      .setContentText(shown.body)
      .setStyle(NotificationCompat.BigTextStyle().bigText(shown.body))
      .setPriority(priorityOf(channel))
      .setDefaults(if (channel == Channels.QUIET) 0 else NotificationCompat.DEFAULT_ALL)
      .setContentIntent(openAppIntent(this, tag, message.data, message.messageId))
      .setAutoCancel(true)
      .build()
    NotificationManagerCompat.from(this).notify(tag, 0, notification)
  }

  private fun priorityOf(channel: String) = when (channel) {
    Channels.URGENT -> NotificationCompat.PRIORITY_HIGH
    Channels.QUIET -> NotificationCompat.PRIORITY_LOW
    else -> NotificationCompat.PRIORITY_DEFAULT
  }
}
