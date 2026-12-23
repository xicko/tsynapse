package expo.modules.tsynapsenative

import android.app.Activity
import android.view.WindowManager.LayoutParams.FLAG_SECURE
import org.junit.Assert.assertEquals
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

@RunWith(RobolectricTestRunner::class)
class RecentAppsTest {
  private val activity = Robolectric.buildActivity(Activity::class.java).setup().get()
  private val recentApps = RecentApps()

  private fun isSecure() = activity.window.attributes.flags and FLAG_SECURE != 0

  @Test
  @Config(sdk = [31])
  fun `an older Android hides the content only while the app is away`() {
    recentApps.goesToBackground(activity)
    assertEquals(false, isSecure())
    recentApps.hidesContent = true
    recentApps.cameToFront(activity)
    assertEquals(false, isSecure())
    recentApps.goesToBackground(activity)
    assertEquals(true, isSecure())
    recentApps.cameToFront(activity)
    assertEquals(false, isSecure())
  }

  @Test
  @Config(sdk = [34])
  fun `a newer Android never blocks pictures of the screen`() {
    recentApps.hidesContent = true
    recentApps.cameToFront(activity)
    recentApps.goesToBackground(activity)
    assertEquals(false, isSecure())
  }
}
