package expo.modules.tsynapsenative.battery

import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.os.BatteryManager
import expo.modules.tsynapsenative.hub.timestamp
import org.json.JSONObject

internal data class Battery(val level: Int, val charging: Boolean, val measuredAt: Long) {
  fun toJson(): String = JSONObject()
    .put("level", level)
    .put("charging", charging)
    .put("measuredAt", timestamp(measuredAt))
    .toString()

  companion object {
    private val chargingStates = setOf(BatteryManager.BATTERY_STATUS_CHARGING, BatteryManager.BATTERY_STATUS_FULL)

    fun measure(context: Context, now: Long = System.currentTimeMillis()): Battery? =
      context.registerReceiver(null, IntentFilter(Intent.ACTION_BATTERY_CHANGED))?.let { read(it, now) }

    fun read(state: Intent, now: Long): Battery? {
      val level = state.getIntExtra(BatteryManager.EXTRA_LEVEL, -1)
      val scale = state.getIntExtra(BatteryManager.EXTRA_SCALE, -1)
      if (level < 0 || scale <= 0) return null
      return Battery(
        level = (level * 100 / scale).coerceAtMost(100),
        charging = state.getIntExtra(BatteryManager.EXTRA_PLUGGED, 0) != 0 ||
          state.getIntExtra(BatteryManager.EXTRA_STATUS, -1) in chargingStates,
        measuredAt = now,
      )
    }
  }
}
