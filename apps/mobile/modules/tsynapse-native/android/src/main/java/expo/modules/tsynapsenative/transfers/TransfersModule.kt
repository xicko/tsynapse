package expo.modules.tsynapsenative.transfers

import android.content.ActivityNotFoundException
import android.content.Context
import android.content.Intent
import android.net.Uri
import expo.modules.kotlin.exception.CodedException
import expo.modules.kotlin.exception.Exceptions
import expo.modules.kotlin.functions.Coroutine
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import expo.modules.kotlin.records.Field
import expo.modules.kotlin.records.Record
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.documents.NoRoomException
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.conflate
import kotlinx.coroutines.launch
import java.io.IOException

private const val CHANGED = "onChanged"
private const val ENDED = "onEnded"
private const val BETWEEN_CHANGES = 300L
private const val MORE_FOR_EACH = 2L

private class NoRoomForCopyException(cause: IOException) :
  CodedException("ERR_NO_ROOM", "This phone has no space for a copy of the chosen file.", cause)

private class FileNotReadableException(cause: IOException) :
  CodedException("ERR_FILE_NOT_READABLE", "The chosen file cannot be read.", cause)

private class FileMissingException : CodedException("ERR_FILE_MISSING", "The file is no longer on this phone.", null)

private class NoAppForFileException(cause: ActivityNotFoundException) :
  CodedException("ERR_NO_APP", "No app on this phone opens this file.", cause)

internal class ChosenFile : Record {
  @Field val uri: Uri = Uri.EMPTY

  @Field val name: String = ""

  @Field val sizeBytes: Long = 0

  @Field val mediaType: String? = null

  @Field val modifiedAt: Long? = null

  @Field val lasts: Boolean = true

  fun toChosen() = Chosen(uri, name, sizeBytes, mediaType, modifiedAt, lasts)
}

internal class UploadOptions : Record {
  @Field val keepSeconds: Long? = null

  @Field val recipientId: String? = null

  @Field val recipientName: String? = null

  @Field val toPhone: Boolean = false

  @Field val group: GroupOfFiles? = null

  @Field val folder: String? = null

  @Field val key: String? = null

  fun toDelivery() = Delivery(
    keepSeconds = keepSeconds,
    recipient = recipientId?.let { Recipient(it, recipientName.orEmpty(), isPhone = toPhone) },
    group = group?.toGroup(),
    folder = folder,
    key = key,
  )
}

class TransfersModule : Module() {
  private val context: Context
    get() = appContext.reactContext?.applicationContext ?: throw Exceptions.ReactContextLost()

  private val transfers: Transfers
    get() = Services.of(context).transfers

  private var watching: Job? = null

  override fun definition() = ModuleDefinition {
    Name("TsynapseTransfers")

    Events(CHANGED, ENDED)

    OnStartObserving { watch() }
    OnStopObserving { stopWatching() }
    OnDestroy { stopWatching() }

    Function("list") { transfers.now().map(ShownTransfer::toMap) }

    Function("wake") { transfers.engine.wake() }

    Function("handsOutFiles") { transfers.handsOutFiles }

    AsyncFunction("takeOver") Coroutine { earlier: List<EarlierTransfer> ->
      transfers.takeOver(earlier.map(EarlierTransfer::toTransfer))
    }

    AsyncFunction("upload") Coroutine { id: String, file: ChosenFile, options: UploadOptions ->
      readable { transfers.upload(id, file.toChosen(), options.toDelivery()) }
    }

    AsyncFunction("download") Coroutine { files: List<FileOnHub>, group: GroupOfFiles? ->
      val together = group?.toGroup()
      transfers.download(files.map { it.toTransfer(together) })
    }

    AsyncFunction("choose") Coroutine { id: String, file: ChosenFile ->
      readable { transfers.choose(id, file.toChosen()) }
    }

    AsyncFunction("pause") Coroutine { ids: List<String> -> transfers.engine.pause(ids).let { } }
    AsyncFunction("resume") Coroutine { ids: List<String> -> transfers.engine.goOn(ids) }
    AsyncFunction("takeTheHub") Coroutine { ids: List<String> -> transfers.takeTheHub(ids) }
    AsyncFunction("allowMobileData") Coroutine { ids: List<String> -> transfers.engine.useMobileData(ids) }
    AsyncFunction("open") { id: String -> start(openIntent(saved(id))) }
    AsyncFunction("openAddress") { address: Uri, mediaType: String, name: String ->
      start(openAddressIntent(address, mediaType, name))
    }
    AsyncFunction("share") { id: String -> start(shareIntent(listOf(saved(id)))) }
    AsyncFunction("cancel") Coroutine { ids: List<String> -> transfers.engine.cancel(ids) }
  }

  private fun saved(id: String): SavedFile = transfers.savedFile(id) ?: throw FileMissingException()

  private fun start(intent: Intent) = try {
    (appContext.currentActivity ?: context).startActivity(intent)
  } catch (failure: ActivityNotFoundException) {
    throw NoAppForFileException(failure)
  }

  private suspend fun readable(keep: suspend () -> Unit) = try {
    keep()
  } catch (full: NoRoomException) {
    throw NoRoomForCopyException(full)
  } catch (failure: IOException) {
    throw FileNotReadableException(failure)
  }

  @Synchronized
  private fun watch() {
    if (watching?.isActive == true) return
    val shown = transfers
    watching = appContext.backgroundCoroutineScope.launch {
      launch { shown.told.collect { sendEvent(ENDED, it.toMap()) } }
      shown.changes.conflate().collect {
        val pictured = shown.now().map(ShownTransfer::toMap)
        sendEvent(CHANGED, mapOf("transfers" to pictured))
        delay(BETWEEN_CHANGES + pictured.size * MORE_FOR_EACH)
      }
    }
  }

  @Synchronized
  private fun stopWatching() {
    watching?.cancel()
    watching = null
  }
}
