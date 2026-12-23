package expo.modules.tsynapsenative.transfers

private const val MOST_OVER_MOBILE_DATA = 100L shl 20

internal class WifiRule(
  private val isMetered: () -> Boolean,
  private val isSwitchedOff: () -> Boolean,
  private val most: Long = MOST_OVER_MOBILE_DATA,
) {
  fun concerns(transfer: Transfer): Boolean =
    transfer.isRunnable && !transfer.usesMobileData && transfer.size - transfer.done > most && !isSwitchedOff()

  fun holdsBack(transfer: Transfer): Boolean = concerns(transfer) && isMetered()

  fun heldBack(concerned: List<Transfer>): List<Transfer> =
    if (concerned.isNotEmpty() && isMetered()) concerned else emptyList()
}
