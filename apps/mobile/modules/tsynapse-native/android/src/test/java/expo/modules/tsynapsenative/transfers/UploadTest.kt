package expo.modules.tsynapsenative.transfers

import android.net.Uri
import expo.modules.tsynapsenative.testing.TestHub.Companion.problem
import expo.modules.tsynapsenative.testing.hashOf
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
import java.io.File
import java.util.concurrent.atomic.AtomicInteger
import kotlinx.coroutines.runBlocking

@RunWith(RobolectricTestRunner::class)
class UploadTest {
  private val test = TransfersFixture()
  private val hub = test.hub
  private val content = bytes(4_500)

  @After
  fun close() = test.close()

  private fun stopAfterChunks(count: Int) {
    val chunks = AtomicInteger()
    hub.before = { if (it.method == "PATCH" && chunks.incrementAndGet() > count) problem(503) else null }
  }

  private fun choose(chosen: Chosen) = runBlocking { test.transfers.choose("video.mp4", chosen) }

  @Test
  fun `sends a file in chunks and gives it back`() {
    test.hold()
    test.upload("video.mp4", content)
    assertEquals(Outcome.SENT, test.waitForEnd("video.mp4"))
    assertArrayEquals(content, hub.content("video.mp4"))
    assertEquals(listOf(1_000, 1_000, 1_000, 1_000, 500), hub.sizesOfChunks.toList())
    waitUntil("nothing is left") { test.find("video.mp4") == null && test.accessible().isEmpty() }
  }

  @Test
  fun `sends an empty file`() {
    test.hold()
    test.upload("empty.txt", ByteArray(0))
    assertEquals(Outcome.SENT, test.waitForEnd("empty.txt"))
    assertArrayEquals(ByteArray(0), hub.content("empty.txt"))
  }

  @Test
  fun `goes on where it stopped after the process ended`() {
    stopAfterChunks(2)
    test.hold()
    test.upload("video.mp4", content)
    waitUntil("two chunks arrived") { test.find("video.mp4")?.done == 2_000L }
    test.killProcess()
    hub.before = { null }
    test.hold()
    assertEquals(Outcome.SENT, test.waitForEnd("video.mp4"))
    assertArrayEquals(content, hub.content("video.mp4"))
    assertEquals(5, hub.sizesOfChunks.size)
    assertEquals(1, hub.calls("POST /api/v1/uploads").size)
  }

  @Test
  fun `asks the hub where it is when a chunk breaks off`() {
    hub.mostPerChunk = 1 shl 20
    hub.before = { null.also { _ -> hub.cutsNextBody = it.path == "/api/v1/uploads" } }
    val large = bytes(3 shl 20)
    test.hold()
    test.upload("video.mp4", large)
    assertEquals(Outcome.SENT, test.waitForEnd("video.mp4"))
    assertEquals(hashOf(large), hashOf(checkNotNull(hub.content("video.mp4"))))
  }

  @Test
  fun `does not send again what arrived when only the answer is lost`() {
    val lost = AtomicInteger()
    hub.before = { request ->
      if (request.method == "PATCH" && lost.getAndIncrement() == 1) {
        hub.uploads.getValue("upload-1").received.write(request.body.readByteArray())
        MockResponse().setSocketPolicy(SocketPolicy.DISCONNECT_AFTER_REQUEST)
      } else {
        null
      }
    }
    test.hold()
    test.upload("video.mp4", content)
    assertEquals(Outcome.SENT, test.waitForEnd("video.mp4"))
    assertArrayEquals(content, hub.content("video.mp4"))
    assertEquals(4, hub.sizesOfChunks.size)
  }

  @Test
  fun `creates one upload when the answer to the first question is lost`() {
    val lost = AtomicInteger()
    hub.before = {
      if (it.path == "/api/v1/uploads" && lost.getAndIncrement() == 0) {
        hub.create(checkNotNull(it.getHeader("Idempotency-Key")), "video.mp4", 4_500, hashOf(content))
        MockResponse().setSocketPolicy(SocketPolicy.DISCONNECT_AFTER_REQUEST)
      } else {
        null
      }
    }
    test.hold()
    test.upload("video.mp4", content)
    assertEquals(Outcome.SENT, test.waitForEnd("video.mp4"))
    assertEquals(1, hub.uploads.size)
  }

  @Test
  fun `stops when the hub is full and goes on when there is room`() {
    hub.before = { if (it.method == "PATCH") problem(507) else null }
    test.hold()
    test.upload("video.mp4", content)
    assertEquals(Outcome.STOPPED, test.waitForEnd("video.mp4"))
    assertEquals(Problem.HUB_FULL, test.find("video.mp4")?.problem)
    hub.before = { null }
    runBlocking { test.transfers.engine.goOn(listOf("video.mp4")) }
    waitUntil("it is sent") { test.endings.last().outcome == Outcome.SENT }
    assertArrayEquals(content, hub.content("video.mp4"))
  }

  @Test
  fun `starts from the first byte when the hub threw the upload away`() {
    stopAfterChunks(2)
    test.hold()
    test.upload("video.mp4", content)
    waitUntil("two chunks arrived") { test.find("video.mp4")?.done == 2_000L }
    hub.lose("upload-1")
    hub.before = { null }
    assertEquals(Outcome.STOPPED, test.waitForEnd("video.mp4"))
    val stopped = checkNotNull(test.find("video.mp4"))
    assertEquals(Problem.GONE, stopped.problem)
    assertEquals(0L, stopped.done)
    runBlocking { test.transfers.engine.goOn(listOf("video.mp4")) }
    waitUntil("it is sent") { test.endings.last().outcome == Outcome.SENT }
    assertArrayEquals(content, hub.content("video.mp4"))
  }

  @Test
  fun `asks for the file again when it changed and throws away what arrived`() {
    stopAfterChunks(2)
    test.hold()
    test.upload("video.mp4", content)
    waitUntil("two chunks arrived") { test.find("video.mp4")?.done == 2_000L }
    test.killProcess()
    test.provider.stored.getValue("video.mp4").modifiedAt = 2_000
    hub.before = { null }
    test.hold()
    assertEquals(Outcome.STOPPED, test.waitForEnd("video.mp4"))
    val stopped = checkNotNull(test.find("video.mp4"))
    assertEquals(Problem.FILE_CHANGED, stopped.problem)
    assertNull(stopped.source)
    waitUntil("the hub threw it away") { hub.uploads.isEmpty() && test.table.all().size == 1 }
    assertTrue(test.accessible().isEmpty())

    val changed = bytes(3_000).reversedArray()
    choose(test.store("other.mp4", changed))
    waitUntil("the other file is sent") { test.endings.last().outcome == Outcome.SENT }
    assertArrayEquals(changed, hub.content("other.mp4"))
  }

  @Test
  fun `goes on with the same file after it was chosen again and refuses another one`() {
    stopAfterChunks(2)
    test.hold()
    test.upload("video.mp4", content)
    waitUntil("two chunks arrived") { test.find("video.mp4")?.done == 2_000L }
    runBlocking { test.transfers.engine.pause(listOf("video.mp4")) }
    choose(test.store("other.mp4", bytes(4_500).reversedArray()))
    hub.before = { null }
    test.waitForState("video.mp4", State.NEEDS_FILE)
    assertEquals(Problem.ANOTHER_FILE, test.find("video.mp4")?.problem)
    assertEquals(Outcome.STOPPED, test.waitForEnd("video.mp4"))
    choose(test.store("short.mp4", bytes(10)))
    assertEquals(State.NEEDS_FILE, test.find("video.mp4")?.state)
    assertTrue(test.accessible().isEmpty())

    choose(test.store("video.mp4", content))
    waitUntil("it is sent") { test.endings.last().outcome == Outcome.SENT }
    assertArrayEquals(content, hub.content("video.mp4"))
    assertEquals(1, hub.calls("POST /api/v1/uploads").size)
  }

  @Test
  fun `reads a copy when the permission does not last and deletes it afterwards`() {
    stopAfterChunks(1)
    val chosen = test.store("video.mp4", content).copy(lasts = false)
    runBlocking { test.transfers.upload("video.mp4", chosen, Delivery(keepSeconds = 3_600)) }
    val copy = File(checkNotNull(Uri.parse(test.find("video.mp4")?.source?.uri).path))
    assertArrayEquals(content, copy.readBytes())
    assertTrue(test.accessible().isEmpty())
    hub.before = { null }
    test.hold()
    assertEquals(Outcome.SENT, test.waitForEnd("video.mp4"))
    waitUntil("the copy is gone") { !copy.exists() }
  }

  @Test
  fun `cancels at the hub and says when that was too late`() {
    stopAfterChunks(2)
    test.hold()
    test.upload("video.mp4", content)
    waitUntil("two chunks arrived") { test.find("video.mp4")?.done == 2_000L }
    runBlocking { test.transfers.engine.cancel(listOf("video.mp4")) }
    assertTrue(test.transfers.now().isEmpty())
    waitUntil("the hub threw it away") { hub.uploads.isEmpty() && test.table.all().isEmpty() }

    hub.before = { request ->
      if (request.method == "DELETE") hub.uploads.values.filterNot { it.isComplete }.forEach { it.received.write(content) }
      if (request.method == "PATCH") problem(503) else null
    }
    test.upload("late.mp4", content)
    waitUntil("the hub knows it") { test.find("late.mp4")?.uploadId != null }
    runBlocking { test.transfers.engine.cancel(listOf("late.mp4")) }
    assertEquals(Outcome.TOO_LATE, test.waitForEnd("late.mp4"))
  }
}
