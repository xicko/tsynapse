package expo.modules.tsynapsenative.bubble

import android.os.SystemClock
import expo.modules.tsynapsenative.storage.ServiceSettings

private const val OFF = "off"
private const val MINUTE = 60_000L
private const val TIME_TO_OPEN = 30_000L

internal class AppLock(
  private val settings: ServiceSettings,
  private val sinceStart: () -> Long = SystemClock::elapsedRealtime,
) {
  @Volatile
  private var openUntil = 0L

  val isOn: Boolean
    get() = settings.appLock != OFF

  val isOpen: Boolean
    get() = !isOn || sinceStart() < openUntil

  fun use(minutes: Int?) {
    settings.appLock = minutes?.toString() ?: OFF
  }

  fun ownerIsInTheApp() {
    openUntil = maxOf(openUntil, sinceStart() + TIME_TO_OPEN)
  }

  fun recognised() {
    openUntil = Long.MAX_VALUE
  }

  fun left() {
    openUntil = sinceStart() + (settings.appLock?.toLongOrNull() ?: 0) * MINUTE
  }
}
