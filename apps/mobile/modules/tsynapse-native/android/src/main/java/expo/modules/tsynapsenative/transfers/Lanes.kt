package expo.modules.tsynapsenative.transfers

private const val LARGE = 32L shl 20

internal class Lanes(
  private val all: Int = 3,
  private val forLarge: Int = 2,
  private val forDiscards: Int = 3,
) {
  fun next(waiting: List<Transfer>, running: List<Transfer>): List<Transfer> {
    val chosen = mutableListOf<Transfer>()
    for (transfer in waiting.sortedWith(compareBy({ it.isLarge }, { it.startedAt }, { it.id }))) {
      if (transfer.fitsBeside(running + chosen)) chosen += transfer
    }
    return chosen
  }

  private fun Transfer.fitsBeside(others: List<Transfer>): Boolean {
    val (discards, moving) = others.partition { it.state == State.CANCELLED }
    if (state == State.CANCELLED) return discards.size < forDiscards
    return moving.size < all && (!isLarge || moving.count { it.isLarge } < forLarge)
  }

  private val Transfer.isLarge: Boolean
    get() = size > LARGE
}
