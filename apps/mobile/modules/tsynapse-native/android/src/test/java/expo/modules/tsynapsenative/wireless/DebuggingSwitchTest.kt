package expo.modules.tsynapsenative.wireless

import android.content.Context
import android.provider.Settings
import androidx.test.core.app.ApplicationProvider
import expo.modules.tsynapsenative.SwitchState
import org.junit.Assert.assertEquals
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.shadows.ShadowLooper

private const val SETTING = "adb_wifi_enabled"

@RunWith(RobolectricTestRunner::class)
class DebuggingSwitchTest {
  private val context = ApplicationProvider.getApplicationContext<Context>()
  private var adbIsStopped = false

  private fun switchOn(sdk: Int) = DebuggingSwitch(context, sdk) { adbIsStopped }

  private fun turn(value: Int) {
    Settings.Global.putInt(context.contentResolver, SETTING, value)
    ShadowLooper.idleMainLooper()
  }

  @Test
  fun `up to Android 16 it knows whether wireless debugging is on`() {
    val switch = switchOn(sdk = 36)
    turn(1)
    assertEquals(SwitchState.ON to true, switch.state to switch.mayBeOn)
    turn(0)
    assertEquals(SwitchState.OFF to false, switch.state to switch.mayBeOn)
  }

  @Test
  fun `from Android 17 on it only trusts a switch that is on`() {
    val switch = switchOn(sdk = 37)
    turn(1)
    assertEquals(SwitchState.ON to true, switch.state to switch.mayBeOn)
    turn(0)
    assertEquals(SwitchState.UNKNOWN to true, switch.state to switch.mayBeOn)
  }

  @Test
  fun `from Android 17 on it is off for certain while no ADB runs`() {
    adbIsStopped = true
    turn(0)
    assertEquals(SwitchState.OFF, switchOn(sdk = 37).state)
  }

  @Test
  fun `a phone that never had wireless debugging has no switch`() {
    val switch = switchOn(sdk = 29)
    assertEquals(null to false, switch.state to switch.mayBeOn)
  }

  @Test
  fun `tells once each time when somebody moves it`() {
    var moved = 0
    val switch = switchOn(sdk = 37)
    repeat(2) { switch.follow { moved++ } }
    turn(1)
    turn(0)
    assertEquals(2, moved)
  }
}
