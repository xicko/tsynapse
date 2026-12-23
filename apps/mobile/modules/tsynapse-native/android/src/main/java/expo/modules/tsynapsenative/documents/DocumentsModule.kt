package expo.modules.tsynapsenative.documents

import android.content.Context
import android.net.Uri
import expo.modules.kotlin.activityresult.AppContextActivityResultLauncher
import expo.modules.kotlin.exception.Exceptions
import expo.modules.kotlin.functions.Coroutine
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import expo.modules.tsynapsenative.Services
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

class DocumentsModule : Module() {
  private val context: Context
    get() = appContext.reactContext?.applicationContext ?: throw Exceptions.ReactContextLost()

  private val held: HeldDocuments
    get() = Services.of(context).transfers.held

  private lateinit var picker: AppContextActivityResultLauncher<PickRequest, List<Uri>>

  override fun definition() = ModuleDefinition {
    Name("TsynapseDocuments")

    RegisterActivityContracts {
      picker = registerForActivityResult(DocumentPickerContract())
    }

    AsyncFunction("pick") Coroutine { multiple: Boolean ->
      val chosen = picker.launch(PickRequest(multiple))
      withContext(Dispatchers.IO) { chosen.mapNotNull(held::pickUp) }
    }

    AsyncFunction("putDown") Coroutine { uri: Uri ->
      withContext(Dispatchers.IO) { held.putDown(uri) }
    }
  }
}
