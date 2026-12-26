package expo.modules.tsynapsenative

import android.app.Activity
import expo.modules.tsynapsenative.testing.context
import org.junit.Assert.assertEquals
import org.junit.Assert.assertSame
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class ScreenOverlapTest {
  private var restarts = 0
  private val overlap = ScreenOverlap { restarts++ }

  private fun open(): Activity =
    Robolectric.buildActivity(Activity::class.java).get().also { overlap.onCreate(it, null) }

  @Test
  fun `starts again when an old screen closes after a new one opened`() {
    val old = open()
    val new = open()
    assertEquals(0, restarts)
    overlap.onDestroy(old)
    assertEquals(1, restarts)
    overlap.onDestroy(new)
    assertEquals(1, restarts)
  }

  @Test
  fun `waits until only the newest of several screens is left`() {
    val old = List(2) { open() }
    open()
    overlap.onDestroy(old[0])
    assertEquals(0, restarts)
    overlap.onDestroy(old[1])
    assertEquals(1, restarts)
  }

  @Test
  fun `leaves a screen alone that opens after the old one closed`() {
    overlap.onDestroy(open())
    overlap.onDestroy(open())
    assertEquals(0, restarts)
  }

  @Test
  fun `all screens are watched by the same one`() {
    val parts = TsynapseNativePackage()
    val (first, second) = List(2) { parts.createReactActivityLifecycleListeners(context).single() }
    assertSame(first, second)
  }
}
