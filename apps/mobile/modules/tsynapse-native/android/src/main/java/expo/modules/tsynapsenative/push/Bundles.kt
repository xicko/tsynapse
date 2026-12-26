package expo.modules.tsynapsenative.push

import android.content.Context
import android.service.notification.StatusBarNotification
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.connection.mayNotify

internal const val BUNDLE = 1_000
private const val FEWEST = 2
private val whereItLeads = setOf("category", "deviceId")

internal class Bundles(private val context: Context) {
  private val notifications = NotificationManagerCompat.from(context)

  fun settle(shown: List<StatusBarNotification>, added: PushedMessage? = null) {
    val (covers, others) = shown.filter { it.id == BUNDLE || it.id == PUSHED }.partition { it.id == BUNDLE }
    val channels = others.map { it.notification.group to it.notification.channelId }
      .plus(added?.bundle to added?.channel)
      .groupBy({ it.first }, { it.second })
    covers.filter { it.tag !in channels }.forEach { notifications.cancel(it.tag, it.id) }
    val name = added?.bundle ?: return
    val channel = channels.getValue(name).firstOrNull { it != Channels.QUIET } ?: Channels.QUIET
    val isCovered = covers.any { it.tag == name && it.notification.channelId == channel }
    if (channels.getValue(name).size >= FEWEST && !isCovered) cover(name, channel, added)
  }

  private fun cover(name: String, channel: String, message: PushedMessage) {
    if (!mayNotify(context)) return
    val data = message.data.filterKeys { it in whereItLeads }
    notifications.notify(
      name,
      BUNDLE,
      NotificationCompat.Builder(context, channel)
        .setSmallIcon(R.drawable.tsynapse_notification)
        .setContentTitle(message.title)
        .setPriority(Channels.priorityOf(channel))
        .setContentIntent(openAppIntent(context, name, data, message.messageId?.let { "bundle $it" }) { whenBundleRead(name) })
        .setGroup(name)
        .setGroupSummary(true)
        .setGroupAlertBehavior(NotificationCompat.GROUP_ALERT_CHILDREN)
        .build(),
    )
  }
}
