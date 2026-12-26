package expo.modules.tsynapsenative.tiles

import android.content.Context
import expo.modules.kotlin.exception.Exceptions
import expo.modules.kotlin.functions.Coroutine
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.Services

class TilesModule : Module() {
  private val context: Context
    get() = appContext.reactContext?.applicationContext ?: throw Exceptions.ReactContextLost()

  private val waker: Waker
    get() = Services.of(context).waker

  override fun definition() = ModuleDefinition {
    Name("TsynapseTiles")

    Function("chosen") { waker.chosen?.id }

    AsyncFunction("choose") Coroutine { id: String, name: String ->
      waker.choose(Chosen(id, name))
      offerTile(appContext.currentActivity, WakeTile::class.java, R.string.tsynapse_tile_wake, R.drawable.tsynapse_tile_wake)
    }
  }
}
