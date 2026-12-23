package expo.modules.tsynapsenative.transfers

import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.withTimeoutOrNull
import java.io.IOException
import kotlin.random.Random

private const val MOST_REFUSALS = 8
private const val MOST_SHORT_FAILURES = 3
private const val MOST_DOUBLINGS = 5

internal class Alarm {
  private val rings = MutableStateFlow(0)

  fun ring() {
    synchronized(this) { rings.value += 1 }
  }

  suspend fun sleep(millis: Long) {
    val before = rings.value
    withTimeoutOrNull(millis) { rings.first { it != before } }
  }
}

internal interface Patience {
  fun progressed()

  suspend fun canWaitAfter(failure: IOException): Boolean
}

internal class LongPatience(
  private val alarm: Alarm,
  private val firstDelay: Long = 1_000,
  private val waiting: () -> Unit = {},
) : Patience {
  private var failures = 0
  private var refusals = 0

  override fun progressed() {
    failures = 0
    refusals = 0
  }

  override suspend fun canWaitAfter(failure: IOException): Boolean {
    if (!failure.mayPass) refusals += 1
    if (refusals > MOST_REFUSALS) return false
    waiting()
    val delay = firstDelay shl minOf(failures, MOST_DOUBLINGS)
    failures += 1
    alarm.sleep(delay / 2 + Random.nextLong(delay / 2 + 1))
    return true
  }
}

internal class ShortPatience(
  private val alarm: Alarm,
  private val firstDelay: Long = 1_000,
  private val whenProgressed: () -> Unit = {},
) : Patience {
  private var failures = 0

  override fun progressed() {
    failures = 0
    whenProgressed()
  }

  override suspend fun canWaitAfter(failure: IOException): Boolean {
    failures += 1
    if (failures >= MOST_SHORT_FAILURES) return false
    alarm.sleep(firstDelay * failures)
    return true
  }
}

internal suspend fun <T> untilAnswered(
  patience: Patience,
  isWorthRepeating: (IOException) -> Boolean = { it.mayPass },
  ask: suspend () -> T,
): T {
  while (true) {
    try {
      return ask()
    } catch (failure: IOException) {
      if (!isWorthRepeating(failure) || !patience.canWaitAfter(failure)) throw failure
    }
  }
}
