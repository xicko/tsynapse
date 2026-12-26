package expo.modules.tsynapsenative.documents

import android.content.Context
import android.net.Uri
import expo.modules.kotlin.activityresult.AppContextActivityResultLauncher
import expo.modules.kotlin.exception.CodedException
import expo.modules.kotlin.exception.Exceptions
import expo.modules.kotlin.functions.Coroutine
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import expo.modules.tsynapsenative.Services
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import java.io.IOException

private class FolderNotReadableException(cause: IOException) :
  CodedException("ERR_FOLDER_NOT_READABLE", "The chosen folder cannot be read.", cause)

class DocumentsModule : Module() {
  private val context: Context
    get() = appContext.reactContext?.applicationContext ?: throw Exceptions.ReactContextLost()

  private val held: HeldDocuments
    get() = Services.of(context).transfers.held

  private lateinit var picker: AppContextActivityResultLauncher<PickRequest, List<Uri>>
  private lateinit var folderPicker: AppContextActivityResultLauncher<PickRequest, Uri?>

  override fun definition() = ModuleDefinition {
    Name("TsynapseDocuments")

    RegisterActivityContracts {
      picker = registerForActivityResult(DocumentPickerContract())
      folderPicker = registerForActivityResult(FolderPickerContract())
    }

    AsyncFunction("pick") Coroutine { multiple: Boolean ->
      val chosen = picker.launch(PickRequest(multiple))
      withContext(Dispatchers.IO) { chosen.mapNotNull(held::pickUp) }
    }

    AsyncFunction("pickFolder") Coroutine { most: Int, mostCounted: Int ->
      folderPicker.launch(PickRequest(multiple = false))?.let { tree ->
        withContext(Dispatchers.IO) { open(tree, most, mostCounted) }
      }
    }

    AsyncFunction("putDown") Coroutine { uri: Uri ->
      withContext(Dispatchers.IO) { held.putDown(uri) }
    }
  }

  private fun open(tree: Uri, most: Int, mostCounted: Int): Map<String, Any?> = try {
    val folders = FolderReader(context.contentResolver, Documents(context))
    val files = held.pickUpFolder(tree) { folders.read(tree, most, mostCounted) }
    mapOf("files" to files, "count" to files.size)
  } catch (tooMany: TooManyFilesException) {
    mapOf("files" to emptyList<Any>(), "count" to tooMany.count)
  } catch (failure: IOException) {
    throw FolderNotReadableException(failure)
  }
}
