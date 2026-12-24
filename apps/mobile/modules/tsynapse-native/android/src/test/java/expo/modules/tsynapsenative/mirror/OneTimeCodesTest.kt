package expo.modules.tsynapsenative.mirror

import android.app.AppOpsManager
import android.os.Build
import android.os.Process
import expo.modules.tsynapsenative.testing.context
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config

private const val SEES_CODES = "android:receive_sensitive_notifications"

@RunWith(RobolectricTestRunner::class)
class OneTimeCodesTest {
  private val codes = OneTimeCodes(context)

  private fun answerOfAndroid(mode: Int) =
    shadowOf(context.getSystemService(AppOpsManager::class.java))
      .setMode(SEES_CODES, Process.myUid(), context.packageName, mode)

  @Before
  fun hide() {
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.VANILLA_ICE_CREAM) answerOfAndroid(AppOpsManager.MODE_IGNORED)
  }

  @Test
  fun `sees whether Android hides one-time codes`() {
    assertTrue(codes.areHidden)
    answerOfAndroid(AppOpsManager.MODE_ALLOWED)
    assertFalse(codes.areHidden)
  }

  @Test
  @Config(sdk = [34])
  fun `an older Android hides nothing`() = assertFalse(codes.areHidden)
}
