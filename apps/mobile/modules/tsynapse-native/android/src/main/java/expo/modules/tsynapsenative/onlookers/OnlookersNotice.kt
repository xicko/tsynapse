package expo.modules.tsynapsenative.onlookers

import android.app.Notification
import android.content.Context
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.look.noticeOn
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.push.openAppIntent
import expo.modules.tsynapsenative.push.postNotice
import java.util.concurrent.TimeUnit

private const val TAG = "tsynapse-onlookers"
private const val ID = 1
private val untilTheHubIsSilent = TimeUnit.MINUTES.toMillis(40)

internal class OnlookersNotice(private val context: Context, private val deviceId: () -> String?) {
  private val notifications = NotificationManagerCompat.from(context)

  fun show(onlookers: List<Onlooker>) {
    if (onlookers.isEmpty()) return forget()
    Channels.create(context)
    postNotice(context, TAG, ID) { draw(onlookers) }
  }

  fun forget() = notifications.cancel(TAG, ID)

  private fun draw(onlookers: List<Onlooker>): Notification {
    val since = onlookers.first().since
    return noticeOn(context, Channels.ONLOOKERS)
      .setSmallIcon(R.drawable.tsynapse_onlookers)
      .setContentTitle(onlookers.joinToString(transform = ::textOf))
      .setShowWhen(since != null)
      .setWhen(since ?: 0)
      .setContentIntent(openAppIntent(context, TAG, pageOfThisPhone()))
      .setCategory(NotificationCompat.CATEGORY_STATUS)
      .setPriority(NotificationCompat.PRIORITY_LOW)
      .setSilent(true)
      .setOngoing(true)
      .setLocalOnly(true)
      .setTimeoutAfter(untilTheHubIsSilent)
      .build()
  }

  private fun textOf(onlooker: Onlooker): String {
    val name = onlooker.name ?: context.getString(R.string.tsynapse_onlookers_unknown)
    val text = if (onlooker.onlyWatches) R.string.tsynapse_onlookers_watched else R.string.tsynapse_onlookers_controlled
    return context.getString(text, name)
  }

  private fun pageOfThisPhone(): Map<String, String> =
    mapOf("category" to "devices") + listOfNotNull(deviceId()?.let { "deviceId" to it })
}
