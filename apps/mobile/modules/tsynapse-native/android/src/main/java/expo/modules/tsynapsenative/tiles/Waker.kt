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

internal enum class Look { NO_HUB, NOBODY_CHOSEN, ASKING, ON, OFF, WAKING, DID_NOT_WAKE, CANNOT_WAKE, HUB_AWAY }

internal data class Face(val look: Look, val name: String? = null) {
  val canWake: Boolean
    get() = look in setOf(Look.ASKING, Look.OFF, Look.DID_NOT_WAKE, Look.HUB_AWAY) && name != null
}

internal class Waker(
  private val memory: TileMemory,
  private val api: WakeApi,
  private val hasHub: () -> Boolean,
  private val scope: CoroutineScope,
  private val betweenLooks: Long = BETWEEN_LOOKS,
) {
  private val turn = Mutex()
  private val shown = MutableStateFlow(Face(Look.ASKING))

  val face: StateFlow<Face> = shown.asStateFlow()

  val chosen: Chosen?
    get() = memory.chosen

  fun choose(computer: Chosen) {
    memory.choose(computer)
    shown.value = Face(Look.ASKING, computer.name)
  }

  suspend fun follow() {
    shown.value = Face(Look.ASKING, chosen?.name)
    while (true) {
      look()
      if (shown.value.look != Look.WAKING) shown.first { it.look == Look.WAKING }
      delay(betweenLooks)
    }
  }

  suspend fun look() = turn.withLock { shown.value = if (hasHub()) faceNow() else Face(Look.NO_HUB) }

  fun wake() {
    val computer = chosen ?: return
    shown.value = Face(Look.WAKING, computer.name)
    scope.launch {
      turn.withLock {
        shown.value = when (val reply = api.wake(computer.id)) {
          is HubReply.Given -> Face(Look.WAKING, computer.name)
          is HubReply.Refused -> Face(if (reply.status == WOKEN_JUST_NOW) Look.WAKING else Look.CANNOT_WAKE, computer.name)
          HubReply.Away -> Face(Look.HUB_AWAY, computer.name)
        }
      }
    }
  }

  private suspend fun faceNow(): Face {
    val computer = chosen ?: return findTheOnlyOne()
    return when (val reply = api.read(computer.id)) {
      is HubReply.Given -> faceOf(reply.value, computer)
      is HubReply.Refused -> if (reply.isMissing) forget(computer) else Face(Look.HUB_AWAY, computer.name)
      HubReply.Away -> Face(Look.HUB_AWAY, computer.name)
    }
  }

  private fun forget(computer: Chosen): Face {
    memory.replace(computer, null)
    return Face(Look.NOBODY_CHOSEN)
  }

  private suspend fun findTheOnlyOne(): Face {
    val reply = api.readAll() as? HubReply.Given ?: return Face(Look.HUB_AWAY)
    val computer = reply.value.filter(Computer::suitsTile).singleOrNull() ?: return Face(Look.NOBODY_CHOSEN)
    return faceOf(computer, before = null)
  }

  private fun faceOf(computer: Computer, before: Chosen?): Face {
    memory.replace(before, Chosen(computer.id, computer.name))
    val look = when {
      computer.isOn -> Look.ON
      computer.isWaking -> Look.WAKING
      !computer.canBeWoken -> Look.CANNOT_WAKE
      computer.didNotWake -> Look.DID_NOT_WAKE
      else -> Look.OFF
    }
    return Face(look, computer.name)
  }
}
