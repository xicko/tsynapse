package expo.modules.tsynapsenative.shelves

import android.net.Uri
import expo.modules.tsynapsenative.documents.ContentReader
import expo.modules.tsynapsenative.documents.Document
import expo.modules.tsynapsenative.documents.Documents
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.transfers.Direction
import expo.modules.tsynapsenative.transfers.FileApi
import expo.modules.tsynapsenative.transfers.Introduction
import expo.modules.tsynapsenative.transfers.PieceBody
import expo.modules.tsynapsenative.transfers.RefusedException
import expo.modules.tsynapsenative.transfers.Transfer
import expo.modules.tsynapsenative.transfers.TransferException
import expo.modules.tsynapsenative.transfers.UnreachableException
import expo.modules.tsynapsenative.transfers.hex
import expo.modules.tsynapsenative.transfers.mayPass
import expo.modules.tsynapsenative.transfers.sha256
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.ensureActive
import java.io.IOException

private const val HASH_BUFFER = 1 shl 18

internal sealed interface SendResult {
  data class Arrived(val sha256: String) : SendResult

  data object NotNow : SendResult

  data class Stopped(val reason: Reason, val detail: String? = null, val mayPassSoon: Boolean = false) : SendResult
}

internal class ShelfSender(
  private val api: FileApi,
  private val documents: Documents,
  private val now: () -> Long = System::currentTimeMillis,
) {
  suspend fun send(hubUrl: String, order: ShelfOrder, picture: Picture, uri: Uri): SendResult {
    val document = documents.describe(uri) ?: return SendResult.NotNow
    if (now() - (document.modifiedAt ?: 0) in 0 until order.quietFor) return SendResult.NotNow
    return ContentReader { documents.open(uri) }.use { content ->
      val sha256 = hashOf(content, document) ?: return SendResult.NotNow
      if (order.hasSent(sha256)) return SendResult.Arrived(sha256)
      val file = Transfer(
        id = keyOf(picture, sha256),
        direction = Direction.UPLOAD,
        hubUrl = hubUrl,
        name = picture.name,
        size = document.size,
        startedAt = picture.takenAt,
        sha256 = sha256,
      )
      val introduction = try {
        api.introduce(file, order.computer.id, file.id, sha256, order.shelfFor(picture))
      } catch (failure: TransferException) {
        logFailure("introducing a picture", failure)
        return refusedByHub(failure)
      }
      if (!introduction.isShelved) return SendResult.Stopped(Reason.COMPUTER_TOO_OLD)
      try {
        sendTo(introduction, content, document.size)
        SendResult.Arrived(sha256)
      } catch (failure: TransferException) {
        logFailure("sending a picture", failure)
        refusedByComputer(failure)
      }
    }
  }

  private suspend fun sendTo(introduction: Introduction, content: ContentReader, size: Long) {
    val (computer, uploadId) = introduction
    val upload = api.find(computer, uploadId)
    var reached = upload.received
    while (reached < size) {
      val piece = PieceBody(content, reached, minOf(upload.mostPerChunk, size - reached)) {}
      reached = api.append(computer, uploadId, reached, piece)
    }
  }

  private fun refusedByHub(failure: TransferException): SendResult = when {
    failure is RefusedException && failure.isAboutShelves -> SendResult.Stopped(Reason.HUB_TOO_OLD)
    failure is RefusedException -> SendResult.Stopped(Reason.COMPUTER_REFUSES, failure.detail)
    else -> SendResult.Stopped(Reason.HUB_AWAY, mayPassSoon = true)
  }

  private fun refusedByComputer(failure: TransferException): SendResult = when {
    failure is RefusedException && failure.status >= 500 && !failure.mayPass ->
      SendResult.Stopped(Reason.COMPUTER_REFUSES, failure.detail)

    failure is UnreachableException || failure.mayPass -> SendResult.Stopped(Reason.COMPUTER_AWAY, mayPassSoon = true)

    else -> SendResult.NotNow
  }

  private suspend fun hashOf(content: ContentReader, document: Document): String? = try {
    val digest = sha256()
    val buffer = ByteArray(HASH_BUFFER)
    var hashed = 0L
    do {
      currentCoroutineContext().ensureActive()
      val read = content.read(hashed, buffer)
      digest.update(buffer, 0, read)
      hashed += read
    } while (read == buffer.size)
    val isWhole = hashed == document.size && documents.isUnchanged(document.uri, document.size, document.modifiedAt)
    if (isWhole) digest.hex() else null
  } catch (failure: IOException) {
    logFailure("reading a picture", failure)
    null
  }

  private fun keyOf(picture: Picture, sha256: String): String =
    sha256().apply { update("${picture.id} ${picture.takenAt} $sha256".toByteArray()) }.hex()
}
