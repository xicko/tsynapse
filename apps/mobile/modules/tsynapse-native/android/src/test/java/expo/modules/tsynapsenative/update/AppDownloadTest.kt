package expo.modules.tsynapsenative.update

import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import kotlin.random.Random

@RunWith(RobolectricTestRunner::class)
class AppDownloadTest {
  private val test = UpdatesFixture()

  @After
  fun close() = test.close()

  private fun useLargeApp(): ByteArray {
    val app = ByteArray(3 shl 20) { (it % 251).toByte() }
    test.hub.app = app
    test.offers()
    return app
  }

  @Test
  fun `a download that breaks off goes on where it stopped`() {
    useLargeApp()
    test.hub.breaksOffAfter = 1 shl 20
    assertEquals(UpdateStep.INSTALLING, test.follow())
    assertEquals(listOf("", "bytes=${1 shl 20}-"), test.hub.ranges)
    assertEquals(1, test.installer.installed.size)
  }

  @Test
  fun `a packed app arrives whole, also when it breaks off`() {
    val app = Random(1).nextBytes(3 shl 20).also { it.fill(0, toIndex = 2 shl 20) }
    test.hub.app = app
    test.hub.isPacked = true
    test.offers()
    test.hub.breaksOffAfter = test.hub.packed().size / 2
    assertEquals(UpdateStep.INSTALLING, test.follow())
    val (first, rest) = test.hub.ranges
    assertEquals("", first)
    assertTrue("asked for $rest", rest.removePrefix("bytes=").removeSuffix("-").toInt() in (2 shl 20)..<app.size)
    assertEquals(String(app), test.installer.installed.single())
  }

  @Test
  fun `a download goes on after the app was closed`() {
    useLargeApp()
    test.isMetered = false
    test.hub.beforeContent = { test.isMetered = test.hub.ranges.isEmpty() }
    assertEquals(UpdateStep.WAITS_FOR_WIFI, test.follow())
    val kept = test.updates.view.value.done
    assertTrue("kept $kept", kept in (1L shl 20)..<(3L shl 20))

    test.isMetered = false
    test.hub.beforeContent = {}
    test.updates = test.startProcess()
    assertEquals(UpdateStep.INSTALLING, test.follow())
    assertEquals(listOf("", "bytes=$kept-"), test.hub.ranges)
  }

  @Test
  fun `a damaged download is thrown away`() {
    val app = useLargeApp()
    test.offers { put("sha256", "a".repeat(64)) }
    assertEquals(UpdateStep.DAMAGED, test.follow())
    assertEquals(UpdateStep.DAMAGED, test.follow())
    assertEquals(1, test.hub.ranges.size)
    assertTrue(test.installer.installed.isEmpty())

    test.hub.app = app
    test.offers()
    assertEquals(UpdateStep.INSTALLING, test.follow())
    assertEquals(listOf("", ""), test.hub.ranges)
  }

  @Test
  fun `the part of an older version is not mixed with the next one`() {
    useLargeApp()
    test.hub.beforeContent = { test.isMetered = test.hub.ranges.isEmpty() }
    assertEquals(UpdateStep.WAITS_FOR_WIFI, test.follow())
    test.isMetered = false
    test.hub.app = "another version".toByteArray()
    test.offers()
    assertEquals(UpdateStep.INSTALLING, test.follow())
    assertEquals(listOf("", ""), test.hub.ranges)
    assertEquals(listOf("another version"), test.installer.installed)
  }
}
