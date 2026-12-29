package expo.modules.tsynapsenative.mirror

import android.app.AppOpsManager
import android.os.Build
import android.os.Process
import android.telephony.TelephonyManager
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
  private var areWanted = true
  private val codes = OneTimeCodes(context) { areWanted }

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

  private fun card(slot: Int, state: Int) =
    shadowOf(context.getSystemService(TelephonyManager::class.java)).setSimState(slot, state)

  @Test
  fun `misses codes only with a card, and while the owner wants them elsewhere`() {
    shadowOf(context.getSystemService(TelephonyManager::class.java)).setActiveModemCount(2)
    listOf(0, 1).forEach { card(it, TelephonyManager.SIM_STATE_ABSENT) }
    assertFalse(codes.areMissed)
    card(1, TelephonyManager.SIM_STATE_READY)
    assertTrue(codes.areMissed)
    areWanted = false
    assertFalse(codes.areMissed)
    areWanted = true
    answerOfAndroid(AppOpsManager.MODE_ALLOWED)
    assertFalse(codes.areMissed)
  }

  @Test
  @Config(sdk = [34])
  fun `an older Android hides nothing`() = assertFalse(codes.areHidden)
}
