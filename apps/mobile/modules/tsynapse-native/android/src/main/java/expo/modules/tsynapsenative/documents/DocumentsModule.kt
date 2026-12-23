package expo.modules.tsynapsenative.documents

import android.content.Context
import android.net.Uri
import expo.modules.kotlin.activityresult.AppContextActivityResultLauncher
import expo.modules.kotlin.exception.CodedException
import expo.modules.kotlin.exception.Exceptions
import expo.modules.kotlin.functions.Coroutine
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import expo.modules.kotlin.sharedobjects.SharedObject
import java.io.File
import java.io.IOException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

private class ChangedDocumentException :
  CodedException("ERR_DOCUMENT_CHANGED", "The chosen file changed or is gone.", null)

private class NoRoomForCopyException(cause: IOException) :
  CodedException("ERR_NO_ROOM", "This phone has no room for a copy of the chosen file.", cause)

internal class OpenDocument(
  private val documents: Documents,
  private val uri: Uri,
  private val size: Long,
  private val modifiedAt: Long?,
) : SharedObject() {
  private val content = ContentReader { documents.open(uri) }
  private var checked = false

  @Synchronized
  fun read(offset: Long, length: Int): ByteArray {
    if (!checked && !documents.isUnchanged(uri, size, modifiedAt)) throw ChangedDocumentException()
    checked = true
    val bytes = ByteArray(length)
    val filled = content.read(offset, bytes)
    return if (filled == length) bytes else bytes.copyOf(filled)
  }

  @Synchronized
  fun close() = content.close()

  override fun sharedObjectDidRelease() = close()
}

class DocumentsModule : Module() {
  private val context: Context
    get() = appContext.reactContext?.applicationContext ?: throw Exceptions.ReactContextLost()

  private val documents by lazy { Documents(context) }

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

    AsyncFunction("copy") Coroutine { uri: Uri, target: Uri ->
      withContext(Dispatchers.IO) { copy(uri, target) }
    }

    Function("giveBack") { uri: Uri -> documents.giveAccessBack(uri) }
    Function("giveBackAllBut") { kept: List<Uri> -> documents.giveBackAllBut(kept.toSet()) }

    Class("OpenDocument", OpenDocument::class) {
      Constructor { uri: Uri, size: Long, modifiedAt: Long? -> OpenDocument(documents, uri, size, modifiedAt) }

      AsyncFunction("read") Coroutine { document: OpenDocument, offset: Long, length: Int ->
        withContext(Dispatchers.IO) { document.read(offset, length) }
      }

      Function("close") { document: OpenDocument -> document.close() }
    }
  }

  private fun take(uri: Uri): Map<String, Any?>? {
    val lasts = documents.keepAccess(uri)
    val document = documents.describe(uri)
    if (document == null && lasts) documents.giveAccessBack(uri)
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

  private fun copy(uri: Uri, target: Uri) {
    try {
      documents.copy(uri, File(requireNotNull(target.path) { "the copy has no path" }))
    } catch (full: NoRoomException) {
      throw NoRoomForCopyException(full)
    }
  }
}
