package expo.modules.tsynapsenative.bubble

import expo.modules.tsynapsenative.testing.Fixture
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

private const val MINUTE = 60_000L

@RunWith(RobolectricTestRunner::class)
class AppLockTest {
  private val fixture = Fixture()
  private var time = 1_000L

  private fun lock() = AppLock(fixture.settings) { time }

  @After
  fun close() = fixture.close()

  @Test
  fun `counts as on until the app has said that it is off`() {
    assertTrue(lock().isOn)
    assertFalse(lock().isOpen)
    lock().use(null)
    assertFalse(lock().isOn)
    assertTrue(lock().isOpen)
  }

  @Test
  fun `stays open for as long as the owner chose, and never over a restart`() {
    lock().use(5)
    val lock = lock()
    assertFalse(lock.isOpen)
    lock.recognised()
    time += 60 * MINUTE
    assertTrue("while it is on the screen", lock.isOpen)
    lock.left()
    time += 4 * MINUTE
    assertTrue(lock.isOpen)
    time += MINUTE
    assertFalse(lock.isOpen)
    lock.recognised()
    assertFalse(lock().isOpen)
  }

  @Test
  fun `another device locks it at once, and the app cannot turn it off before it knows`() {
    val lock = lock().apply { use(null) }
    var told = 0
    lock.listeners += { told++ }
    lock.recognised()
    lock.lockNow()
    assertEquals(1, told)
    assertTrue(lock.isOn)
    assertFalse(lock.isOpen)
    lock.left()
    assertFalse("a bubble that was on the screen", lock.isOpen)
    lock.use(null)
    assertTrue(lock.isOn)
    assertTrue(lock().takeRequest())
    assertFalse(lock.takeRequest())
    lock.use(null)
    assertFalse(lock.isOn)
  }

  @Test
  fun `the time that the owner chose stays when another device locks it`() {
    val lock = lock().apply { use(30) }
    lock.lockNow()
    assertEquals("30", fixture.settings.appLock)
    assertFalse(lock.isOpen)
  }

  @Test
  fun `a press in the open app is enough for the bubble that it opens`() {
    val lock = lock().apply { use(0) }
    lock.ownerIsInTheApp()
    assertTrue(lock.isOpen)
    time += MINUTE
    assertEquals(false, lock.isOpen)
  }
}
