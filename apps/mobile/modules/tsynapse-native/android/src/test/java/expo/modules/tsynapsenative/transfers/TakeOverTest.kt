package expo.modules.tsynapsenative.transfers

import expo.modules.tsynapsenative.testing.TestHub.Companion.problem
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.waitUntil
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.io.File

private const val DAY = 24 * 3_600_000L

@RunWith(RobolectricTestRunner::class)
class TakeOverTest {
  private val test = TransfersFixture()
  private val hub = test.hub
  private val content = bytes(4_500)

  private val engine: TransferEngine
    get() = test.transfers.engine

  @After
  fun close() = test.close()

  private fun leave(path: String, age: Long = DAY) = File(context.cacheDir, path).apply {
    checkNotNull(parentFile).mkdirs()
    writeBytes(content)
    setLastModified(System.currentTimeMillis() - age)
  }

  @Test
  fun `keeps the transfers of another hub for a week`() {
    hub.before = { if (it.method == "PATCH") problem(503) else null }
    test.hold()
    test.upload("video.mp4", content)
    waitUntil("the hub knows it") { test.find("video.mp4")?.uploadId != null }
    test.settings.useHub("http://another.test")
    test.transfers.look()
    waitUntil("it stands still") { test.transfers.now().isEmpty() }
    runBlocking { test.transfers.takeOver(emptyList()) }
    assertTrue(test.find("video.mp4") != null)
    test.table.change("video.mp4") { it.copy(startedAt = it.startedAt - 8 * DAY) }
    runBlocking { test.transfers.takeOver(emptyList()) }
    assertTrue(test.table.all().isEmpty())
    assertTrue(test.accessible().isEmpty())
  }

  @Test
  fun `takes over what an earlier version of the app had begun, once`() {
    test.hold()
    val chosen = test.store("video.mp4", content)
    val earlier = Transfer(
      id = "upload-early",
      direction = Direction.UPLOAD,
      hubUrl = hub.url,
      name = "video.mp4",
      size = 4_500,
      startedAt = 1,
      state = State.PAUSED,
      source = Source(chosen.uri.toString(), chosen.size, chosen.modifiedAt),
    )
    runBlocking {
      test.transfers.takeOver(listOf(earlier))
      engine.goOn(listOf(earlier.id))
    }
    assertEquals(Outcome.SENT, test.waitForEnd(earlier.id))
    assertEquals(content.size, hub.content("video.mp4")?.size)
  }

  @Test
  fun `gives back and deletes what no transfer needs`() {
    test.upload("video.mp4", content)
    val unused = test.provider.store("unused.mp4", content)
    test.transfers.held.take(unused)
    test.killProcess()
    val oldCopy = leave("DocumentPicker/1/video.mp4")
    val copy = leave("uploads/left")
    val freshCopy = leave("uploads/fresh", age = 0)
    val download = leave("downloads/unknown/part")
    runBlocking { test.transfers.takeOver(emptyList()) }
    assertEquals(listOf(test.find("video.mp4")?.source?.uri), test.accessible().map { it.toString() })
    assertFalse(oldCopy.exists() || copy.exists() || download.exists())
    assertTrue(freshCopy.exists())
  }
}
