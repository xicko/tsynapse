package expo.modules.tsynapsenative.aloud

import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.async
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Test

class OneReadingTest {
  private val scope = CoroutineScope(Dispatchers.Unconfined)
  private val one = OneReading(scope)

  private fun begin(number: Int, ending: CompletableDeferred<Ending>) = scope.async { one.begin(number) { ending.await() } }

  @Test
  fun `the next one ends the one before`() = runBlocking {
    val first = begin(1, CompletableDeferred())
    val text = CompletableDeferred<Ending>()
    val second = begin(2, text)
    assertEquals(Ending.Stopped, first.await())
    assertFalse(second.isCompleted)
    text.complete(Ending.Done)
    assertEquals(Ending.Done, second.await())
  }

  @Test
  fun `one that was stopped before it began never begins`() = runBlocking {
    one.stop(1)
    var hasBegun = false
    assertEquals(
      Ending.Stopped,
      one.begin(1) {
        hasBegun = true
        Ending.Done
      },
    )
    assertFalse(hasBegun)
    assertEquals(Ending.Done, one.begin(2) { Ending.Done })
  }

  @Test
  fun `stopping ends the one that reads`() = runBlocking {
    val reading = begin(1, CompletableDeferred())
    one.stop(1)
    assertEquals(Ending.Stopped, reading.await())
  }
}
