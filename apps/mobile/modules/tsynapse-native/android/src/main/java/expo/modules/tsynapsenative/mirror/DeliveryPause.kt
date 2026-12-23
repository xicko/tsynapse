package expo.modules.tsynapsenative.mirror

import android.os.SystemClock

private const val SHORTEST = 30_000L
private const val LONGEST = 300_000L

internal class DeliveryPause(private val uptime: () -> Long = SystemClock::elapsedRealtime) {
  private var length = 0L
  private var end = 0L

  val isOver: Boolean
    @Synchronized get() = uptime() >= end

  @Synchronized
  fun begin() {
    length = (length * 2).coerceIn(SHORTEST, LONGEST)
    end = uptime() + length
  }

  @Synchronized
  fun end() {
    length = 0
    end = 0
  }
}
