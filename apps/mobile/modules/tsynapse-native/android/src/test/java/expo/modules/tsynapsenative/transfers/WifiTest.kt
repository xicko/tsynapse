package expo.modules.tsynapsenative.transfers

import expo.modules.tsynapsenative.testing.FakeFileHub
import expo.modules.tsynapsenative.testing.TestHub.Companion.silence
import expo.modules.tsynapsenative.testing.waitUntil
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.async
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.SocketPolicy
import okio.Buffer
import org.junit.After
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.util.concurrent.TimeUnit

@RunWith(RobolectricTestRunner::class)
class WifiTest {
  private val test = TransfersFixture()
  private val hub = test.hub
  private val large = bytes(4_500)
  private val small = bytes(1_500)

  private val engine: TransferEngine
    get() = test.transfers.engine

  @After
  fun close() = test.close()

  private fun waitForWifi(id: String) =
    waitUntil("$id waits for Wi-Fi") { test.phaseOf(id) == Phase.WAITING_FOR_WIFI }

  private fun hangAtChunk(number: Int, keeping: Int = 0): CompletableDeferred<Unit> {
    val hangs = CompletableDeferred<Unit>()
    hub.before = { request ->
      if (request.method == "PATCH" && hub.sizesOfChunks.size == number - 1 && !hangs.isCompleted) {
        hub.uploads.values.last().received.write(request.body.readByteArray(keeping.toLong()))
        hangs.complete(Unit)
        silence()
      } else {
        null
      }
    }
    return hangs
  }

  @Test
  fun `a large file waits on mobile data and a small one overtakes it`() {
    test.isMetered = true
    test.hold()
    test.upload("film.mp4", large)
    waitForWifi("film.mp4")
    test.upload("photo.jpg", small)
    assertEquals(Outcome.SENT, test.waitForEnd("photo.jpg"))
    assertEquals(Phase.WAITING_FOR_WIFI, test.phaseOf("film.mp4"))
    assertEquals(State.RUNNABLE, test.find("film.mp4")?.state)
    assertTrue(hub.content("film.mp4") == null)
    test.isMetered = false
    assertEquals(Outcome.SENT, test.waitForEnd("film.mp4"))
    assertArrayEquals(large, hub.content("film.mp4"))
  }

  @Test
  fun `asks Android for a job with Wi-Fi and lets the other one end`() = runBlocking {
    test.isMetered = true
    test.upload("film.mp4", large)
    assertTrue(Need.WIFI in test.company.requests)
    assertFalse(Need.NETWORK in test.company.requests)
    withTimeout(1_000) { assertTrue(engine.workAs(Holder.JOB)) }
    assertFalse(engine.hasWorkFor(Holder.JOB))
    assertTrue(engine.hasWorkFor(Holder.WIFI_JOB))
    test.isMetered = false
    withTimeout(5_000) { assertTrue(engine.workAs(Holder.WIFI_JOB)) }
    assertArrayEquals(large, hub.content("film.mp4"))
  }

  @Test
  fun `the job with Wi-Fi stays until Android stops it, so that it comes back at once`() = runBlocking {
    val hangs = hangAtChunk(2)
    test.upload("film.mp4", large)
    val job = async(Dispatchers.Default) { engine.workAs(Holder.WIFI_JOB) }
    hangs.await()
    test.isMetered = true
    waitForWifi("film.mp4")
    Thread.sleep(100)
    assertTrue(job.isActive)
    job.cancel()
    assertTrue(engine.hasWorkFor(Holder.WIFI_JOB))
  }

  @Test
  fun `the rest that may use mobile data gets a job when the one with Wi-Fi is stopped`() = runBlocking {
    val hangs = hangAtChunk(4)
    test.upload("film.mp4", large)
    val job = async(Dispatchers.Default) { engine.workAs(Holder.WIFI_JOB) }
    hangs.await()
    test.company.requests.clear()
    test.isMetered = true
    job.cancel()
    waitUntil("Android is asked") { test.company.requests.distinct() == listOf(Need.NETWORK) }
    withTimeout(5_000) { assertTrue(engine.workAs(Holder.JOB)) }
    assertArrayEquals(large, hub.content("film.mp4"))
  }

  @Test
  fun `a chunk that is cut goes on at the byte that the hub names`() {
    val hangs = hangAtChunk(2, keeping = 400)
    test.hold()
    test.upload("film.mp4", large)
    runBlocking { hangs.await() }
    test.isMetered = true
    waitUntil("the row knows what arrived") { test.find("film.mp4")?.done == 1_400L }
    waitForWifi("film.mp4")
    assertEquals(2, hub.calls("PATCH").size)
    test.isMetered = false
    assertEquals(Outcome.SENT, test.waitForEnd("film.mp4"))
    assertArrayEquals(large, hub.content("film.mp4"))
  }

  @Test
  fun `goes on over mobile data when the cut shows that little is left`() {
    val hangs = hangAtChunk(3, keeping = 600)
    test.hold()
    test.upload("film.mp4", large)
    runBlocking { hangs.await() }
    test.isMetered = true
    assertEquals(Outcome.SENT, test.waitForEnd("film.mp4"))
    assertArrayEquals(large, hub.content("film.mp4"))
  }

  @Test
  fun `a download that is cut keeps what arrived`() {
    hub.before = { request ->
      if (request.path.orEmpty().endsWith("/content") && request.getHeader("Range") == null) {
        MockResponse().setBody(Buffer().write(large)).throttleBody(1_200, 800, TimeUnit.MILLISECONDS)
      } else {
        null
      }
    }
    test.hold()
    val id = test.download("f1", large)
    waitUntil("a part arrived") { test.transfers.now().single().shown.bytes >= 1_200 }
    test.isMetered = true
    waitForWifi(id)
    val kept = checkNotNull(test.find(id)).done
    assertTrue("$kept bytes are kept", kept in 1_200..2_499)
    assertEquals(kept, test.part(id).length())
    test.isMetered = false
    assertEquals(Outcome.DOWNLOADED, test.waitForEnd(id))
    assertArrayEquals(large, test.downloaded(id)?.readBytes())
  }

  @Test
  fun `mobile data can be allowed for one file and for all`() {
    test.isMetered = true
    test.hold()
    listOf("a.mp4", "b.mp4", "c.mp4").forEach { test.upload(it, large) }
    waitForWifi("c.mp4")
    runBlocking { test.transfers.act(TransferAction.USE_MOBILE_DATA, listOf("b.mp4")) }
    assertEquals(Outcome.SENT, test.waitForEnd("b.mp4"))
    assertEquals(Phase.WAITING_FOR_WIFI, test.phaseOf("a.mp4"))
    test.settings.largeFilesOverMobileData = true
    test.transfers.look()
    assertEquals(Outcome.SENT, test.waitForEnd("a.mp4"))
    assertEquals(Outcome.SENT, test.waitForEnd("c.mp4"))
  }

  @Test
  fun `a direct upload that must start again at the hub waits as well`() {
    val computer = FakeFileHub(receiverKey = "receiver-key")
    hub.introduces = computer
    val broken = MockResponse().setSocketPolicy(SocketPolicy.DISCONNECT_AT_START)
    computer.before = { if (computer.sizesOfChunks.size == 3) broken else null }
    hub.before = {
      if (computer.sizesOfChunks.size == 3) test.isMetered = true
      null
    }
    test.hold()
    test.upload("film.mp4", large, Recipient("computer-1", "Desk"))
    waitForWifi("film.mp4")
    assertEquals(3_000, computer.content("film.mp4")?.size)
    assertEquals(Way.HUB, test.find("film.mp4")?.way)
    assertTrue(hub.sizesOfChunks.isEmpty())
    hub.before = { null }
    test.isMetered = false
    assertEquals(Outcome.SENT, test.waitForEnd("film.mp4"))
    assertArrayEquals(large, hub.content("film.mp4"))
    computer.close()
  }

  @Test
  fun `can be paused, continued and cancelled while it waits`() = runBlocking {
    test.isMetered = true
    test.hold()
    test.upload("film.mp4", large)
    waitForWifi("film.mp4")
    engine.pause(listOf("film.mp4"))
    assertEquals(State.PAUSED, test.find("film.mp4")?.state)
    assertFalse(engine.hasWorkFor(Holder.WIFI_JOB))
    engine.goOn(listOf("film.mp4"))
    waitForWifi("film.mp4")
    engine.cancel(listOf("film.mp4"))
    waitUntil("it is gone") { test.find("film.mp4") == null }
  }
}
