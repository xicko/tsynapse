package expo.modules.tsynapsenative

import android.app.Activity
import org.junit.Assert.assertEquals
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class ScreenOverlapTest {
  private class OtherScreen : Activity()

  private var reloads = 0
  private val overlap = ScreenOverlap({ it !is OtherScreen }) { reloads++ }

  private fun open(screen: Activity = Robolectric.buildActivity(Activity::class.java).get()): Activity {
    overlap.onActivityCreated(screen, null)
    return screen
  }

  @Test
  fun `starts again when an old screen closes after a new one opened`() {
    val old = open()
    val new = open()
    assertEquals(0, reloads)
    overlap.onActivityDestroyed(old)
    assertEquals(1, reloads)
    overlap.onActivityDestroyed(new)
    assertEquals(1, reloads)
  }

  @Test
  fun `leaves a screen alone that opens after the old one closed`() {
    overlap.onActivityDestroyed(open())
    overlap.onActivityDestroyed(open())
    assertEquals(0, reloads)
  }

  @Test
  fun `does not count the screens of other parts`() {
    open()
    overlap.onActivityDestroyed(open(Robolectric.buildActivity(OtherScreen::class.java).get()))
    assertEquals(0, reloads)
  }
}
