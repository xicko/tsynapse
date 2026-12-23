package expo.modules.tsynapsenative.transfers

import java.util.concurrent.TimeUnit

private const val MUCH = 1L shl 30
private const val MOST_ATTEMPTS_WITHOUT_PROGRESS = 3

private val longestAbsence = TimeUnit.MINUTES.toMillis(10)

internal class DirectHope(private var furthest: Long, private val size: Long, private val uptime: () -> Long) {
  private var attemptsWithoutProgress = 0
  private var awaySince: Long? = null

  fun isLeftAfter(failure: TransferException, reached: Long): Boolean {
    if (reached > furthest) {
      furthest = reached
      attemptsWithoutProgress = 0
      awaySince = null
    }
    if (furthest == 0L) return false
    if (failure is RefusedException && failure.mayPass) return hasMuch && absence() < longestAbsence
    attemptsWithoutProgress += 1
    val mayWork = failure !is RefusedException || failure.isGone
    return mayWork && attemptsWithoutProgress <= MOST_ATTEMPTS_WITHOUT_PROGRESS
  }

  private val hasMuch: Boolean
    get() = furthest >= MUCH || furthest >= size / 10

  private fun absence(): Long {
    val since = awaySince ?: uptime().also { awaySince = it }
    return uptime() - since
  }
}
