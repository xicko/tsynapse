package expo.modules.tsynapsenative.commands

import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.tiles.HubTile
import kotlinx.coroutines.CoroutineStart
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.launch

internal class CommandTile : HubTile() {
  private val starting = scope.async(Dispatchers.IO, CoroutineStart.LAZY) { Services.of(this@CommandTile).commands.presser }

  override suspend fun follow() = coroutineScope {
    val presser = starting.await()
    launch { presser.face.collect(::draw) }
    launch(Dispatchers.IO) { presser.follow() }
    Unit
  }

  override fun press() {
    scope.launch {
      val presser = starting.await()
      when {
        presser.mayRun -> presser.run()
        presser.face.value.look != CommandLook.RUNNING -> open(pageOf(presser.chosen?.id))
      }
    }
  }

  private fun draw(face: CommandFace) =
    draw(face.name ?: getString(R.string.tsynapse_tile_command), getString(face.look.text), isActive = face.look == CommandLook.RUNNING)
}

internal fun pageOf(commandId: String?): Map<String, String> =
  mapOf("category" to "jobs") + listOfNotNull(commandId?.let { "jobId" to it })

internal val CommandLook.text: Int
  get() = when (this) {
    CommandLook.NO_HUB -> R.string.tsynapse_tile_no_hub
    CommandLook.NOTHING_CHOSEN -> R.string.tsynapse_tile_choose
    CommandLook.ASKING -> R.string.tsynapse_tile_asking
    CommandLook.READY -> R.string.tsynapse_command_ready
    CommandLook.RUNNING -> R.string.tsynapse_command_running
    CommandLook.DONE -> R.string.tsynapse_command_done
    CommandLook.FAILED -> R.string.tsynapse_command_failed
    CommandLook.ASKS_FIRST -> R.string.tsynapse_command_asks_first
    CommandLook.WAITS_FOR_YES -> R.string.tsynapse_command_waits
    CommandLook.REFUSED -> R.string.tsynapse_command_refused
    CommandLook.HUB_AWAY -> R.string.tsynapse_tile_hub_away
  }
