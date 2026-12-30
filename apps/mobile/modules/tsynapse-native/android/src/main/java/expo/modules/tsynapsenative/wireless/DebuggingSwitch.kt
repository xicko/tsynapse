package expo.modules.tsynapsenative.wireless

import android.content.Context
import android.database.ContentObserver
import android.os.Build
import android.os.Handler
import android.os.Looper
import android.provider.Settings
import java.util.concurrent.atomic.AtomicBoolean

private const val WIRELESS_DEBUGGING = "adb_wifi_enabled"

internal class DebuggingSwitch(context: Context) {
  private val resolver = context.contentResolver
  private val isFollowed = AtomicBoolean()

  val isOn: Boolean get() = read() == true
  val isOff: Boolean get() = Build.VERSION.SDK_INT >= Build.VERSION_CODES.R && read() == false

  fun follow(moved: () -> Unit) {
    if (isFollowed.getAndSet(true)) return
    val observer = object : ContentObserver(Handler(Looper.getMainLooper())) {
      override fun onChange(selfChange: Boolean) = moved()
    }
    resolver.registerContentObserver(Settings.Global.getUriFor(WIRELESS_DEBUGGING), false, observer)
  }

  private fun read(): Boolean? = try {
    Settings.Global.getInt(resolver, WIRELESS_DEBUGGING, 0) == 1
  } catch (_: SecurityException) {
    null
  }
}
