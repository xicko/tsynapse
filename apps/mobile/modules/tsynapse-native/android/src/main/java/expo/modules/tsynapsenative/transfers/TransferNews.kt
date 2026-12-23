package expo.modules.tsynapsenative.transfers

import expo.modules.tsynapsenative.storage.ServiceSettings
import expo.modules.tsynapsenative.storage.TransferTable
import kotlinx.coroutines.channels.BufferOverflow
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.asSharedFlow

private const val MOST_TOLD = 64

internal class TransferNews(
  private val table: TransferTable,
  private val settings: ServiceSettings,
  private val outcomes: OutcomeNotice,
  private val tellLater: () -> Unit,
) {
  private val news = MutableSharedFlow<Ending>(extraBufferCapacity = MOST_TOLD, onBufferOverflow = BufferOverflow.DROP_OLDEST)
  private var lastTold: String? = null

  val told: SharedFlow<Ending> = news.asSharedFlow()

  fun hear(ending: Ending) {
    val group = ending.transfer.group
    if (group == null) {
      news.tryEmit(ending)
      return outcomes.tell(ending)
    }
    if (ending.outcome == Outcome.DROPPED || ending.outcome == Outcome.TOO_LATE) return
    if (table.isGroupMoving(ending.transfer)) return
    val state = GroupState(group, membersOf(ending.transfer))
    when {
      state.isMoving -> Unit
      state.isForThisPhone && !state.isComplete && state.stopped.isEmpty() -> tellLater()
      else -> tell(state, ending)
    }
  }

  private fun membersOf(ended: Transfer): List<Transfer> {
    val rows = table.together(ended)
    return if (rows.any { it.id == ended.id }) rows else rows + ended
  }

  fun tellIncomplete(hubUrl: String) {
    groupsAmong(table.ofHub(hubUrl)).values
      .filter { it.isForThisPhone && !it.isMoving && it.finished.isNotEmpty() }
      .forEach { if (isNews(it)) outcomes.tell(it) }
  }

  @Synchronized
  private fun tell(state: GroupState, ending: Ending) {
    val now = "${ending.transfer.entryKey} ${state.arrived} ${state.stopped.size}"
    if (now == lastTold) return
    lastTold = now
    if (state.isComplete) news.tryEmit(ending)
    if (!state.isForThisPhone || isNews(state)) outcomes.tell(state)
  }

  private fun isNews(state: GroupState): Boolean =
    settings.rememberToldGroup("${state.group.key} ${state.arrived} ${state.stopped.size}")
}
