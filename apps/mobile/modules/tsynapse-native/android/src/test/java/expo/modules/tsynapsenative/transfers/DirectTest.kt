package expo.modules.tsynapsenative.transfers

import expo.modules.tsynapsenative.testing.FakeFileHub
import expo.modules.tsynapsenative.testing.TestHub.Companion.problem
import expo.modules.tsynapsenative.testing.waitUntil
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.SocketPolicy
import org.junit.After
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.util.concurrent.atomic.AtomicInteger
import kotlinx.coroutines.runBlocking

private val desk = Recipient("computer-1", "Desk")

@RunWith(RobolectricTestRunner::class)
class DirectTest {
  private val test = TransfersFixture()
  private val hub = test.hub
  private val computer = FakeFileHub(receiverKey = "receiver-key")
  private val content = bytes(4_500)

  init {
    hub.introduces = computer
  }

  @After
  fun close() {
    computer.close()
    test.close()
  }

  private fun lose() = MockResponse().setSocketPolicy(SocketPolicy.DISCONNECT_AT_START)

  @Test
  fun `sends straight to the computer`() {
    test.hold()
    val id = test.upload("video.mp4", content, desk)
    assertEquals(Outcome.SENT, test.waitForEnd(id))
    assertArrayEquals(content, computer.content(id))
    assertTrue(hub.uploads.isEmpty())
    assertEquals(Way.DIRECT, test.find(id)?.way)
    assertEquals(State.FINISHED, test.find(id)?.state)
  }

  @Test
  fun `goes on straight after the phone lost its network for a while`() {
    val questions = AtomicInteger()
    val loseSome = { if (computer.sizesOfChunks.size == 2 && questions.incrementAndGet() < 12) lose() else null }
    computer.before = { loseSome() }
    hub.before = { loseSome() }
    test.hold()
    val id = test.upload("video.mp4", content, desk)
    assertEquals(Outcome.SENT, test.waitForEnd(id))
    assertArrayEquals(content, computer.content(id))
    assertTrue(hub.uploads.isEmpty())
    assertTrue(hub.calls("POST /api/v1/upload-introductions").size > 1)
  }

  @Test
  fun `takes the way over the hub at once when the owner says so`() {
    computer.before = { if (computer.sizesOfChunks.size == 2) problem(503) else null }
    hub.before = {
      if (it.path.orEmpty().endsWith("introductions") && computer.sizesOfChunks.size == 2) problem(503) else null
    }
    test.hold()
    val id = test.upload("video.mp4", content, desk)
    waitUntil("it waits for the computer") { test.phaseOf(id) == Phase.WAITING && test.find(id)?.done == 2_000L }
    runBlocking { test.transfers.takeTheHub(listOf(id)) }
    assertEquals(Outcome.SENT, test.waitForEnd(id))
    assertArrayEquals(content, hub.content(id))
  }

  @Test
  fun `takes the way over the hub when the computer cannot be reached`() {
    computer.before = { problem(503) }
    test.hold()
    val id = test.upload("video.mp4", content, desk)
    assertEquals(Outcome.SENT, test.waitForEnd(id))
    assertArrayEquals(content, hub.content(id))
    assertEquals(Way.HUB, test.find(id)?.way)
  }

  @Test
  fun `takes the way over the hub when the hub cannot introduce`() {
    hub.introduces = null
    test.hold()
    val id = test.upload("video.mp4", content, desk)
    assertEquals(Outcome.SENT, test.waitForEnd(id))
    assertArrayEquals(content, hub.content(id))
  }

  @Test
  fun `sends nothing to something else that answers`() {
    computer.answersWith = "another-key"
    test.hold()
    val id = test.upload("video.mp4", content, desk)
    assertEquals(Outcome.SENT, test.waitForEnd(id))
    assertTrue(computer.calls("PATCH").isEmpty())
    assertArrayEquals(content, hub.content(id))
  }

  @Test
  fun `cancels on the computer`() {
    computer.before = { if (it.method == "PATCH" && computer.sizesOfChunks.size == 2) problem(503) else null }
    test.hold()
    val id = test.upload("video.mp4", content, desk)
    waitUntil("two chunks arrived") { test.find(id)?.done == 2_000L }
    runBlocking { test.transfers.engine.cancel(listOf(id)) }
    waitUntil("the computer threw it away") { computer.uploads.isEmpty() && test.find(id) == null }
    assertNull(hub.content(id))
  }
}
