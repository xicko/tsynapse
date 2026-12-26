package expo.modules.tsynapsenative.transfers

import android.os.SystemClock
import kotlinx.coroutines.channels.BufferOverflow
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asSharedFlow
import kotlinx.coroutines.flow.asStateFlow
import java.util.concurrent.ConcurrentHashMap

internal enum class Phase(val value: String) {
  QUEUED("queued"),
  CHECKING("checking"),
  CONNECTING("connecting"),
  MOVING("moving"),
  WAITING("waiting"),
  WAITING_FOR_WIFI("waiting-for-wifi"),
}

internal data class Shown(val phase: Phase, val bytes: Long, val bytesPerSecond: Long? = null)

internal class TransferBoard(private val uptime: () -> Long = SystemClock::elapsedRealtime) {
  private class Entry(val phase: Phase, val speed: Speedometer) {
    @Volatile
    var bytes = 0L

    @Volatile
    var movedAt = 0L
  }

  private val entries = ConcurrentHashMap<String, Entry>()
  private val furthest = ConcurrentHashMap<Pair<String, Phase>, Long>()
  private val news = MutableSharedFlow<Unit>(extraBufferCapacity = 1, onBufferOverflow = BufferOverflow.DROP_OLDEST)

  private val waitingForWifi = MutableStateFlow<List<Transfer>?>(null)

  @Volatile
  private var movedAt = uptime()

  val heldBack: StateFlow<List<Transfer>?> = waitingForWifi.asStateFlow()
  val changes: SharedFlow<Unit> = news.asSharedFlow()

  val quietFor: Long
    get() = uptime() - movedAt

  fun show(id: String, phase: Phase, bytes: Long) {
    val known = entries[id]
    val entry = known?.takeIf { it.phase == phase } ?: Entry(phase, Speedometer(uptime)).also { entries[id] = it }
    if (entry !== known || entry.bytes != bytes) entry.movedAt = uptime()
    if (bytes > furthest.getOrDefault(id to phase, 0)) {
      furthest[id to phase] = bytes
      movedAt = uptime()
    }
    entry.bytes = bytes
    entry.speed.reached(bytes)
    changed()
  }

  fun clear(id: String) {
    entries.remove(id)
    Phase.entries.forEach { furthest.remove(id to it) }
    changed()
  }

  fun holdBack(transfers: List<Transfer>) {
    waitingForWifi.value = transfers
    changed()
  }

  fun changed() {
    news.tryEmit(Unit)
  }

  fun startWatching() {
    movedAt = uptime()
  }

  fun of(transfer: Transfer): Shown {
    val entry = entries[transfer.id] ?: return Shown(phaseOfIdle(transfer), transfer.done)
    val speed = if (entry.phase == Phase.MOVING) entry.speed.bytesPerSecond() else null
    return Shown(entry.phase, entry.bytes, speed)
  }

  private fun phaseOfIdle(transfer: Transfer): Phase =
    if (heldBack.value.orEmpty().any { it.id == transfer.id }) Phase.WAITING_FOR_WIFI else Phase.QUEUED

  fun hangsFor(id: String, millis: Long): Boolean {
    val entry = entries[id] ?: return false
    return entry.phase == Phase.MOVING && uptime() - entry.movedAt >= millis
  }
}
