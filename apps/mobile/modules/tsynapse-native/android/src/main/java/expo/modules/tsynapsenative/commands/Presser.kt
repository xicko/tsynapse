package expo.modules.tsynapsenative.commands

import expo.modules.tsynapsenative.hub.HubReply
import expo.modules.tsynapsenative.tiles.TileMemory
import expo.modules.tsynapsenative.tiles.TileTarget
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock

private const val BETWEEN_LOOKS = 2_000L

internal enum class CommandLook {
  NO_HUB,
  NOTHING_CHOSEN,
  ASKING,
  READY,
  RUNNING,
  DONE,
  FAILED,
  ASKS_FIRST,
  WAITS_FOR_YES,
  REFUSED,
  HUB_AWAY,
}

private val pressable =
  setOf(CommandLook.READY, CommandLook.DONE, CommandLook.FAILED, CommandLook.REFUSED, CommandLook.HUB_AWAY)

internal data class CommandFace(val look: CommandLook, val name: String? = null) {
  val canRun: Boolean
    get() = name != null && look in pressable
}

internal class Presser(
  private val memory: TileMemory,
  private val api: CommandApi,
  private val hasHub: () -> Boolean,
  private val isLocked: () -> Boolean,
  private val scope: CoroutineScope,
  private val betweenLooks: Long = BETWEEN_LOOKS,
) {
  private val turn = Mutex()
  private val shown = MutableStateFlow(CommandFace(CommandLook.ASKING))

  val face: StateFlow<CommandFace> = shown.asStateFlow()

  val chosen: TileTarget?
    get() = memory.chosen

  val mayRun: Boolean
    get() = face.value.canRun && !isLocked()

  fun choose(command: TileTarget) {
    memory.choose(command)
    shown.value = CommandFace(CommandLook.ASKING, command.name)
  }

  suspend fun follow() {
    shown.value = CommandFace(CommandLook.ASKING, chosen?.name)
    while (true) {
      turn.withLock { shown.value = if (hasHub()) faceNow() else CommandFace(CommandLook.NO_HUB) }
      if (shown.value.look != CommandLook.RUNNING) shown.first { it.look == CommandLook.RUNNING }
      delay(betweenLooks)
    }
  }

  fun run() {
    val command = chosen?.takeIf { mayRun } ?: return
    shown.value = CommandFace(CommandLook.RUNNING, command.name)
    scope.launch {
      turn.withLock {
        shown.value = when (api.run(command.id)) {
          is HubReply.Given -> CommandFace(CommandLook.RUNNING, command.name)
          is HubReply.Refused -> CommandFace(CommandLook.REFUSED, command.name)
          HubReply.Away -> CommandFace(CommandLook.HUB_AWAY, command.name)
        }
      }
    }
  }

  private suspend fun faceNow(): CommandFace {
    val command = chosen ?: return findTheOnlyOne()
    return when (val reply = api.read(command.id)) {
      is HubReply.Given -> faceOf(reply.value, command)
      is HubReply.Refused -> if (reply.isMissing) forget(command) else CommandFace(CommandLook.HUB_AWAY, command.name)
      HubReply.Away -> CommandFace(CommandLook.HUB_AWAY, command.name)
    }
  }

  private fun forget(command: TileTarget): CommandFace {
    memory.replace(command, null)
    return CommandFace(CommandLook.NOTHING_CHOSEN)
  }

  private suspend fun findTheOnlyOne(): CommandFace {
    val reply = api.readAll() as? HubReply.Given ?: return CommandFace(CommandLook.HUB_AWAY)
    val command = reply.value.singleOrNull() ?: return CommandFace(CommandLook.NOTHING_CHOSEN)
    return faceOf(command, before = null)
  }

  private fun faceOf(command: SavedCommand, before: TileTarget?): CommandFace {
    memory.replace(before, TileTarget(command.id, command.name))
    val look = when {
      command.waitsForYes -> CommandLook.WAITS_FOR_YES
      command.isRunning -> CommandLook.RUNNING
      command.asksFirst -> CommandLook.ASKS_FIRST
      command.lastStatus == "failed" -> CommandLook.FAILED
      command.lastStatus == "succeeded" -> CommandLook.DONE
      else -> CommandLook.READY
    }
    return CommandFace(look, command.name)
  }
}
