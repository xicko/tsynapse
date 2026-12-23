package expo.modules.tsynapsenative.update

import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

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
    assertEquals(Step.INSTALLING, test.follow())
    assertEquals(listOf("", "bytes=${1 shl 20}-"), test.hub.ranges)
    assertEquals(1, test.installer.installed.size)
  }

  @Test
  fun `a download goes on after the app was closed`() {
    useLargeApp()
    test.isMetered = false
    test.hub.beforeContent = { test.isMetered = test.hub.ranges.isEmpty() }
    assertEquals(Step.WAITS_FOR_WIFI, test.follow())
    val kept = test.updates.view.value.done
    assertTrue("kept $kept", kept in (1L shl 20)..<(3L shl 20))

    test.isMetered = false
    test.hub.beforeContent = {}
    test.updates = test.startProcess()
    assertEquals(Step.INSTALLING, test.follow())
    assertEquals(listOf("", "bytes=$kept-"), test.hub.ranges)
  }

  @Test
  fun `a damaged download is thrown away`() {
    val app = useLargeApp()
    test.offers { put("sha256", "a".repeat(64)) }
    assertEquals(Step.DAMAGED, test.follow())
    assertEquals(Step.DAMAGED, test.follow())
    assertEquals(1, test.hub.ranges.size)
    assertTrue(test.installer.installed.isEmpty())

    test.hub.app = app
    test.offers()
    assertEquals(Step.INSTALLING, test.follow())
    assertEquals(listOf("", ""), test.hub.ranges)
  }

  @Test
  fun `the part of an older version is not mixed with the next one`() {
    useLargeApp()
    test.hub.beforeContent = { test.isMetered = test.hub.ranges.isEmpty() }
    assertEquals(Step.WAITS_FOR_WIFI, test.follow())
    test.isMetered = false
    test.hub.app = "another version".toByteArray()
    test.offers()
    assertEquals(Step.INSTALLING, test.follow())
    assertEquals(listOf("", ""), test.hub.ranges)
    assertEquals(listOf("another version"), test.installer.installed)
  }
}
