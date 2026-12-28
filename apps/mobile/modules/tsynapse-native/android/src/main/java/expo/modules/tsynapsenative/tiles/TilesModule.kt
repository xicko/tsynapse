package expo.modules.tsynapsenative.tiles

import android.content.Context
import expo.modules.kotlin.exception.Exceptions
import expo.modules.kotlin.functions.Coroutine
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.commands.CommandTile
import expo.modules.tsynapsenative.commands.Presser

class TilesModule : Module() {
  private val context: Context
    get() = appContext.reactContext?.applicationContext ?: throw Exceptions.ReactContextLost()

  private val waker: Waker
    get() = Services.of(context).waker

  private val presser: Presser
    get() = Services.of(context).commands.presser

  override fun definition() = ModuleDefinition {
    Name("TsynapseTiles")

    Function("chosenCommand") { presser.chosen?.id }

    AsyncFunction("chooseCommand") Coroutine { id: String, name: String ->
      presser.choose(TileTarget(id, name))
      offerTile(appContext.currentActivity, CommandTile::class.java, R.string.tsynapse_tile_command, R.drawable.tsynapse_tile_command)
    }

    Function("chosen") { waker.chosen?.id }

    AsyncFunction("choose") Coroutine { id: String, name: String ->
      waker.choose(TileTarget(id, name))
      offerTile(appContext.currentActivity, WakeTile::class.java, R.string.tsynapse_tile_wake, R.drawable.tsynapse_tile_wake)
    }
  }
}
