package expo.modules.tsynapsenative.wireless

import expo.modules.tsynapsenative.hub.HubReply
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.async
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.launch
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.advanceTimeBy
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import java.net.InetAddress

@OptIn(ExperimentalCoroutinesApi::class)
class PairingTest {
  private val own = InetAddress.getByName("192.0.2.10")
  private val other = InetAddress.getByName("192.0.2.11")
  private val windows = MutableSharedFlow<AnnouncedAdb>()
  private val sent = mutableListOf<Pair<Int, String>>()
  private var answer: suspend () -> HubReply<Unit> = { HubReply.Given(Unit) }
  private val pairing = Pairing(windows, { port, code ->
    sent += port to code
    answer()
  }, { setOf(own) })

  private fun looking(test: suspend TestScope.() -> Unit) = runTest(UnconfinedTestDispatcher()) {
    backgroundScope.launch { pairing.look() }
    test()
  }

  private suspend fun opens(port: Int, address: InetAddress = own) = windows.emit(AnnouncedAdb(listOf(address), port))

  private val problem: PairingProblem?
    get() = (pairing.step.value as PairingStep.Asking).problem

  @Test
  fun `asks for the code once this phone shows its window, and pairs with that port`() = looking {
    opens(41_000, other)
    assertEquals(PairingStep.Looking, pairing.step.value)
    pairing.send("012345")
    assertEquals("nothing is sent before there is a window", emptyList<Any>(), sent)
    opens(40_123)
    assertEquals(null, problem)
    pairing.send(" 012 345 ")
    assertEquals(listOf(40_123 to "012345"), sent)
    assertEquals(PairingStep.Paired, pairing.step.value)
  }

  @Test
  fun `a code that cannot be one is not sent, and each try asks again`() = looking {
    opens(40_123)
    pairing.send("12345")
    val first = pairing.step.value
    assertEquals(PairingProblem.NotSixDigits, problem)
    pairing.send("١٢٣٤٥٦")
    assertEquals(PairingProblem.NotSixDigits, problem)
    assertNotEquals("the field of the notification waits for a new one", first, pairing.step.value)
    assertEquals(emptyList<Any>(), sent)
  }

  @Test
  fun `says why it did not pair and takes the next code`() = looking {
    opens(40_123)
    answer = { HubReply.Refused(409, "The phone did not take this code.") }
    pairing.send("111111")
    assertEquals(PairingProblem.Refused("The phone did not take this code."), problem)
    answer = { HubReply.Away }
    pairing.send("222222")
    assertEquals(PairingProblem.HubAway, problem)
    answer = { HubReply.Given(Unit) }
    pairing.send("333333")
    assertEquals(PairingStep.Paired, pairing.step.value)
  }

  @Test
  fun `a window that was opened again is used with its new port`() = looking {
    opens(40_123)
    answer = { HubReply.Refused(409, null) }
    pairing.send("111111")
    opens(40_123)
    assertEquals(PairingProblem.Refused(null), problem)
    opens(40_999)
    assertEquals(null, problem)
    pairing.send("222222")
    assertEquals(40_999 to "222222", sent.last())
  }

  @Test
  fun `one code is sent at a time, also when a window opens meanwhile`() = looking {
    opens(40_123)
    val reply = CompletableDeferred<HubReply<Unit>>()
    answer = { reply.await() }
    backgroundScope.launch { pairing.send("111111") }
    opens(40_999)
    pairing.send("222222")
    assertEquals(PairingStep.Sending, pairing.step.value)
    reply.complete(HubReply.Given(Unit))
    assertEquals(listOf(40_123 to "111111"), sent)
    assertEquals(PairingStep.Paired, pairing.step.value)
  }

  @Test
  fun `a code on its way is waited for, also when the time is over`() = looking {
    val end = async { pairing.untilItEnds(1_000) }
    opens(40_123)
    val reply = CompletableDeferred<HubReply<Unit>>()
    answer = { reply.await() }
    backgroundScope.launch { pairing.send("111111") }
    advanceTimeBy(5_000)
    assertTrue(end.isActive)
    assertEquals("Android ends it before the answer came", PairingEnd.UNKNOWN, pairing.end)
    reply.complete(HubReply.Given(Unit))
    assertEquals(PairingEnd.PAIRED, end.await())
  }

  @Test
  fun `says that nobody was paired only when each code was refused`() = looking {
    opens(40_123)
    assertEquals(PairingEnd.NOBODY, pairing.untilItEnds(1_000))
    answer = { HubReply.Refused(409, null) }
    pairing.send("111111")
    assertEquals(PairingEnd.NOBODY, pairing.untilItEnds(1_000))
    answer = { HubReply.Away }
    pairing.send("222222")
    answer = { HubReply.Refused(409, null) }
    pairing.send("333333")
    assertEquals("one code has no answer", PairingEnd.UNKNOWN, pairing.untilItEnds(1_000))
  }
}
