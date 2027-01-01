package expo.modules.tsynapsenative.mocklocation

import android.app.AlarmManager
import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.os.Build
import android.os.SystemClock
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.inBackground

internal class EndAlarm(private val context: Context) {
  private val alarms = context.getSystemService(AlarmManager::class.java)
  private val end: PendingIntent
    get() = PendingIntent.getBroadcast(
      context,
      0,
      Intent(context, MockLocationEnds::class.java),
      PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
    )

  val isExact: Boolean
    get() = Build.VERSION.SDK_INT < Build.VERSION_CODES.S || alarms.canScheduleExactAlarms()

  fun set(millisLeft: Long) {
    val at = SystemClock.elapsedRealtime() + millisLeft
    if (isExact) {
      alarms.setExactAndAllowWhileIdle(AlarmManager.ELAPSED_REALTIME_WAKEUP, at, end)
    } else {
      alarms.setAndAllowWhileIdle(AlarmManager.ELAPSED_REALTIME_WAKEUP, at, end)
    }
  }

  fun cancel() = alarms.cancel(end)
}

internal class MockLocationEnds : BroadcastReceiver() {
  override fun onReceive(context: Context, intent: Intent) =
    inBackground("ending the mock location") { Services.of(context).mockLocations.endWhenOver() }
}
