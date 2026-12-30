package expo.modules.tsynapsenative.wireless

import android.content.Context
import android.provider.Settings
import androidx.test.core.app.ApplicationProvider
import org.junit.Assert.assertEquals
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.shadows.ShadowLooper

private const val SETTING = "adb_wifi_enabled"

@RunWith(RobolectricTestRunner::class)
class DebuggingSwitchTest {
  private val context = ApplicationProvider.getApplicationContext<Context>()
  private val switch = DebuggingSwitch(context)

  private fun turn(value: Int) {
    Settings.Global.putInt(context.contentResolver, SETTING, value)
    ShadowLooper.idleMainLooper()
  }

  @Test
  fun `knows whether wireless debugging is on`() {
    turn(1)
    assertEquals(true to false, switch.isOn to switch.isOff)
    turn(0)
    assertEquals(false to true, switch.isOn to switch.isOff)
  }

  @Test
  @Config(sdk = [29])
  fun `a phone that never had wireless debugging does not say that it is off`() {
    assertEquals(false to false, switch.isOn to switch.isOff)
  }

  @Test
  fun `tells once each time when somebody moves it`() {
    var moved = 0
    repeat(2) { switch.follow { moved++ } }
    turn(1)
    turn(0)
    assertEquals(2, moved)
  }
}
