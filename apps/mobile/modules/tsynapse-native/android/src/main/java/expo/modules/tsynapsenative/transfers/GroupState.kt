package expo.modules.tsynapsenative.transfers

private const val PARTS_OF_PLACE = 3

internal class GroupState(val group: SentGroup, val members: List<Transfer>) {
  private val unfinished = members.filter { it.state != State.FINISHED && it.state != State.CANCELLED }
  private val isUpload = members.firstOrNull()?.isUpload == true

  val finished: List<Transfer> = members.filter { it.state == State.FINISHED }
  val stopped: List<Transfer> = members.filter { it.state == State.STOPPED || it.state == State.NEEDS_FILE }

  val arrived: Int = if (isUpload) (group.count - unfinished.size).coerceAtLeast(0) else finished.size

  val isMoving: Boolean = members.any { it.isRunnable }

  val isComplete: Boolean
    get() = arrived >= group.count

  val isForThisPhone: Boolean = members.any { it.isForThisPhone }

  val bytesBeyond: Long = ((group.size ?: 0) - members.sumOf { it.size }).coerceAtLeast(0)

  val places: List<String>
    get() = finished.mapNotNull { it.savedIn }.map { it.split('/').take(PARTS_OF_PLACE).joinToString("/") }.distinct()
}

internal fun groupsAmong(transfers: List<Transfer>): Map<String, GroupState> =
  transfers.filter { it.group != null }.groupBy { it.entryKey }.mapValues { (_, members) ->
    GroupState(checkNotNull(members.first().group), members)
  }
