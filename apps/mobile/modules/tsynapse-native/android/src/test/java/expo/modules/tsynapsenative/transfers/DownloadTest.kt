package expo.modules.tsynapsenative.transfers

import expo.modules.tsynapsenative.testing.TestHub.Companion.problem
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.hashOf
import expo.modules.tsynapsenative.testing.waitUntil
import kotlinx.coroutines.runBlocking
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.SocketPolicy
import okio.Buffer
import org.junit.After
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.io.File
import java.util.concurrent.atomic.AtomicInteger

@RunWith(RobolectricTestRunner::class)
class DownloadTest {
  private val test = TransfersFixture()
  private val hub = test.hub
  private val content = bytes(3 shl 20)

  @After
  fun close() = test.close()

  private fun breakOffFirstAnswer() {
    val asked = AtomicInteger()
    hub.before = {
      if (it.path.orEmpty().endsWith("/content") && asked.getAndIncrement() == 0) {
        MockResponse().setBody(Buffer().write(content)).setSocketPolicy(SocketPolicy.DISCONNECT_DURING_RESPONSE_BODY)
      } else {
        null
      }
    }
  }

  @Test
  fun `downloads a file with one question`() {
    test.hold()
    val id = test.download("file-1", content)
    assertEquals(Outcome.DOWNLOADED, test.waitForEnd(id))
    assertArrayEquals(content, test.downloaded(id)?.readBytes())
    assertEquals("file-1.mp4", test.downloaded(id)?.name)
    assertFalse(test.part(id).exists())
    assertEquals(1, hub.calls("GET /api/v1/files").size)
  }

  @Test
  fun `goes on where the answer broke off`() {
    breakOffFirstAnswer()
    test.hold()
    val id = test.download("file-1", content)
    assertEquals(Outcome.DOWNLOADED, test.waitForEnd(id))
    assertArrayEquals(content, test.downloaded(id)?.readBytes())
    assertEquals(2, hub.calls("GET /api/v1/files").size)
  }

  @Test
  fun `goes on where it stopped after the process ended`() {
    val asked = AtomicInteger()
    hub.before = {
      when {
        !it.path.orEmpty().endsWith("/content") -> null
        asked.getAndIncrement() == 0 ->
          MockResponse().setBody(Buffer().write(content)).setSocketPolicy(SocketPolicy.DISCONNECT_DURING_RESPONSE_BODY)
        else -> problem(503)
      }
    }
    test.hold()
    val id = test.download("file-1", content)
    waitUntil("a part arrived") { (test.find(id)?.done ?: 0) > 0 && test.phaseOf(id) == Phase.WAITING }
    val done = checkNotNull(test.find(id)).done
    test.killProcess()
    val ranges = mutableListOf<String?>()
    hub.before = { request -> null.also { ranges += request.getHeader("Range") } }
    test.hold()
    assertEquals(Outcome.DOWNLOADED, test.waitForEnd(id))
    assertArrayEquals(content, test.downloaded(id)?.readBytes())
    assertTrue("bytes=$done-" in ranges)
  }

  @Test
  fun `throws away what does not match the hash`() {
    test.hold()
    val id = test.download("file-1", content, sha256 = hashOf(bytes(1)))
    assertEquals(Outcome.STOPPED, test.waitForEnd(id))
    assertEquals(Problem.DAMAGED, test.find(id)?.problem)
    assertEquals(0L, test.find(id)?.done)
    assertFalse(test.part(id).exists())
  }

  @Test
  fun `stops when the file is gone from the hub`() {
    hub.before = { if (it.path.orEmpty().endsWith("/content")) problem(404) else null }
    test.hold()
    val id = test.download("file-1", content)
    assertEquals(Outcome.STOPPED, test.waitForEnd(id))
    assertEquals(Problem.GONE, test.find(id)?.problem)
  }

  @Test
  fun `pauses and goes on`() {
    breakOffFirstAnswer()
    test.hold()
    val id = test.download("file-1", content)
    runBlocking { test.transfers.engine.pause(listOf(id)) }
    if (test.find(id)?.state == State.PAUSED) {
      Thread.sleep(100)
      assertEquals(State.PAUSED, test.find(id)?.state)
      test.download("file-1", content)
    }
    assertEquals(Outcome.DOWNLOADED, test.waitForEnd(id))
  }

  @Test
  fun `can be removed and downloaded again`() {
    test.hold()
    val id = test.download("file-1", content)
    test.waitForEnd(id)
    runBlocking { test.transfers.engine.cancel(id) }
    waitUntil("it is gone") { test.find(id) == null && test.downloaded(id) == null }
    test.download("file-1", content)
    waitUntil("it is there again") { test.endings.size == 3 && test.downloaded(id) != null }
    assertEquals(State.FINISHED, test.find(id)?.state)
  }

  @Test
  fun `forgets a finished download whose file Android threw away`() {
    test.hold()
    val id = test.download("file-1", content)
    test.waitForEnd(id)
    test.killProcess()
    runBlocking { test.transfers.takeOver(emptyList()) }
    assertEquals(State.FINISHED, test.find(id)?.state)
    test.downloaded(id)?.delete()
    runBlocking { test.transfers.takeOver(emptyList()) }
    assertNull(test.find(id))
  }

  private fun <T> withFolders(use: (TransfersFixture) -> T): T = TransfersFixture(savesIntoFolders = true).use(use)

  @Test
  fun `a download by hand ends in the folder, too`() = withFolders { phone ->
    phone.hold()
    val id = phone.download("file-1", content)
    assertEquals(Outcome.DOWNLOADED, phone.waitForEnd(id))
    val saved = phone.folders.shown.getValue("Movies/tsynapse/file-1.mp4")
    assertArrayEquals(content, saved.content)
    assertNull(phone.downloaded(id))
    assertEquals("Movies/tsynapse", phone.find(id)?.savedFile?.let { PhoneFolders.nameOf(it.uri) })
    assertFalse(checkNotNull(phone.find(id)).isForThisPhone)
  }

  @Test
  fun `stays in the app when the folder does not take it`() = withFolders { phone ->
    phone.folders.isFull = true
    phone.hold()
    val id = phone.download("file-1", content)
    assertEquals(Outcome.DOWNLOADED, phone.waitForEnd(id))
    assertArrayEquals(content, phone.downloaded(id)?.readBytes())
    assertNull(phone.find(id)?.savedUri)
    assertTrue(phone.folders.entries.isEmpty())
  }

  @Test
  fun `goes on with the file that arrived when the process ended before it was in the folder`() = withFolders { phone ->
    val id = phone.download("file-1", content)
    val finished = File(context.cacheDir, "downloads/$id/finished/file-1.mp4")
    checkNotNull(finished.parentFile).mkdirs()
    finished.writeBytes(content)
    phone.hold()
    assertEquals(Outcome.DOWNLOADED, phone.waitForEnd(id))
    assertEquals(1, phone.folders.shown.size)
    assertTrue(phone.hub.calls("GET /api/v1/files").isEmpty())
  }

  @Test
  fun `can be downloaded again after its owner deleted it from the folder`() = withFolders { phone ->
    phone.hold()
    val id = phone.download("file-1", content)
    phone.waitForEnd(id)
    phone.folders.forget("file-1.mp4")
    phone.download("file-1", content)
    waitUntil("it is there again") { phone.endings.size == 2 && phone.folders.shown.size == 1 }
  }

  @Test
  fun `says that it is here when it is asked for again`() = withFolders { phone ->
    phone.hold()
    val id = phone.download("file-1", content)
    phone.waitForEnd(id)
    phone.download("file-1", content)
    waitUntil("it is told again") { phone.endings.size == 2 }
    assertEquals(1, phone.hub.calls("GET /api/v1/files").size)
  }

  @Test
  fun `removing a saved download leaves the file of its owner`() = withFolders { phone ->
    phone.hold()
    val id = phone.download("file-1", content)
    phone.waitForEnd(id)
    runBlocking { phone.transfers.engine.cancel(id) }
    waitUntil("it is gone from the list") { phone.find(id) == null }
    assertEquals(1, phone.folders.shown.size)
  }
}
