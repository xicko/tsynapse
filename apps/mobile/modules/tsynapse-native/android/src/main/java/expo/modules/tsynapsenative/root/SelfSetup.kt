package expo.modules.tsynapsenative.root

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext
import java.util.concurrent.TimeUnit

private val untilNextTry = TimeUnit.DAYS.toMillis(1)
private val longAway = TimeUnit.DAYS.toMillis(7)

internal interface SetupPlaces {
  val build: String

  fun isWanted(step: SetupStep): Boolean

  fun isInPlace(step: SetupStep): Boolean

  fun commandFor(step: SetupStep): RootCommand

  fun wasAccepted(step: SetupStep)
}

internal class SelfSetup(
  private val root: RootAccess,
  private val memory: RootMemory,
  private val places: SetupPlaces,
  private val now: () -> Long = System::currentTimeMillis,
) {
  private val turn = Mutex()

  suspend fun check() = inTurn {
    if (root.isOn) repair(memory.setup)
  }

  suspend fun again() = inTurn {
    if (root.isOn) repair(SetupRecord())
  }

  suspend fun put(step: SetupStep): Boolean = inTurn {
    val before = memory.setup
    if (root.isOn) {
      repair(before.copy(inPlace = before.inPlace - step, leftAlone = before.leftAlone - step, failed = before.failed - step))
    }
    places.isInPlace(step)
  }

  private suspend fun <Answer> inTurn(work: suspend () -> Answer): Answer =
    withContext(Dispatchers.IO) { turn.withLock { work() } }

  private suspend fun repair(before: SetupRecord) {
    val wanted = SetupStep.entries.filter(places::isWanted)
    val (present, missing) = wanted.partition(places::isInPlace)
    val takenByHand = if (androidMayHaveChanged(before)) emptySet() else before.inPlace.intersect(missing.toSet())
    val leftAlone = before.leftAlone.intersect(missing.toSet()) + takenByHand
    val failed = before.failed.filterKeys { it in missing }.filterValues { places.build == before.build && isRecent(it) }
    val tried = tryAll(missing - leftAlone - failed.keys, before.inPlace)
    if (!root.isOn) return
    memory.setup = SetupRecord(
      build = places.build,
      lookedAt = now(),
      inPlace = present.toSet() + tried.filterValues { it }.keys,
      leftAlone = leftAlone,
      failed = failed + tried.filterValues { !it }.keys.associateWith { now() },
    )
  }

  private suspend fun tryAll(steps: List<SetupStep>, knownBefore: Set<SetupStep>): Map<SetupStep, Boolean> {
    var last: RootAnswer? = null
    return steps.associateWith { step ->
      if (last == RootAnswer.Silence || !root.isOn) return@associateWith false
      val answer = root.run(places.commandFor(step)).also { last = it }
      if (RootResult.of(answer) == RootResult.DONE) places.wasAccepted(step)
      places.isInPlace(step).also { if (it) memory.note(step.deed, if (step in knownBefore) REPAIRED else null) }
    }
  }

  private fun androidMayHaveChanged(before: SetupRecord): Boolean =
    before.build != places.build || now() - before.lookedAt !in 0..longAway

  private fun isRecent(at: Long): Boolean = now() - at in 0..<untilNextTry

  companion object {
    const val REPAIRED = "again"
  }
}
