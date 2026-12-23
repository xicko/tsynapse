package expo.modules.tsynapsenative.transfers

import expo.modules.tsynapsenative.testing.TestHub.Companion.problem
import expo.modules.tsynapsenative.testing.context
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class ThumbnailsTest {
  private val test = TransfersFixture()
  private val hub = test.hub
  private val picture = "a small picture".toByteArray()

  @After
  fun close() = test.close()

  @Test
  fun `a video gets its picture before its first chunk`() {
    test.drawn = picture
    test.hold()
    test.upload("video.mp4", bytes(2_500))
    assertEquals(Outcome.SENT, test.waitForEnd("video.mp4"))
    assertArrayEquals(picture, hub.thumbnails.values.single())
    val order = hub.calls.filter { it.startsWith("PUT") || it.startsWith("PATCH") }
    assertTrue(order.toString(), order.first().endsWith("/thumbnail"))
    assertEquals(1, order.count { it.startsWith("PUT") })
  }

  @Test
  fun `a hub that takes no picture still gets the video`() {
    test.drawn = picture
    hub.before = { if (it.method == "PUT") problem(404) else null }
    test.hold()
    test.upload("video.mp4", bytes(2_500))
    assertEquals(Outcome.SENT, test.waitForEnd("video.mp4"))
    assertArrayEquals(bytes(2_500), hub.content("video.mp4"))
  }

  @Test
  fun `only what the hub cannot draw needs the phone`() {
    listOf("video/mp4", "image/heic", "image/avif", "VIDEO/QuickTime").forEach { assertTrue(it, needsArtist(it)) }
    listOf("image/jpeg", "image/png", "IMAGE/WEBP", "text/plain", null).forEach { assertFalse("$it", needsArtist(it)) }
  }

  @Test
  fun `a file without a picture is no problem`() {
    val broken = test.store("broken.mp4", bytes(100))
    val source = Source(broken.uri.toString(), broken.size, broken.modifiedAt)
    assertNull(runBlocking { PhoneArtist(context.contentResolver).draw(source, "video/mp4") })
  }
}
