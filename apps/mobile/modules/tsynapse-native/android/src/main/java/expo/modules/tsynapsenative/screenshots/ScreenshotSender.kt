package expo.modules.tsynapsenative.screenshots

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
import expo.modules.tsynapsenative.transfers.Shelf
import expo.modules.tsynapsenative.transfers.Transfer
import expo.modules.tsynapsenative.transfers.TransferException
import expo.modules.tsynapsenative.transfers.UnreachableException
import expo.modules.tsynapsenative.transfers.hex
import expo.modules.tsynapsenative.transfers.mayPass
import expo.modules.tsynapsenative.transfers.sha256
import java.io.IOException

private const val HASH_BUFFER = 1 shl 18
private const val KIND = "screenshot"

internal sealed interface SendResult {
  data object Arrived : SendResult

  data object NotNow : SendResult

  data class Stopped(val reason: Reason, val detail: String? = null, val mayPassSoon: Boolean = false) : SendResult
}

internal class ScreenshotSender(private val api: FileApi, private val documents: Documents) {
  suspend fun send(hubUrl: String, computerId: String, screenshot: Screenshot, uri: Uri): SendResult {
    val document = documents.describe(uri) ?: return SendResult.NotNow
    return ContentReader { documents.open(uri) }.use { content ->
      val sha256 = hashOf(content, document) ?: return SendResult.NotNow
      val file = Transfer(
        id = keyOf(screenshot, sha256),
        direction = Direction.UPLOAD,
        hubUrl = hubUrl,
        name = screenshot.name,
        size = document.size,
        startedAt = screenshot.takenAt,
        sha256 = sha256,
      )
      val introduction = try {
        api.introduce(file, computerId, file.id, sha256, Shelf(KIND, screenshot.takenAt))
      } catch (failure: TransferException) {
        logFailure("introducing a screenshot", failure)
        return refusedByHub(failure)
      }
      if (!introduction.isShelved) return SendResult.Stopped(Reason.COMPUTER_TOO_OLD)
      try {
        sendTo(introduction, content, document.size)
        SendResult.Arrived
      } catch (failure: TransferException) {
        logFailure("sending a screenshot", failure)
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

  private fun hashOf(content: ContentReader, document: Document): String? = try {
    val digest = sha256()
    val buffer = ByteArray(HASH_BUFFER)
    var hashed = 0L
    do {
      val read = content.read(hashed, buffer)
      digest.update(buffer, 0, read)
      hashed += read
    } while (read == buffer.size)
    val isWhole = hashed == document.size && documents.isUnchanged(document.uri, document.size, document.modifiedAt)
    if (isWhole) digest.hex() else null
  } catch (failure: IOException) {
    logFailure("reading a screenshot", failure)
    null
  }

  private fun keyOf(screenshot: Screenshot, sha256: String): String =
    sha256().apply { update("${screenshot.documentId} ${screenshot.takenAt} $sha256".toByteArray()) }.hex()
}
