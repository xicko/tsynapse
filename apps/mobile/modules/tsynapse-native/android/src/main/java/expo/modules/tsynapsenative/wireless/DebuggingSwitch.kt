package expo.modules.tsynapsenative.wireless

import android.content.Context
import android.database.ContentObserver
import android.os.Build
import android.os.Handler
import android.os.Looper
import android.provider.Settings
import expo.modules.tsynapsenative.SwitchState
import expo.modules.tsynapsenative.debuggingSetting
import java.util.concurrent.atomic.AtomicBoolean

private const val WIRELESS_DEBUGGING = "adb_wifi_enabled"

internal class DebuggingSwitch(
  context: Context,
  private val sdk: Int = Build.VERSION.SDK_INT,
  private val adbIsStopped: () -> Boolean,
) {
  private val resolver = context.contentResolver
  private val isFollowed = AtomicBoolean()

  val state: SwitchState?
    get() {
      if (sdk < Build.VERSION_CODES.R) return null
      val read = debuggingSetting(resolver, WIRELESS_DEBUGGING, sdk)
      return if (read == SwitchState.UNKNOWN && adbIsStopped()) SwitchState.OFF else read
    }

  val mayBeOn: Boolean get() = state.let { it == SwitchState.ON || it == SwitchState.UNKNOWN }

  fun follow(moved: () -> Unit) {
    if (isFollowed.getAndSet(true)) return
    val observer = object : ContentObserver(Handler(Looper.getMainLooper())) {
      override fun onChange(selfChange: Boolean) = moved()
    }
    resolver.registerContentObserver(Settings.Global.getUriFor(WIRELESS_DEBUGGING), false, observer)
  }
}
