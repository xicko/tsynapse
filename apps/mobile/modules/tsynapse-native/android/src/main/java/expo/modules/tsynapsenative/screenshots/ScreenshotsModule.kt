package expo.modules.tsynapsenative.screenshots

import android.net.Uri
import expo.modules.kotlin.activityresult.AppContextActivityResultLauncher
import expo.modules.kotlin.exception.Exceptions
import expo.modules.kotlin.functions.Coroutine
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.documents.FolderPickerContract
import expo.modules.tsynapsenative.documents.PickRequest
import expo.modules.tsynapsenative.transfers.Recipient
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

class ScreenshotsModule : Module() {
  private val screenshots: Screenshots
    get() = Services.of(appContext.reactContext?.applicationContext ?: throw Exceptions.ReactContextLost()).screenshots

  private lateinit var folderPicker: AppContextActivityResultLauncher<PickRequest, Uri?>

  override fun definition() = ModuleDefinition {
    Name("TsynapseScreenshots")

    RegisterActivityContracts {
      folderPicker = registerForActivityResult(FolderPickerContract())
    }

    AsyncFunction("read") Coroutine { -> screenshots.state() }

    AsyncFunction("turnOn") Coroutine { computerId: String, computerName: String ->
      val known = withContext(Dispatchers.IO) { screenshots.readableFolder }
      val chosen = known ?: folderPicker.launch(PickRequest(multiple = false, startIn = screenshots.usualPlace.toString()))
      when {
        chosen == null -> "cancelled"
        screenshots.turnOn(chosen, Recipient(computerId, computerName)) -> "on"
        else -> "other-folder"
      }
    }

    AsyncFunction("turnOff") Coroutine { -> screenshots.turnOff() }
  }
}
