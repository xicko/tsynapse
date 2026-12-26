package expo.modules.tsynapsenative.push

import expo.modules.tsynapsenative.logFailure
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

private val untilTheHubAnswers = listOf(2_000L, 5_000L, 15_000L)

internal class CatchUp(
  private val push: PushRegistration,
  private val lostMessages: LostMessages,
  scope: CoroutineScope,
  private val pauses: List<Long> = untilTheHubAnswers,
) {
  private val arrivals = Channel<Unit>(Channel.CONFLATED)

  init {
    scope.launch { for (arrival in arrivals) askUntilItIsThere() }
  }

  fun networkArrived() {
    arrivals.trySend(Unit)
  }

  suspend fun now(): Boolean {
    val registered = push.register()
    return lostMessages.bringBack() && registered
  }

  private suspend fun askUntilItIsThere() {
    for (pause in pauses) {
      delay(pause)
      arrivals.tryReceive()
      if (isDone()) return
    }
  }

  private suspend fun isDone(): Boolean = try {
    !(push.isDue || lostMessages.areDue) || now()
  } catch (cancelled: CancellationException) {
    throw cancelled
  } catch (failure: RuntimeException) {
    logFailure("catching up after a break", failure)
    false
  }
}
