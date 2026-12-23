package expo.modules.tsynapsenative.update

import android.os.SystemClock
import java.util.concurrent.TimeUnit

internal const val LEFT_ALONE_MINUTES = 10L

private val leftAlone = TimeUnit.MINUTES.toMillis(LEFT_ALONE_MINUTES)

internal class Rest(
  private val transfersMove: () -> Boolean,
  private val uptime: () -> Long = SystemClock::elapsedRealtime,
) {
  @Volatile
  var isInFront = false
    private set

  @Volatile
  var hasUnfinishedWork = false

  @Volatile
  private var leftAt: Long? = null

  val isDeep: Boolean
    get() = !isInFront && !hasUnfinishedWork && !transfersMove() &&
      leftAt.let { it == null || uptime() - it >= leftAlone }

  fun appIsInFront(inFront: Boolean) {
    if (isInFront && !inFront) leftAt = uptime()
    isInFront = inFront
  }
}
