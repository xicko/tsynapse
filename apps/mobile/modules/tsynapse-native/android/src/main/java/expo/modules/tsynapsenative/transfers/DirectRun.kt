package expo.modules.tsynapsenative.transfers

import android.os.SystemClock

internal class DirectRun(
  private val api: FileApi,
  private val chunks: ChunkSender,
  private val alarm: Alarm,
  private val firstDelay: Long = 1_000,
  private val uptime: () -> Long = SystemClock::elapsedRealtime,
) {
  suspend fun arrives(record: Record, content: Content, patience: Patience): Boolean {
    val recipient = record.current.recipient ?: return false
    if (record.current.size == 0L) return false
    val sha256 = content.knownHash()
    val key = record.save { copy(directKey = directKey ?: newKey()) }.directKey ?: return false
    val hope = DirectHope(if (record.current.way == Way.DIRECT) record.current.done else 0, record.current.size, uptime)
    while (true) {
      try {
        record.show(Phase.CONNECTING)
        val introduction = untilAnswered(patience, { it is UnreachableException }) {
          api.introduce(record.current, recipient.id, key, sha256)
        }
        sendTo(introduction, record, content, patience)
        return true
      } catch (failure: TransferException) {
        if (!failure.isAboutTheWay) throw failure
        if (!hope.isLeftAfter(failure, record.current.done) || !patience.canWaitAfter(failure)) return false
      }
    }
  }

  suspend fun discard(transfer: Transfer): Boolean {
    val recipient = transfer.recipient ?: return true
    val key = transfer.directKey ?: return true
    val sha256 = transfer.sha256 ?: return true
    return try {
      val introduction = api.introduce(transfer, recipient.id, key, sha256)
      api.discard(introduction.computer, introduction.uploadId)
      true
    } catch (failure: TransferException) {
      !failure.isConflict
    }
  }

  suspend fun received(transfer: Transfer): Long? {
    val recipient = transfer.recipient ?: return null
    val key = transfer.directKey ?: return null
    val sha256 = transfer.sha256 ?: return null
    val (computer, uploadId) = api.introduce(transfer, recipient.id, key, sha256)
    return api.find(computer, uploadId).received
  }

  private suspend fun sendTo(introduction: Introduction, record: Record, content: Content, untilNow: Patience) {
    val (computer, uploadId) = introduction
    val patience = ShortPatience(alarm, firstDelay, whenProgressed = untilNow::progressed)
    val upload = api.find(computer, uploadId)
    record.save { copy(way = Way.DIRECT, done = upload.received) }
    if (upload.received >= record.current.size) return
    content.mustBeUnchanged()
    chunks.send(computer, Reached(uploadId, upload.received, upload.mostPerChunk), record, content.reader, patience) {
      untilAnswered(patience) { api.find(computer, uploadId) }.received
    }
  }

  private val TransferException.isAboutTheWay: Boolean
    get() = when (this) {
      is ChangedFileException, is FileNeededException, is UnreadableFileException, is WifiNeededException -> false
      else -> true
    }
}
