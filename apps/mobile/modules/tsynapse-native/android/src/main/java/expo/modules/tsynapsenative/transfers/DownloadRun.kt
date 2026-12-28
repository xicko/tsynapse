package expo.modules.tsynapsenative.transfers

import android.net.Uri
import android.os.Build
import androidx.annotation.RequiresApi
import expo.modules.tsynapsenative.logFailure
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.withContext
import okhttp3.Response
import java.io.IOException
import java.io.RandomAccessFile

private const val BUFFER = 256 shl 10
private const val BETWEEN_FLUSHES = 64L shl 20

internal class DownloadRun(
  private val api: FileApi,
  private val files: DownloadFiles,
  private val folders: PhoneFolders,
) {
  suspend fun fetch(record: Record, patience: Patience) {
    if (record.current.savedUri == null && !files.hasFinished(record.current)) receive(record, patience)
    if (folders.areThere) withContext(Dispatchers.IO) { putInFolder(record) }
  }

  @RequiresApi(Build.VERSION_CODES.Q)
  private suspend fun putInFolder(record: Record) {
    if (record.current.savedUri == null) {
      val stored = store(record) ?: return
      record.save { copy(savedUri = stored.uri.toString(), savedIn = stored.folder) }
    }
    val transfer = record.current
    if (folders.show(Uri.parse(transfer.savedUri))) return files.drop(transfer.id)
    record.save { copy(savedUri = null, savedIn = null) }
    if (transfer.isForThisPhone) throw FullPhoneException()
  }

  @RequiresApi(Build.VERSION_CODES.Q)
  private suspend fun store(record: Record): Stored? {
    val transfer = record.current
    val stored = try {
      folders.store(files.finished(transfer), transfer.mediaType, transfer.folderOnPhone) {
        record.show(Phase.CHECKING, it)
      }
    } catch (failure: IOException) {
      logFailure("putting a file into its folder", failure)
      null
    }
    if (stored == null && transfer.isForThisPhone) throw FullPhoneException()
    return stored
  }

  private suspend fun receive(record: Record, patience: Patience) {
    val transfer = record.current
    val origin = DownloadOrigin(api, record)
    val copy = if (folders.areThere && transfer.isForThisPhone) transfer.size else 0
    Part(record, files).use { part ->
      part.goOn()
      if (!files.hasRoomFor(transfer.size - part.received + copy)) throw FullPhoneException()
      while (!part.isWhole) receiveMore(record, part, origin, patience)
      if (part.hash() != transfer.sha256) throw DamagedFileException()
    }
    if (!withContext(Dispatchers.IO) { files.finish(transfer) }) throw FullPhoneException()
  }

  private suspend fun receiveMore(record: Record, part: Part, origin: DownloadOrigin, patience: Patience) {
    record.mustNotWaitForWifi()
    val before = part.received
    record.show(Phase.MOVING, before)
    try {
      origin.download(before) { part.take(it) }
      if (!part.isWhole) throw UnreachableException("the answer ended early")
    } catch (failure: TransferException) {
      val hasProgressed = part.received > before
      if (hasProgressed) patience.progressed()
      val reason = origin.reasonOf(failure, hasProgressed)
      if (!reason.mayPass || !patience.canWaitAfter(reason)) throw reason
    }
  }
}

private class Part(private val record: Record, files: DownloadFiles) : AutoCloseable {
  private val size = record.current.size
  private val digest = sha256()
  private val file = open(files)
  private var flushed = 0L

  var received = 0L
    private set

  val isWhole: Boolean
    get() = received >= size

  private fun open(files: DownloadFiles): RandomAccessFile {
    val part = files.part(record.id)
    part.parentFile?.mkdirs()
    return inFile { RandomAccessFile(part, "rw") }
  }

  suspend fun goOn() = withContext(Dispatchers.IO) {
    val kept = minOf(inFile { file.length() }, record.current.done, size)
    val buffer = ByteArray(BUFFER)
    while (received < kept) {
      ensureActive()
      val read = inFile { file.read(buffer, 0, minOf(buffer.size.toLong(), kept - received).toInt()) }
      if (read < 0) break
      digest.update(buffer, 0, read)
      received += read
      record.show(Phase.CHECKING, received)
    }
    inFile { file.setLength(received) }
    save()
  }

  fun take(response: Response) {
    val content = response.body?.byteStream() ?: throw UnreachableException("the answer is empty")
    val buffer = ByteArray(BUFFER)
    while (received < size) {
      val read = try {
        content.read(buffer, 0, minOf(buffer.size.toLong(), size - received).toInt())
      } catch (failure: IOException) {
        save()
        throw UnreachableException("the answer broke off", failure)
      }
      if (read < 0) break
      inFile { file.write(buffer, 0, read) }
      digest.update(buffer, 0, read)
      received += read
      record.show(Phase.MOVING, received)
      if (received - flushed >= BETWEEN_FLUSHES) save()
    }
    save()
  }

  fun hash(): String = digest.hex()

  override fun close() = file.close()

  private fun save() {
    inFile { file.fd.sync() }
    flushed = received
    record.save { copy(done = received) }
  }

  private fun <T> inFile(work: () -> T): T = try {
    work()
  } catch (failure: IOException) {
    throw FullPhoneException(failure)
  }
}
