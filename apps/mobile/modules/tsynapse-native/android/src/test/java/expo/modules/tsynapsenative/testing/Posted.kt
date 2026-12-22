package expo.modules.tsynapsenative.testing

import android.os.Process
import android.service.notification.StatusBarNotification
import androidx.core.app.NotificationCompat

internal const val CHAT = "org.example.chat"

internal fun posted(
  title: String? = "Ana",
  text: String? = "Lunch?",
  app: String = CHAT,
  id: Int = 1,
  shownTime: Long = 1_000,
  postTime: Long = 1_767_323_045_678,
  change: NotificationCompat.Builder.() -> Unit = {},
): StatusBarNotification {
  val notification = NotificationCompat.Builder(context, "messages")
    .setSmallIcon(android.R.drawable.ic_dialog_info)
    .setContentTitle(title)
    .setContentText(text)
    .setWhen(shownTime)
    .apply(change)
    .build()
  return StatusBarNotification(app, app, id, null, 0, 0, 0, notification, Process.myUserHandle(), postTime)
}
