package expo.modules.tsynapsenative.transfers

import okhttp3.Response

private const val MOST_ATTEMPTS_WITHOUT_PROGRESS = 3

internal class DownloadOrigin(private val api: FileApi, private val record: Record) {
  private val hub = Peer(record.current.hubUrl)
  private val fileId = record.current.fileId.orEmpty()
  private var sender: Peer? = null
  private var isAtSender = false
  private var attemptsWithoutProgress = 0

  suspend fun download(offset: Long, read: (Response) -> Unit) {
    isAtSender = false
    val origin = findSender() ?: hub
    isAtSender = origin != hub
    api.download(origin, fileId, offset) { response ->
      if (!isAtSender && isStraight) record.save { copy(way = Way.HUB) }
      read(response)
    }
  }

  fun reasonOf(failure: TransferException, hasProgressed: Boolean): TransferException =
    when {
      failure is FullPhoneException -> failure

      isAtSender -> {
        attemptsWithoutProgress = if (hasProgressed) 0 else attemptsWithoutProgress + 1
        UnreachableException("the sender did not hand the file out", failure)
      }

      isStraight && failure.isGone -> SenderGoneException()

      else -> failure
    }

  private val isStraight: Boolean
    get() = record.current.way == Way.DIRECT

  private suspend fun findSender(): Peer? {
    if (!isStraight) return null
    val found = try {
      api.senderOf(record.current.hubUrl, fileId)
    } catch (failure: TransferException) {
      sender?.takeIf { failure.mayPass } ?: throw failure
    }
    if (found != sender) attemptsWithoutProgress = 0
    sender = found
    if (found != null && attemptsWithoutProgress >= MOST_ATTEMPTS_WITHOUT_PROGRESS) {
      throw UnreachableException("the hub does not have the file yet")
    }
    return found
  }
}
