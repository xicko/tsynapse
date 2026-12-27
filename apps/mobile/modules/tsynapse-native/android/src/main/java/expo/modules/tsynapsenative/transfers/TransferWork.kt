package expo.modules.tsynapsenative.transfers

import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.logInfo
import expo.modules.tsynapsenative.storage.TransferTable
import kotlinx.coroutines.CancellationException
import java.util.UUID

internal enum class Outcome(val value: String) {
  SENT("sent"),
  DOWNLOADED("downloaded"),
  TOO_LATE("too-late"),
  STOPPED("stopped"),
  DROPPED("dropped"),
}

internal fun newKey(): String = UUID.randomUUID().toString()

internal class TransferWork(
  private val table: TransferTable,
  private val board: TransferBoard,
  private val sources: SourceFiles,
  private val files: DownloadFiles,
  folders: PhoneFolders,
  private val api: FileApi,
  artist: Artist,
  private val alarm: Alarm,
  private val wifi: WifiRule,
  ready: ReadyFiles,
  private val meetHub: suspend () -> Unit = {},
  private val firstDelay: Long = 1_000,
  offerWaits: OfferWaits = OfferWaits(),
  private val ended: (Transfer, Outcome) -> Unit,
) {
  private val chunks = ChunkSender(api)
  private val direct = DirectRun(api, chunks, alarm, firstDelay)
  private val uploads = UploadRun(api, direct, OfferRun(api, ready, offerWaits), chunks, artist)
  private val downloads = DownloadRun(api, files, folders)
  private val discards = DiscardRun(api, direct)

  fun networkChanged() = api.forgetConnections()

  suspend fun run(id: String) {
    val record = Record(id, table, board, wifi)
    try {
      act(record)
    } catch (cancelled: CancellationException) {
      throw cancelled
    } catch (_: WifiNeededException) {
      logInfo("the ${record.current.direction.value} waits for Wi-Fi at ${record.current.done}")
    } catch (failure: TransferException) {
      stop(record, failure)
    } catch (failure: RuntimeException) {
      logFailure("a transfer", failure)
      stop(record, Problem.REFUSED)
    }
  }

  suspend fun lookHowFar(id: String) {
    val before = table.find(id)?.takeIf { it.isUpload && it.isRunnable } ?: return
    try {
      val received = uploads.received(before) ?: return
      Record(id, table, board, wifi).save {
        if (uploadId == before.uploadId && way == before.way) copy(done = received) else this
      }
      logInfo("$received of ${before.size} bytes of the upload arrived before it was cut")
    } catch (failure: TransferException) {
      logFailure("asking how far an upload came", failure)
    }
  }

  private suspend fun act(record: Record) {
    val transfer = record.current
    val patience = LongPatience(alarm, firstDelay) { record.show(Phase.WAITING) }
    val isCancelled = transfer.state == State.CANCELLED
    if (isCancelled && !transfer.isUpload) return drop(transfer)
    if (!isCancelled) logInfo("the ${transfer.direction.value} goes on at ${transfer.done} of ${transfer.size}")
    untilAnswered(patience) { meetHub() }
    when {
      isCancelled -> discard(record, patience)
      transfer.isUpload -> upload(record, patience)
      else -> download(record, patience)
    }
  }

  private suspend fun upload(record: Record, patience: Patience) {
    Content(sources, record, patience, firstDelay * 2).use { uploads.send(record, it, patience) }
    arrived(record)
  }

  private suspend fun download(record: Record, patience: Patience) {
    downloads.fetch(record, patience)
    finish(record, Outcome.DOWNLOADED)
  }

  private fun drop(download: Transfer) {
    files.drop(download.id)
    table.removeCancelled(download.id)
    board.changed()
    ended(download, Outcome.DROPPED)
  }

  private suspend fun discard(record: Record, patience: Patience) {
    val transfer = record.current
    record.save { copy(source = null) }
    transfer.source?.let(::giveBack)
    val isDiscarded = discards.discard(transfer, patience)
    table.remove(transfer.id)
    board.changed()
    if (!isDiscarded) ended(transfer, Outcome.TOO_LATE)
  }

  private fun arrived(record: Record) {
    val source = record.current.source
    finish(record, Outcome.SENT)
    if (record.current.state != State.FINISHED) return
    source?.let(::giveBack)
    if (record.current.recipient == null) table.remove(record.id)
    board.changed()
  }

  private fun finish(record: Record, outcome: Outcome) {
    val transfer = record.save {
      if (state == State.CANCELLED) this else copy(state = State.FINISHED, done = size, source = null)
    }
    if (transfer.state != State.FINISHED) return
    logInfo("the ${transfer.direction.value} is complete, ${transfer.size} bytes")
    ended(transfer, outcome)
  }

  private fun stop(record: Record, failure: TransferException) {
    val status = (failure as? RefusedException)?.status
    logFailure("a transfer${status?.let { " (status $it)" }.orEmpty()}", failure)
    if (failure is FileNeededException) {
      needFile(record, failure.problem)
    } else {
      stop(record, problemOf(record.current, failure), (failure as? RefusedException)?.detail)
    }
  }

  private fun problemOf(transfer: Transfer, failure: TransferException): Problem = when {
    failure is ChangedFileException -> Problem.FILE_CHANGED
    failure is UnreadableFileException -> Problem.UNREADABLE
    failure is FullPhoneException -> Problem.PHONE_FULL
    failure is DamagedFileException -> Problem.DAMAGED
    failure is SenderGoneException -> Problem.SENDER_GONE
    failure.isGone -> Problem.GONE
    transfer.group != null && failure.isGroupGone -> Problem.GROUP_GONE
    failure.isNoRoom -> Problem.HUB_FULL
    transfer.isUpload && failure.isMismatch -> Problem.MISMATCH
    else -> Problem.REFUSED
  }

  private fun needFile(record: Record, problem: Problem?) {
    val before = record.current
    val after = settle(record) { copy(state = State.NEEDS_FILE, problem = problem, source = null) }
    if (after.source == null) before.source?.let(::giveBack)
    if (after.state == State.NEEDS_FILE) ended(after, Outcome.STOPPED)
  }

  private fun stop(record: Record, problem: Problem, detail: String? = null) {
    val before = record.current
    if (problem == Problem.SENDER_GONE && before.done == 0L) return forget(before)
    if (!before.isUpload && (problem == Problem.GONE || problem == Problem.DAMAGED)) files.drop(before.id)
    val after = settle(record) {
      val kept = when (problem) {
        Problem.GONE -> fromTheStart(directKey = directKey, sha256 = sha256)
        Problem.MISMATCH -> fromTheStart()
        Problem.FILE_CHANGED -> fromTheStart().copy(source = null)
        Problem.DAMAGED -> copy(done = 0)
        else -> this
      }
      kept.copy(state = State.STOPPED, problem = problem, detail = detail)
    }
    if (after.source == null) before.source?.let(::giveBack)
    if (after.state != State.STOPPED) return
    if (problem == Problem.FILE_CHANGED && before.mayHaveArrived) discardAtHub(before)
    ended(after, Outcome.STOPPED)
  }

  private fun forget(download: Transfer) {
    files.drop(download.id)
    table.remove(download.id)
    board.changed()
  }

  private fun settle(record: Record, change: Transfer.() -> Transfer): Transfer =
    record.save { if (state == State.RUNNABLE) change() else this }

  private fun discardAtHub(before: Transfer) {
    table.add(before.copy(id = "discarded-${newKey()}", state = State.CANCELLED, source = null))
  }

  private fun giveBack(source: Source) {
    try {
      sources.giveBack(source)
    } catch (failure: RuntimeException) {
      logFailure("giving a chosen file back", failure)
    }
  }
}
