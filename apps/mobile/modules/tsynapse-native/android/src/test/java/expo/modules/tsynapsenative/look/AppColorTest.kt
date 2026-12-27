package expo.modules.tsynapsenative.look

import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.testing.context
import org.junit.Assert.assertEquals
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

@RunWith(RobolectricTestRunner::class)
class AppColorTest {
  private fun colorOfNotice() = noticeOn(context, "agents").build().color

  @Test
  @Config(qualifiers = "notnight")
  fun `a notification has the chosen color, and indigo before one is chosen`() {
    assertEquals(context.getColor(R.color.tsynapse_accent_indigo), colorOfNotice())
    AppColor.keep(context, "orange")
    assertEquals(context.getColor(R.color.tsynapse_accent_orange), colorOfNotice())
    AppColor.keep(context, "a color of a later app")
    assertEquals(context.getColor(R.color.tsynapse_accent_indigo), colorOfNotice())
  }

  @Test
  fun `the color is kept where the phone reads it before it is unlocked`() {
    AppColor.keep(context, "teal")
    val beforeUnlock = context.createDeviceProtectedStorageContext()
    assertEquals(AppColor.TEAL, AppColor.of(beforeUnlock))
  }
}
