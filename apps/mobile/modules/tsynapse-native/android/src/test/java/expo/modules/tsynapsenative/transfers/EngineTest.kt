package expo.modules.tsynapsenative.transfers

import expo.modules.tsynapsenative.testing.TestHub.Companion.problem
import expo.modules.tsynapsenative.testing.TestHub.Companion.silence
import expo.modules.tsynapsenative.testing.waitUntil
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.async
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class EngineTest {
  private val test = TransfersFixture()
  private val hub = test.hub
  private val content = bytes(4_500)

  private val engine: TransferEngine
    get() = test.transfers.engine

  @After
  fun close() = test.close()

  @Test
  fun `asks Android for time and moves nothing before it has it`() {
    test.upload("video.mp4", content)
    waitUntil("Android is asked") { Need.NETWORK in test.company.requests }
    Thread.sleep(50)
    assertTrue(hub.calls.isEmpty())
    runBlocking { withTimeout(5_000) { assertTrue(engine.workAs(Holder.JOB)) } }
    assertEquals(content.size, hub.content("video.mp4")?.size)
  }

  @Test
  fun `a job without work ends at once`() = runBlocking {
    withTimeout(1_000) { assertTrue(engine.workAs(Holder.JOB)) }
  }

  @Test
  fun `stops when nothing holds the app awake and goes on with the next holder`() {
    hub.before = { if (it.method == "PATCH" && hub.sizesOfChunks.size == 2) problem(503) else null }
    test.hold()
    test.upload("video.mp4", content)
    waitUntil("two chunks arrived") { test.find("video.mp4")?.done == 2_000L }
    engine.letGo(Holder.SCREEN)
    waitUntil("it waits") { test.phaseOf("video.mp4") == Phase.QUEUED }
    val asked = hub.calls.size
    Thread.sleep(100)
    assertEquals(asked, hub.calls.size)
    hub.before = { null }
    runBlocking { withTimeout(5_000) { assertTrue(engine.workAs(Holder.WORKER)) } }
    assertEquals(content.size, hub.content("video.mp4")?.size)
  }

  @Test
  fun `a job ends when the last transfer is paused`() = runBlocking {
    hub.before = { if (it.method == "PATCH") problem(503) else null }
    test.upload("video.mp4", content)
    val job = async(Dispatchers.Default) { engine.workAs(Holder.JOB) }
    waitUntil("it waits for the hub") { test.phaseOf("video.mp4") == Phase.WAITING }
    assertFalse(job.isCompleted)
    assertEquals(listOf("video.mp4"), engine.pauseAll().map { it.id })
    withTimeout(5_000) { assertTrue(job.await()) }
    assertEquals(State.PAUSED, test.find("video.mp4")?.state)
  }

  @Test
  fun `asks Android again when the app comes to the front`() {
    hub.before = { if (it.method == "PATCH") problem(503) else null }
    test.upload("video.mp4", content)
    test.transfers.appIsInFront(true)
    waitUntil("Android is asked again") { test.company.hurries == listOf(Need.NETWORK, Need.WIFI) }
    waitUntil("it waits for the hub") { test.phaseOf("video.mp4") == Phase.WAITING }
  }

  @Test
  fun `starts anew what hangs after the network changed`() {
    val isSilent = CompletableDeferred<Unit>()
    hub.before = {
      if (it.method == "PATCH" && isSilent.complete(Unit)) silence() else null
    }
    test.hold()
    test.upload("video.mp4", content)
    runBlocking { isSilent.await() }
    engine.wake()
    test.waitForEnd("video.mp4")
    assertEquals(content.size, hub.content("video.mp4")?.size)
  }
}
