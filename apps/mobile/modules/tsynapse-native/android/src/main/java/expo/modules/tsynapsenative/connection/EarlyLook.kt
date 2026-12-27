package expo.modules.tsynapsenative.connection

import android.os.SystemClock
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicLong

private const val SECONDS_TO_SETTLE = 30L
private val shortestPause = TimeUnit.MINUTES.toMillis(5)

internal class EarlyLook(
  private val tailnet: TailnetLink,
  private val plan: (inSeconds: Long) -> Unit,
  private val now: () -> Long = SystemClock::elapsedRealtime,
) {
  private val last = AtomicLong(-shortestPause)

  fun messageArrived() {
    if (!tailnet.isUp) look(inSeconds = 0)
  }

  fun hubWasSilent() = look(inSeconds = 0)

  fun networkChanged() = look(inSeconds = SECONDS_TO_SETTLE)

  private fun look(inSeconds: Long) {
    if (!tailnet.isWanted) return
    val before = last.get()
    val at = now()
    if (at - before >= shortestPause && last.compareAndSet(before, at)) plan(inSeconds)
  }
}
