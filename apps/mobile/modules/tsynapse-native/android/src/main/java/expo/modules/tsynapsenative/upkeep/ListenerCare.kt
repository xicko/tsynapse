package expo.modules.tsynapsenative.upkeep

import android.os.SystemClock
import expo.modules.tsynapsenative.root.RootAccess
import expo.modules.tsynapsenative.root.RootCommand
import expo.modules.tsynapsenative.root.RootDeed
import expo.modules.tsynapsenative.root.RootMemory
import kotlinx.coroutines.delay
import kotlinx.coroutines.withTimeoutOrNull
import java.util.concurrent.TimeUnit

private const val BETWEEN_LOOKS = 500L
private val betweenTries = TimeUnit.HOURS.toMillis(1)

internal class ListenerCare(
  private val root: RootAccess,
  private val memory: RootMemory,
  private val bindAgain: RootCommand,
  private val isAllowed: () -> Boolean,
  private val isConnected: () -> Boolean,
  private val askAndroid: () -> Unit,
  private val restoreAccess: suspend () -> Unit,
  private val patienceMillis: Long = 20_000,
  private val uptime: () -> Long = SystemClock::elapsedRealtime,
) {
  private var triedAt: Long? = null

  suspend fun check() {
    if (isConnected() || !isAllowed()) return
    askAndroid()
    if (comesBack() || !root.isOn || triedAt.let { it != null && uptime() - it < betweenTries }) return
    triedAt = uptime()
    root.run(bindAgain)
    if (!isAllowed()) restoreAccess()
    if (comesBack()) memory.note(RootDeed.LISTENER_BOUND)
  }

  private suspend fun comesBack(): Boolean = withTimeoutOrNull(patienceMillis) {
    while (!isConnected()) delay(BETWEEN_LOOKS)
    true
  } ?: false
}
