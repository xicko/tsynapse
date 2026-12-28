package expo.modules.tsynapsenative.ring

import android.app.Notification
import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.media.AudioAttributes
import android.media.AudioManager
import android.net.Uri
import android.provider.Settings
import androidx.core.app.NotificationCompat
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.push.MessageShade
import expo.modules.tsynapsenative.push.PushedMessage

internal enum class RingWay(val value: String) { SOUND("sound"), LIGHT("light") }

internal val PushedMessage.ringing: RingWay?
  get() = RingWay.entries.find { it.value == data["ring"] }

internal val alarmSound: Uri = Settings.System.DEFAULT_ALARM_ALERT_URI

internal val asAnAlarm: AudioAttributes = AudioAttributes.Builder()
  .setUsage(AudioAttributes.USAGE_ALARM)
  .setContentType(AudioAttributes.CONTENT_TYPE_SONIFICATION)
  .build()

internal fun NotificationCompat.Builder.ring(context: Context, key: String, way: RingWay): NotificationCompat.Builder =
  setCategory(NotificationCompat.CATEGORY_ALARM)
    .setSilent(way == RingWay.LIGHT)
    .setSound(alarmSound, AudioManager.STREAM_ALARM)
    .setDefaults(NotificationCompat.DEFAULT_VIBRATE)
    .addAction(0, context.getString(R.string.tsynapse_ring_stop), StopRinging.intent(context, key))

internal fun Notification.untilStopped(): Notification = apply { flags = flags or Notification.FLAG_INSISTENT }

internal class StopRinging : BroadcastReceiver() {
  override fun onReceive(context: Context, intent: Intent) {
    intent.data?.schemeSpecificPart?.let(MessageShade(context)::remove)
  }

  companion object {
    fun intent(context: Context, key: String): PendingIntent {
      val intent = Intent(context, StopRinging::class.java).setData(Uri.fromParts("ring", key, null))
      return PendingIntent.getBroadcast(context, 0, intent, PendingIntent.FLAG_IMMUTABLE)
    }
  }
}
