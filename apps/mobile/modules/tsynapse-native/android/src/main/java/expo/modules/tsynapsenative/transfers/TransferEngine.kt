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

internal enum class Need(val jobId: Int, val workName: String) {
  NETWORK(1, "transfers"),
  WIFI(2, "transfers-over-wifi"),
}

internal enum class Holder(val need: Need?) {
  SCREEN(null),
  JOB(Need.NETWORK),
  WORKER(Need.NETWORK),
  WIFI_JOB(Need.WIFI),
  WIFI_WORKER(Need.WIFI),
  INBOX(null),
}

internal interface Company {
  fun request(need: Need)

  fun hurry(need: Need)
}

internal class TransferEngine(
  private val table: TransferTable,
  private val board: TransferBoard,
  private val work: TransferWork,
  private val alarm: Alarm,
  private val wifi: WifiRule,
  private val lastStop: LastStop,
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
  private val cut = mutableSetOf<String>()
  private val looks = mutableSetOf<String>()
  private val runnable = MutableStateFlow(0)
  private val mayMove = MutableStateFlow(0)
  private val busy = MutableStateFlow(0)
  private var heldBack = emptySet<String>()
  private var hasBegun = false
  private var nextFill: Job? = null

  @Volatile
  private var large = 0

  val isMoving: Boolean
    get() = busy.value > 0

  fun hasWorkFor(holder: Holder): Boolean = if (holder.need == Need.WIFI) large > 0 else mayMove.value > 0

  suspend fun add(transfers: List<Transfer>) = inTurn {
    transfers.forEach { if (!table.add(it)) startAgain(it) }
    fillSoon()
  }.join()

  suspend fun pause(ids: Collection<String>): List<Transfer> = inTurn { ids.mapNotNull(::pauseNow).also { fill() } }

  suspend fun pauseAll(): List<Transfer> = inTurn {
    workOfHub().filter { it.isRunnable }.mapNotNull { pauseNow(it.id) }.also { fill() }
  }

  suspend fun stopAsTheOwnerDid() = inTurn {
    pauseBecauseOfStop()
    fill()
  }

  suspend fun useMobileData(ids: Collection<String>) = inTurn {
    ids.forEach { id -> table.change(id) { it.copy(usesMobileData = true) } }
    fill()
  }

  suspend fun goOn(ids: Collection<String>) = inTurn {
    ids.forEach { id -> table.change(id) { if (it.state in canGoOn) it.goingOn() else it } }
    fill()
  }

  suspend fun change(ids: Collection<String>, change: (Transfer) -> Transfer) = inTurn {
    ids.forEach { id ->
      table.change(id, change)
      end(id)
    }
    fill()
  }

  suspend fun cancel(ids: Collection<String>) = inTurn {
    ids.forEach(::cancelNow)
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
    survey()
    cutHeldBack()
    missing().forEach { need ->
      if (mayAskAgain) {
        company.hurry(need)
      } else if (need != holder.need) {
        company.request(need)
      }
    }
    val moving = runs.filterKeys { it !in looks && it !in cut }
    if (holders.isNotEmpty() || moving.isEmpty()) return@post
    logInfo("${moving.size} transfers wait until Android lets them go on")
    moving.values.forEach(Job::cancel)
  }

  fun wake() = post(::wakeNow)

  suspend fun workAs(holder: Holder): Boolean {
    val held = CompletableDeferred<Unit>()
    val left = if (holder.need == Need.WIFI) runnable else mayMove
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
    get() = holders.any { it.need != null }

  private fun missing(): List<Need> = buildList {
    if (mayMove.value > 0 && !isAccompanied) add(Need.NETWORK)
    if (large > 0 && holders.none { it.need == Need.WIFI }) add(Need.WIFI)
  }

  private fun workOfHub() = table.withWork(hubUrl().orEmpty())

  private fun wakeNow() {
    survey()
    if (runnable.value == 0) return
    work.networkChanged()
    alarm.ring()
    endHangingRuns()
    scope.launch(inOrder) {
      delay(HANGING)
      endHangingRuns()
    }
    missing().forEach(company::hurry)
  }

  private fun endHangingRuns() {
    val hanging = runs.filterKeys { board.hangsFor(it, HANGING) }.values
    if (hanging.isEmpty()) return
    logInfo("${hanging.size} transfers hang after a change of the network and start anew")
    hanging.forEach(Job::cancel)
  }

  private fun cancelNow(id: String) {
    val known = table.find(id) ?: return
    if (known.isUpload && known.state == State.FINISHED) return table.remove(id)
    table.change(id) { it.copy(state = State.CANCELLED) }
    end(id)
  }

  private fun pauseNow(id: String, reason: Problem? = null): Transfer? {
    if (table.find(id)?.isRunnable != true) return null
    end(id)
    return table.change(id) { if (it.isRunnable) it.copy(state = State.PAUSED, problem = reason) else it }
  }

  private fun pauseBecauseOfStop() {
    val paused = table.all().mapNotNull { pauseNow(it.id, Problem.APP_STOPPED) }
    logInfo("the owner stopped the app, so ${paused.size} transfers are paused")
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

  private fun survey(): List<Transfer> {
    val withWork = workOfHub()
    wifi.measure(withWork)
    val concerned = withWork.filter(wifi::concerns)
    val waiting = wifi.heldBack(concerned)
    large = concerned.size
    heldBack = waiting.map { it.id }.toSet()
    runnable.value = withWork.count { it.isRunnable }
    mayMove.value = runnable.value - waiting.size
    board.holdBack(waiting)
    return withWork
  }

  private fun fill() {
    val withWork = survey()
    val ids = withWork.map { it.id }.toSet()
    runs.filterKeys { it !in ids || (it in looks && it !in heldBack) }.values.forEach(Job::cancel)
    cutHeldBack()
    missing().forEach(company::request)
    if (holders.isEmpty()) return
    val (running, waiting) = withWork.partition { it.id in runs }
    val next = lanes.next(waiting.filter { it.id !in heldBack }, running.filter { it.id !in looks })
    next.forEach { start(it.id, work::run) }
  }

  private fun fillSoon(): Job = nextFill ?: arrange {
    nextFill = null
    fill()
  }.also { nextFill = it }

  private fun cutHeldBack() {
    val moving = runs.filterKeys { it in heldBack && it !in looks && it !in cut }
    if (moving.isEmpty()) return
    logInfo("${moving.size} large transfers wait for Wi-Fi")
    cut += moving.keys
    moving.values.forEach(Job::cancel)
  }

  private fun start(id: String, act: suspend (String) -> Unit) {
    val run = scope.launch(Dispatchers.IO, CoroutineStart.LAZY) { attempt(id, act) }
    runs[id] = run
    busy.value = runs.size
    run.invokeOnCompletion { post { ended(id, run) } }
    run.start()
  }

  private fun ended(id: String, run: Job) {
    runs.remove(id, run)
    looks -= id
    board.clear(id)
    if (cut.remove(id) && table.find(id)?.let(wifi::holdsBack) == true) {
      looks += id
      start(id, work::lookHowFar)
    }
    busy.value = runs.size
    fill()
  }

  private suspend fun attempt(id: String, act: suspend (String) -> Unit) = try {
    act(id)
  } catch (failure: RuntimeException) {
    if (failure is CancellationException) throw failure
    logFailure("keeping the state of a transfer", failure)
    delay(AFTER_CRASH)
  }

  private fun end(id: String) {
    runs[id]?.cancel()
    board.clear(id)
  }

  private fun beginOnce() {
    if (hasBegun) return
    hasBegun = true
    lastStop.whenNew(::pauseBecauseOfStop)
  }

  private suspend fun <T> inTurn(act: () -> T): T = withContext(inOrder) {
    beginOnce()
    act()
  }

  private fun post(act: () -> Unit) {
    arrange(act)
  }

  private fun arrange(act: () -> Unit): Job = scope.launch(inOrder) {
    try {
      beginOnce()
      act()
    } catch (failure: RuntimeException) {
      logFailure("arranging the transfers", failure)
    }
  }

  private companion object {
    val canGoOn = setOf(State.PAUSED, State.STOPPED)
  }
}
