package expo.modules.tsynapsenative.transfers

import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.logInfo
import expo.modules.tsynapsenative.storage.TransferTable
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.CoroutineStart
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeoutOrNull
import java.util.concurrent.TimeUnit

private const val HANGING = 5_000L
private const val LAST_WORDS = 10_000L
private const val AFTER_CRASH = 30_000L

internal enum class Holder {
  SCREEN,
  JOB,
  WORKER,
}

internal interface Company {
  fun request()

  fun hurry()
}

internal class TransferEngine(
  private val table: TransferTable,
  private val board: TransferBoard,
  private val work: TransferWork,
  private val alarm: Alarm,
  private val hubUrl: () -> String?,
  private val scope: CoroutineScope,
  private val company: Company,
  private val inOrder: CoroutineDispatcher = Dispatchers.IO.limitedParallelism(1),
  private val lanes: Lanes = Lanes(),
  private val longestQuiet: Long = TimeUnit.MINUTES.toMillis(10),
  private val lookEvery: Long = 5_000,
) {
  private val holders = mutableSetOf<Holder>()
  private val runs = mutableMapOf<String, Job>()
  private val left = MutableStateFlow(0)
  private val busy = MutableStateFlow(0)

  val hasWork: Boolean
    get() = left.value > 0

  suspend fun add(transfer: Transfer) = inTurn {
    if (!table.add(transfer)) startAgain(transfer)
    fill()
  }

  suspend fun pause(ids: Collection<String>): List<Transfer> = inTurn { ids.mapNotNull(::pauseNow).also { fill() } }

  suspend fun pauseAll(): List<Transfer> = inTurn {
    workOfHub().filter { it.isRunnable }.mapNotNull { pauseNow(it.id) }.also { fill() }
  }

  suspend fun goOn(ids: Collection<String>) = inTurn {
    ids.forEach { id -> table.change(id) { if (it.state in canGoOn) it.goingOn() else it } }
    fill()
  }

  suspend fun change(id: String, change: (Transfer) -> Transfer): Transfer? = inTurn {
    val changed = table.change(id, change)
    end(id)
    fill()
    changed
  }

  suspend fun cancel(id: String) = inTurn {
    val known = table.find(id)
    if (known != null && known.isUpload && known.state == State.FINISHED) {
      table.remove(id)
    } else {
      table.change(id) { it.copy(state = State.CANCELLED) }
      end(id)
    }
    fill()
  }

  suspend fun look() = inTurn { fill() }

  fun hold(holder: Holder) = post {
    holders += holder
    if (holder == Holder.SCREEN) wakeNow()
    fill()
  }

  fun letGo(holder: Holder, mayAskAgain: Boolean = true) = post {
    if (!holders.remove(holder)) return@post
    if (mayAskAgain && !isAccompanied && workOfHub().any { it.isRunnable }) company.hurry()
    if (holders.isNotEmpty() || runs.isEmpty()) return@post
    logInfo("${runs.size} transfers wait until Android lets them go on")
    runs.values.forEach(Job::cancel)
  }

  fun wake() = post(::wakeNow)

  suspend fun workAs(holder: Holder): Boolean {
    val held = CompletableDeferred<Unit>()
    var isDone = false
    board.startWatching()
    hold(holder)
    post { held.complete(Unit) }
    try {
      held.await()
      while (!isDone && board.quietFor <= longestQuiet) {
        isDone = withTimeoutOrNull(lookEvery) { left.first { it == 0 } } != null
      }
      if (isDone) withTimeoutOrNull(LAST_WORDS) { busy.first { it == 0 } }
      return isDone
    } finally {
      letGo(holder, mayAskAgain = isDone)
    }
  }

  private val isAccompanied: Boolean
    get() = Holder.JOB in holders || Holder.WORKER in holders

  private fun workOfHub() = table.withWork(hubUrl().orEmpty())

  private fun wakeNow() {
    if (workOfHub().none { it.isRunnable }) return
    work.networkChanged()
    alarm.ring()
    endHangingRuns()
    scope.launch(inOrder) {
      delay(HANGING)
      endHangingRuns()
    }
    if (!isAccompanied) company.hurry()
  }

  private fun endHangingRuns() {
    val hanging = runs.filterKeys { board.hangsFor(it, HANGING) }.values
    if (hanging.isEmpty()) return
    logInfo("${hanging.size} transfers hang after a change of the network and start anew")
    hanging.forEach(Job::cancel)
  }

  private fun pauseNow(id: String): Transfer? {
    if (table.find(id)?.isRunnable != true) return null
    end(id)
    return table.change(id) { if (it.isRunnable) it.copy(state = State.PAUSED) else it }
  }

  private fun startAgain(transfer: Transfer) {
    val known = table.find(transfer.id) ?: return
    if (known.state == State.CANCELLED) {
      table.change(transfer.id) { transfer }
      end(transfer.id)
    } else if (known.state == State.PAUSED || known.state == State.STOPPED) {
      table.change(transfer.id) { it.goingOn() }
    }
  }

  private fun Transfer.goingOn() = copy(state = State.RUNNABLE, problem = null, detail = null)

  private fun fill() {
    val withWork = workOfHub()
    val ids = withWork.map { it.id }.toSet()
    left.value = withWork.count { it.isRunnable }
    board.changed()
    runs.filterKeys { it !in ids }.values.forEach(Job::cancel)
    if (hasWork && !isAccompanied) company.request()
    if (holders.isEmpty()) return
    val (running, waiting) = withWork.partition { it.id in runs }
    lanes.next(waiting, running).forEach { start(it.id) }
  }

  private fun start(id: String) {
    val run = scope.launch(Dispatchers.IO, CoroutineStart.LAZY) { attempt(id) }
    runs[id] = run
    busy.value = runs.size
    run.invokeOnCompletion {
      post {
        runs.remove(id, run)
        busy.value = runs.size
        board.clear(id)
        fill()
      }
    }
    run.start()
  }

  private suspend fun attempt(id: String) = try {
    work.run(id)
  } catch (failure: RuntimeException) {
    if (failure is CancellationException) throw failure
    logFailure("keeping the state of a transfer", failure)
    delay(AFTER_CRASH)
  }

  private fun end(id: String) {
    runs[id]?.cancel()
    board.clear(id)
  }

  private suspend fun <T> inTurn(act: () -> T): T = withContext(inOrder) { act() }

  private fun post(act: () -> Unit) {
    scope.launch(inOrder) {
      try {
        act()
      } catch (failure: RuntimeException) {
        logFailure("arranging the transfers", failure)
      }
    }
  }

  private companion object {
    val canGoOn = setOf(State.PAUSED, State.STOPPED)
  }
}
