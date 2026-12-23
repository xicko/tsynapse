package expo.modules.tsynapsenative.update

import expo.modules.tsynapsenative.transfers.Alarm
import expo.modules.tsynapsenative.transfers.DamagedFileException
import expo.modules.tsynapsenative.transfers.FileApi
import expo.modules.tsynapsenative.transfers.FullPhoneException
import expo.modules.tsynapsenative.transfers.Patience
import expo.modules.tsynapsenative.transfers.ShortPatience
import expo.modules.tsynapsenative.transfers.UnreachableException
import expo.modules.tsynapsenative.transfers.WifiNeededException
import expo.modules.tsynapsenative.transfers.hex
import expo.modules.tsynapsenative.transfers.sha256
import expo.modules.tsynapsenative.transfers.untilAnswered
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import okhttp3.Response
import java.io.File
import java.io.FileOutputStream
import java.io.IOException
import java.io.InputStream

private const val BUFFER = 256 shl 10
private const val BETWEEN_LOOKS = 1L shl 20
private const val SPARE_BYTES = 50L shl 20

internal class AppDownload(
  cache: File,
  private val api: FileApi,
  private val freeSpace: (File) -> Long = File::getUsableSpace,
  private val patience: () -> Patience = { ShortPatience(Alarm()) },
) {
  private val folder = File(cache, "update")

  suspend fun fetch(
    hubUrl: String,
    offer: OfferedApp,
    mayMove: () -> Boolean,
    reached: (Long) -> Unit,
  ): File = withContext(Dispatchers.IO) {
    val finished = finished(offer)
    if (finished.length() == offer.size) return@withContext finished
    val part = part(offer)
    folder.mkdirs()
    if (part.length() > offer.size) part.delete()
    if (freeSpace(folder) < 2 * offer.size - part.length() + SPARE_BYTES) throw FullPhoneException()
    val patience = patience()
    untilAnswered(patience) { receive(hubUrl, offer, part, mayMove, patience, reached) }
    if (digestOf(part) != offer.sha256) {
      part.delete()
      throw DamagedFileException()
    }
    if (!part.renameTo(finished)) throw FullPhoneException()
    finished
  }

  fun dropAllBut(offer: OfferedApp?) {
    val kept = offer?.let { setOf(part(it).name, finished(it).name) }.orEmpty()
    folder.listFiles()?.filter { it.name !in kept }?.forEach(File::delete)
  }

  private suspend fun receive(
    hubUrl: String,
    offer: OfferedApp,
    part: File,
    mayMove: () -> Boolean,
    patience: Patience,
    reached: (Long) -> Unit,
  ) {
    val before = part.length()
    reached(before)
    if (before == offer.size) return
    if (!mayMove()) throw WifiNeededException()
    try {
      api.downloadProgram(hubUrl, offer.name, offer.sha256, before) { response ->
        append(response, part, offer.size, mayMove, reached)
      }
    } finally {
      if (part.length() > before) patience.progressed()
    }
    if (part.length() < offer.size) throw UnreachableException("the answer ended early")
  }

  private fun append(
    response: Response,
    part: File,
    size: Long,
    mayMove: () -> Boolean,
    reached: (Long) -> Unit,
  ) {
    val content = response.body?.byteStream() ?: throw UnreachableException("the answer is empty")
    var received = part.length()
    writing { FileOutputStream(part, true) }.use { file ->
      val buffer = ByteArray(BUFFER)
      var nextLook = received + BETWEEN_LOOKS
      while (received < size) {
        if (received >= nextLook) {
          if (!mayMove()) throw WifiNeededException()
          nextLook = received + BETWEEN_LOOKS
        }
        val read = read(content, buffer, size - received)
        if (read < 0) break
        writing { file.write(buffer, 0, read) }
        received += read
        reached(received)
      }
      writing { file.fd.sync() }
    }
  }

  private fun read(content: InputStream, buffer: ByteArray, most: Long): Int = try {
    content.read(buffer, 0, minOf(buffer.size.toLong(), most).toInt())
  } catch (failure: IOException) {
    throw UnreachableException("the answer broke off", failure)
  }

  private fun <T> writing(work: () -> T): T = try {
    work()
  } catch (failure: IOException) {
    throw FullPhoneException(failure)
  }

  private fun digestOf(file: File): String {
    val digest = sha256()
    file.inputStream().use { content ->
      val buffer = ByteArray(BUFFER)
      while (true) {
        val read = content.read(buffer)
        if (read < 0) break
        digest.update(buffer, 0, read)
      }
    }
    return digest.hex()
  }

  private fun part(offer: OfferedApp) = File(folder, "${offer.sha256}.part")

  private fun finished(offer: OfferedApp) = File(folder, "${offer.sha256}.apk")
}
