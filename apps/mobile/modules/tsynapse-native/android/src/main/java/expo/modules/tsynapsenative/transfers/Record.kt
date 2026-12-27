package expo.modules.tsynapsenative.transfers

import expo.modules.tsynapsenative.storage.TransferTable
import kotlinx.coroutines.CancellationException

internal class Record(
  val id: String,
  private val table: TransferTable,
  private val board: TransferBoard,
  private val wifi: WifiRule,
) {
  @Volatile
  var current: Transfer = found(table.find(id))
    private set

  fun save(change: Transfer.() -> Transfer): Transfer {
    current = found(table.change(id, change))
    board.changed()
    return current
  }

  val waitsForWifi: Boolean
    get() = wifi.holdsBack(current)

  fun mustNotWaitForWifi() {
    if (waitsForWifi) throw WifiNeededException()
  }

  fun show(phase: Phase, bytes: Long = current.done) = board.show(id, phase, bytes)

  private fun found(transfer: Transfer?) = transfer ?: throw CancellationException("the transfer is gone")
}
