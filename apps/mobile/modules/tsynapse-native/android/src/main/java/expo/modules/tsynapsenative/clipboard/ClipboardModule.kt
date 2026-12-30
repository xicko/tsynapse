package expo.modules.tsynapsenative.clipboard

import android.content.Context
import expo.modules.kotlin.exception.Exceptions
import expo.modules.kotlin.functions.Coroutine
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.root.RootResult
import expo.modules.tsynapsenative.tiles.THERE
import expo.modules.tsynapsenative.tiles.offerTile

class ClipboardModule : Module() {
  private val context: Context
    get() = appContext.reactContext?.applicationContext ?: throw Exceptions.ReactContextLost()

  private val services: Services
    get() = Services.of(context)

  override fun definition() = ModuleDefinition {
    Name("TsynapseClipboard")

    Function("offer") { isShared: Boolean -> services.clipboard.waysToSend.offer(isShared) }

    Function("takesCopies") { services.settings.takesCopies }

    Function("takeCopies") { enabled: Boolean -> services.takeCopies(enabled) }

    Function("sendsCopies") { services.clipboard.copiesOut.run { if (isPossible) isOn else null } }

    AsyncFunction("sendCopies") Coroutine { enabled: Boolean ->
      val result = if (enabled) services.clipboard.copiesOut.turnOn() else RootResult.DONE.also { services.clipboard.copiesOut.turnOff() }
      result.value
    }

    Function("trustedApps") {
      services.clipboard.trustedApps.all().map { mapOf("packageName" to it.packageName, "name" to it.name) }
    }

    Function("forgetApp") { packageName: String -> services.clipboard.trustedApps.forget(packageName) }

    Function("hasTile") { services.settings.hasSendTile }

    AsyncFunction("addTile") Coroutine { ->
      val outcome =
        offerTile(appContext.currentActivity, SendTile::class.java, R.string.tsynapse_tile_send, R.drawable.tsynapse_tile_send)
      if (outcome == THERE) services.settings.hasSendTile = true
      outcome
    }
  }
}
