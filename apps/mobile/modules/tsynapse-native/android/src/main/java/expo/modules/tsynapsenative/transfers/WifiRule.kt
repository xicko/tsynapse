package expo.modules.tsynapsenative.transfers

private const val MOST_OVER_MOBILE_DATA = 100L shl 20

internal class WifiRule(
  private val isMetered: () -> Boolean,
  private val isSwitchedOff: () -> Boolean,
  private val most: Long = MOST_OVER_MOBILE_DATA,
) {
  @Volatile
  private var leftOfGroups = emptyMap<String, Long>()

  fun measure(withWork: List<Transfer>) {
    val inGroups = withWork.filter { it.isRunnable && it.group != null }
    leftOfGroups = inGroups.groupBy { it.entryKey }.mapValues { (_, together) -> together.sumOf { it.left } }
  }

  fun concerns(transfer: Transfer): Boolean {
    if (!transfer.isRunnable || transfer.usesMobileData) return false
    return maxOf(transfer.left, leftOfGroups[transfer.entryKey] ?: 0) > most && !isSwitchedOff()
  }

  fun holdsBack(transfer: Transfer): Boolean = concerns(transfer) && isMetered()

  fun holdsBack(left: Long): Boolean = left > most && !isSwitchedOff() && isMetered()

  fun heldBack(concerned: List<Transfer>): List<Transfer> =
    if (concerned.isNotEmpty() && isMetered()) concerned else emptyList()
}
