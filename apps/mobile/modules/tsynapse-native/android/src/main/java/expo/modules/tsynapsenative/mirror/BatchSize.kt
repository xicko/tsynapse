package expo.modules.tsynapsenative.mirror

private const val MOST = 100
private const val TRUST_AFTER = 8

internal class BatchSize {
  var next = MOST
    private set

  private var limit = MOST
  private var arrived = 0
  private var inARow = 0

  fun worked(count: Int) {
    arrived = count
    if (++inARow == TRUST_AFTER) {
      inARow = 0
      limit = (limit * 2).coerceAtMost(MOST)
    }
    next = (next * 2).coerceAtMost(limit)
  }

  fun wasTooLarge(count: Int): Boolean {
    val smallerWorks = arrived in 1..<count
    next = if (smallerWorks) arrived else (count / 2).coerceAtLeast(1)
    if (smallerWorks) limit = arrived
    arrived = 0
    inARow = 0
    return smallerWorks
  }

  fun takeApart(count: Int) {
    next = (count / 2).coerceAtLeast(1)
  }
}
