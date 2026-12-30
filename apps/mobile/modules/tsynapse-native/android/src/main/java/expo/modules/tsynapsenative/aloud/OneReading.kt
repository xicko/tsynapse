package expo.modules.tsynapsenative.aloud

import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.CoroutineStart
import kotlinx.coroutines.Deferred
import kotlinx.coroutines.async
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.ensureActive

internal class OneReading(private val scope: CoroutineScope) {
  private var current: Deferred<Ending>? = null
  private var stopped = 0

  suspend fun begin(number: Int, read: suspend () -> Ending): Ending {
    val reading = take(number, read) ?: return Ending.Stopped
    return try {
      reading.await()
    } catch (_: CancellationException) {
      currentCoroutineContext().ensureActive()
      Ending.Stopped
    }
  }

  @Synchronized
  fun stop(upTo: Int) {
    stopped = maxOf(stopped, upTo)
    current?.cancel()
    current = null
  }

  @Synchronized
  private fun take(number: Int, read: suspend () -> Ending): Deferred<Ending>? {
    if (number <= stopped) return null
    stop(number - 1)
    return scope.async(start = CoroutineStart.LAZY) { read() }.also {
      current = it
      it.start()
    }
  }
}
