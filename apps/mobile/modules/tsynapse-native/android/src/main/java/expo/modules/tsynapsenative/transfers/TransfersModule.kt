package expo.modules.tsynapsenative.transfers

import android.content.Context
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
import java.io.IOException
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.conflate
import kotlinx.coroutines.launch

private const val CHANGED = "onChanged"
private const val ENDED = "onEnded"
private const val BETWEEN_CHANGES = 300L

private class NoRoomForCopyException(cause: IOException) :
  CodedException("ERR_NO_ROOM", "This phone has no room for a copy of the chosen file.", cause)

private class FileNotReadableException(cause: IOException) :
  CodedException("ERR_FILE_NOT_READABLE", "The chosen file cannot be read.", cause)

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

  val recipient: Recipient?
    get() = recipientId?.let { Recipient(it, recipientName.orEmpty()) }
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

    Function("list") { transfers.now().map(Pictured::toMap) }

    Function("wake") { transfers.engine.wake() }

    AsyncFunction("takeOver") Coroutine { earlier: List<EarlierTransfer> ->
      transfers.takeOver(earlier.map(EarlierTransfer::toTransfer))
    }

    AsyncFunction("upload") Coroutine { id: String, file: ChosenFile, options: UploadOptions ->
      readable { transfers.upload(id, file.toChosen(), options.keepSeconds, options.recipient) }
    }

    AsyncFunction("download") Coroutine { id: String, file: FileOnHub -> transfers.download(id, file.toTransfer()) }

    AsyncFunction("choose") Coroutine { id: String, file: ChosenFile ->
      readable { transfers.choose(id, file.toChosen()) }
    }

    AsyncFunction("pause") Coroutine { id: String -> transfers.engine.pause(listOf(id)).let { } }
    AsyncFunction("resume") Coroutine { id: String -> transfers.engine.goOn(listOf(id)) }
    AsyncFunction("takeTheHub") Coroutine { id: String -> transfers.takeTheHub(id) }
    AsyncFunction("allowMobileData") Coroutine { id: String -> transfers.engine.useMobileData(listOf(id)) }
    AsyncFunction("cancel") Coroutine { id: String -> transfers.engine.cancel(id) }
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
      launch { shown.endings.collect { sendEvent(ENDED, it.toMap()) } }
      shown.changes.conflate().collect {
        sendEvent(CHANGED, mapOf("transfers" to shown.now().map(Pictured::toMap)))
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
