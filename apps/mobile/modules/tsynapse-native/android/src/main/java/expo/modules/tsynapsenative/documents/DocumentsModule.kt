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
      withContext(Dispatchers.IO) { chosen.mapNotNull(::take) }
    }

    AsyncFunction("putDown") Coroutine { uri: Uri ->
      withContext(Dispatchers.IO) { held.putDown(uri) }
    }
  }

  private fun take(uri: Uri): Map<String, Any?>? {
    val lasts = held.take(uri)
    val document = Documents(context).describe(uri)
    if (document == null) held.putDown(uri)
    return document?.let {
      mapOf(
        "uri" to uri.toString(),
        "name" to it.name,
        "mediaType" to it.mediaType,
        "sizeBytes" to it.size,
        "modifiedAt" to it.modifiedAt,
        "lasts" to lasts,
      )
    }
  }
}
