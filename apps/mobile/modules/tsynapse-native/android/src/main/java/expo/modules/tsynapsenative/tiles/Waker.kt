package expo.modules.tsynapsenative.tiles

import expo.modules.tsynapsenative.hub.HubReply
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock

private const val BETWEEN_LOOKS = 4_000L
private const val WOKEN_JUST_NOW = 429

internal enum class WakeLook { NO_HUB, NOBODY_CHOSEN, ASKING, ON, OFF, WAKING, DID_NOT_WAKE, CANNOT_WAKE, HUB_AWAY }

internal data class WakeFace(val look: WakeLook, val name: String? = null) {
  val canWake: Boolean
    get() = look in setOf(WakeLook.ASKING, WakeLook.OFF, WakeLook.DID_NOT_WAKE, WakeLook.HUB_AWAY) && name != null
}

internal class Waker(
  private val memory: TileMemory,
  private val api: WakeApi,
  private val hasHub: () -> Boolean,
  private val scope: CoroutineScope,
  private val betweenLooks: Long = BETWEEN_LOOKS,
) {
  private val turn = Mutex()
  private val shown = MutableStateFlow(WakeFace(WakeLook.ASKING))

  val face: StateFlow<WakeFace> = shown.asStateFlow()

  val chosen: TileTarget?
    get() = memory.chosen

  fun choose(computer: TileTarget) {
    memory.choose(computer)
    shown.value = WakeFace(WakeLook.ASKING, computer.name)
  }

  suspend fun follow() {
    shown.value = WakeFace(WakeLook.ASKING, chosen?.name)
    while (true) {
      look()
      if (shown.value.look != WakeLook.WAKING) shown.first { it.look == WakeLook.WAKING }
      delay(betweenLooks)
    }
  }

  suspend fun look() = turn.withLock { shown.value = if (hasHub()) faceNow() else WakeFace(WakeLook.NO_HUB) }

  fun wake() {
    val computer = chosen ?: return
    shown.value = WakeFace(WakeLook.WAKING, computer.name)
    scope.launch {
      turn.withLock {
        shown.value = when (val reply = api.wake(computer.id)) {
          is HubReply.Given -> WakeFace(WakeLook.WAKING, computer.name)
          is HubReply.Refused -> WakeFace(if (reply.status == WOKEN_JUST_NOW) WakeLook.WAKING else WakeLook.CANNOT_WAKE, computer.name)
          HubReply.Away -> WakeFace(WakeLook.HUB_AWAY, computer.name)
        }
      }
    }
  }

  private suspend fun faceNow(): WakeFace {
    val computer = chosen ?: return findTheOnlyOne()
    return when (val reply = api.read(computer.id)) {
      is HubReply.Given -> faceOf(reply.value, computer)
      is HubReply.Refused -> if (reply.isMissing) forget(computer) else WakeFace(WakeLook.HUB_AWAY, computer.name)
      HubReply.Away -> WakeFace(WakeLook.HUB_AWAY, computer.name)
    }
  }

  private fun forget(computer: TileTarget): WakeFace {
    memory.replace(computer, null)
    return WakeFace(WakeLook.NOBODY_CHOSEN)
  }

  private suspend fun findTheOnlyOne(): WakeFace {
    val reply = api.readAll() as? HubReply.Given ?: return WakeFace(WakeLook.HUB_AWAY)
    val computer = reply.value.filter(Computer::suitsTile).singleOrNull() ?: return WakeFace(WakeLook.NOBODY_CHOSEN)
    return faceOf(computer, before = null)
  }

  private fun faceOf(computer: Computer, before: TileTarget?): WakeFace {
    memory.replace(before, TileTarget(computer.id, computer.name))
    val look = when {
      computer.isOn -> WakeLook.ON
      computer.isWaking -> WakeLook.WAKING
      !computer.canBeWoken -> WakeLook.CANNOT_WAKE
      computer.didNotWake -> WakeLook.DID_NOT_WAKE
      else -> WakeLook.OFF
    }
    return WakeFace(look, computer.name)
  }
}
