package expo.modules.tsynapsenative.mocklocation

import android.app.Notification
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.text.format.DateFormat
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.look.noticeOn
import expo.modules.tsynapsenative.mockLocationSettings
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.push.openAppIntent
import expo.modules.tsynapsenative.push.postNotice
import java.util.Date

private const val TAG = "tsynapse-mock-location"
private const val LEFT_BEHIND = 1

internal fun mockLocationNotice(context: Context, mock: MockLocation?, deviceId: String?): Notification =
  noticeOn(context, Channels.MOCK_LOCATION)
    .setContentTitle(context.getString(R.string.tsynapse_mock_location_on))
    .setContentText(mock?.let { textOf(context, it) })
    .setContentIntent(openAppIntent(context, TAG, pageOfThisPhone(deviceId)))
    .addAction(0, context.getString(R.string.tsynapse_mock_location_stop), stop(context))
    .setForegroundServiceBehavior(NotificationCompat.FOREGROUND_SERVICE_IMMEDIATE)
    .setOngoing(true)
    .setOnlyAlertOnce(true)
    .setLocalOnly(true)
    .build()

private fun textOf(context: Context, mock: MockLocation): String {
  val end = DateFormat.getTimeFormat(context).format(Date(System.currentTimeMillis() + mock.millisLeft))
  val name = mock.startedBy.ifEmpty { context.getString(R.string.tsynapse_onlookers_unknown) }
  return context.getString(R.string.tsynapse_mock_location_until, name, end)
}

private fun pageOfThisPhone(deviceId: String?): Map<String, String> =
  mapOf("category" to "devices") + listOfNotNull(deviceId?.let { "deviceId" to it })

private fun stop(context: Context): PendingIntent {
  val intent = Intent(context, MockLocationService::class.java).setAction(MockLocationService.STOP)
  return PendingIntent.getService(context, 0, intent, PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE)
}

internal class LeftBehindNotice(private val context: Context) {
  fun show(isLeft: Boolean) {
    if (!isLeft) return NotificationManagerCompat.from(context).cancel(TAG, LEFT_BEHIND)
    Channels.create(context)
    postNotice(context, TAG, LEFT_BEHIND, ::draw)
  }

  private fun draw(): Notification {
    val howToEnd = context.getString(R.string.tsynapse_mock_location_left_how)
    val flags = PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
    return noticeOn(context, Channels.PROBLEMS)
      .setContentTitle(context.getString(R.string.tsynapse_mock_location_left))
      .setContentText(howToEnd)
      .setStyle(NotificationCompat.BigTextStyle().bigText(howToEnd))
      .setContentIntent(PendingIntent.getActivity(context, 0, mockLocationSettings(), flags))
      .setOnlyAlertOnce(true)
      .setLocalOnly(true)
      .build()
  }
}
