package expo.modules.tsynapsenative.transfers

private const val MOST_REPEATS = 3

internal class Reach {
  private var furthest = 0L
  private var repeats = 0

  @Volatile
  var now = 0L
    private set

  @Synchronized
  fun beginAt(offset: Long) {
    if (offset < furthest) repeats++
  }

  @Synchronized
  fun moveTo(offset: Long): Boolean {
    if (offset > furthest) {
      furthest = offset
      repeats = 0
    }
    val counts = repeats <= MOST_REPEATS
    if (counts) now = offset
    return counts
  }
}
