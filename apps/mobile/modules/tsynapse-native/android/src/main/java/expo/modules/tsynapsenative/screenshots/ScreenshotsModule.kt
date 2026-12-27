package expo.modules.tsynapsenative.screenshots

import android.content.Context
import android.net.Uri
import android.widget.Toast
import expo.modules.kotlin.activityresult.AppContextActivityResultLauncher
import expo.modules.kotlin.exception.Exceptions
import expo.modules.kotlin.functions.Coroutine
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.documents.FolderPickerContract
import expo.modules.tsynapsenative.documents.PickRequest
import expo.modules.tsynapsenative.transfers.Recipient
import expo.modules.tsynapsenative.wordOfThePhone
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

class ScreenshotsModule : Module() {
  private val context: Context
    get() = appContext.reactContext?.applicationContext ?: throw Exceptions.ReactContextLost()

  private val screenshots: Screenshots
    get() = Services.of(context).screenshots

  private lateinit var folderPicker: AppContextActivityResultLauncher<PickRequest, Uri?>

  override fun definition() = ModuleDefinition {
    Name("TsynapseScreenshots")

    RegisterActivityContracts {
      folderPicker = registerForActivityResult(FolderPickerContract())
    }

    AsyncFunction("read") Coroutine { -> screenshots.state() }

    AsyncFunction("turnOn") Coroutine { computerId: String, computerName: String ->
      val known = withContext(Dispatchers.IO) { screenshots.readableFolder }
      val chosen = known ?: askForTheFolder()
      when {
        chosen == null -> "cancelled"
        screenshots.turnOn(chosen, Recipient(computerId, computerName)) -> "on"
        else -> "other-folder"
      }
    }

    AsyncFunction("turnOff") Coroutine { -> screenshots.turnOff() }
  }

  private suspend fun askForTheFolder(): Uri? {
    withContext(Dispatchers.Main) {
      val use = wordOfThePhone(context, R.string.tsynapse_setting_use_folder)
      val allow = wordOfThePhone(context, R.string.tsynapse_setting_allow)
      Toast.makeText(context, context.getString(R.string.tsynapse_use_this_folder, use, allow), Toast.LENGTH_LONG).show()
    }
    return folderPicker.launch(PickRequest(multiple = false, startIn = screenshots.usualPlace.toString()))
  }
}
