package expo.modules.tsynapsenative.camera

import android.content.Context
import expo.modules.interfaces.permissions.Permissions
import expo.modules.kotlin.Promise
import expo.modules.kotlin.exception.Exceptions
import expo.modules.kotlin.functions.Coroutine
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import expo.modules.kotlin.records.Field
import expo.modules.kotlin.records.Record
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.transfers.Recipient
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.conflate
import kotlinx.coroutines.flow.merge
import kotlinx.coroutines.launch

private const val CHANGED = "onChanged"
private const val BETWEEN_CHANGES = 1_000L

internal class ChoiceRecord : Record {
  @Field val computerId: String = ""

  @Field val computerName: String = ""

  @Field val folder: String = ""

  @Field val everything: Boolean = false

  @Field val onlyCharging: Boolean = false

  fun toChoice() = CameraChoice(Recipient(computerId, computerName), folder, everything, onlyCharging)
}

class CameraModule : Module() {
  private val context: Context
    get() = appContext.reactContext?.applicationContext ?: throw Exceptions.ReactContextLost()

  private val photos: CameraPhotos
    get() = Services.of(context).cameraPhotos

  private var watching: Job? = null

  override fun definition() = ModuleDefinition {
    Name("TsynapseCamera")

    Events(CHANGED)

    OnStartObserving { watch() }
    OnStopObserving { stopWatching() }
    OnDestroy { stopWatching() }
    OnActivityEntersForeground { photos.phoneChanged() }

    AsyncFunction("read") Coroutine { -> photos.state() }

    AsyncFunction("askForAccess") { promise: Promise ->
      Permissions.askForPermissionsWithPermissionsManager(appContext.permissions, promise, *PhotoAccess.asksFor.toTypedArray())
    }

    AsyncFunction("choose") Coroutine { choice: ChoiceRecord -> photos.choose(choice.toChoice()) }

    AsyncFunction("turnOff") Coroutine { -> photos.turnOff() }
  }

  @Synchronized
  private fun watch() {
    if (watching?.isActive == true) return
    val changes = merge(photos.changes, whatPhotosWaitFor(context))
    watching = appContext.backgroundCoroutineScope.launch {
      changes.conflate().collect {
        sendEvent(CHANGED)
        delay(BETWEEN_CHANGES)
      }
    }
  }

  @Synchronized
  private fun stopWatching() {
    watching?.cancel()
    watching = null
  }
}
