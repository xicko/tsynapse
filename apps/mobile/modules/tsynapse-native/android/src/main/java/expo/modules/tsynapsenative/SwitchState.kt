package expo.modules.tsynapsenative

import android.content.ContentResolver
import android.provider.Settings

private const val HIDES_DEBUGGING = 37

internal enum class SwitchState { ON, OFF, UNKNOWN }

internal fun debuggingSetting(resolver: ContentResolver, name: String, sdk: Int): SwitchState {
  val isOn = try {
    Settings.Global.getInt(resolver, name, 0) != 0
  } catch (_: SecurityException) {
    return SwitchState.UNKNOWN
  }
  return when {
    isOn -> SwitchState.ON
    sdk >= HIDES_DEBUGGING -> SwitchState.UNKNOWN
    else -> SwitchState.OFF
  }
}
