package expo.modules.tsynapsenative.bubble

import android.os.SystemClock
import expo.modules.tsynapsenative.storage.ServiceSettings
import java.util.concurrent.CopyOnWriteArraySet

private const val OFF = "off"
private const val USUAL_MINUTES = 5
private const val MINUTE = 60_000L
private const val TIME_TO_OPEN = 30_000L

internal class AppLock(
  private val settings: ServiceSettings,
  private val sinceStart: () -> Long = SystemClock::elapsedRealtime,
) {
  val listeners = CopyOnWriteArraySet<() -> Unit>()

  @Volatile
  private var openUntil = 0L

  val isOn: Boolean
    get() = settings.appLock != OFF

  val isOpen: Boolean
    get() = !isOn || sinceStart() < openUntil

  fun use(minutes: Int?) {
    if (minutes == null && settings.lockWasAsked) return
    settings.appLock = minutes?.toString() ?: OFF
  }

  fun ownerIsInTheApp() {
    openUntil = maxOf(openUntil, sinceStart() + TIME_TO_OPEN)
  }

  fun recognised() {
    openUntil = Long.MAX_VALUE
  }

  fun left() {
    if (!isOpen) return
    openUntil = sinceStart() + (settings.appLock?.toLongOrNull() ?: 0) * MINUTE
  }

  fun lockNow() {
    settings.lockWasAsked = true
    if (!isOn) use(USUAL_MINUTES)
    openUntil = 0
    listeners.forEach { it() }
  }

  fun takeRequest(): Boolean {
    val wasAsked = settings.lockWasAsked
    if (wasAsked) settings.lockWasAsked = false
    return wasAsked
  }
}
