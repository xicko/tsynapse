package expo.modules.tsynapsenative.transfers

import expo.modules.tsynapsenative.documents.ContentReader
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.withContext
import java.io.Closeable
import java.io.IOException
import java.security.MessageDigest

private const val HASH_BUFFER = 1 shl 20

internal fun sha256(): MessageDigest = MessageDigest.getInstance("SHA-256")

internal fun MessageDigest.hex(): String = digest().joinToString("") { "%02x".format(it) }

internal class Content(
  private val files: SourceFiles,
  private val record: Record,
  private val patience: Patience,
  private val beforeSecondLook: Long,
) : Closeable {
  private val source = record.current.source
  private val lazyReader = lazy { files.read(source ?: throw FileNeededException()) }

  val reader by lazyReader

  fun another(): ContentReader = files.read(source ?: throw FileNeededException())

  fun isUnchangedNow(): Boolean = files.isUnchanged(source ?: throw FileNeededException())

  suspend fun checkIsSame() {
    val expected = record.current.sha256
    if (expected != null && hash() != expected) throw FileNeededException(Problem.ANOTHER_FILE)
    record.save { copy(isUnchecked = false) }
  }

  suspend fun knownHash(): String = record.current.sha256 ?: hash().also { record.save { copy(sha256 = it) } }

  suspend fun mustBeUnchanged() {
    if (isUnchanged()) return
    delay(beforeSecondLook)
    if (!isUnchanged()) throw ChangedFileException()
  }

  override fun close() {
    if (lazyReader.isInitialized()) lazyReader.value.close()
  }

  private suspend fun isUnchanged() = withContext(Dispatchers.IO) { isUnchangedNow() }

  private suspend fun hash(): String {
    while (true) {
      mustBeUnchanged()
      try {
        return hashOnce()
      } catch (failure: UnreadableFileException) {
        if (!patience.canWaitAfter(failure)) throw failure
      }
    }
  }

  private suspend fun hashOnce(): String = withContext(Dispatchers.IO) {
    val digest = sha256()
    val buffer = ByteArray(HASH_BUFFER)
    var hashed = 0L
    record.show(Phase.CHECKING, 0)
    while (true) {
      ensureActive()
      val read = read(hashed, buffer)
      digest.update(buffer, 0, read)
      hashed += read
      record.show(Phase.CHECKING, hashed)
      if (read < buffer.size) break
    }
    if (hashed != record.current.size) settleSize(hashed)
    digest.hex()
  }

  private fun read(offset: Long, buffer: ByteArray): Int = try {
    reader.read(offset, buffer)
  } catch (failure: IOException) {
    throw UnreadableFileException(failure)
  }

  private fun settleSize(size: Long) {
    if (record.current.mayHaveArrived) throw ChangedFileException()
    record.save { copy(size = size) }
  }
}
