package expo.modules.tsynapsenative.transfers

import expo.modules.tsynapsenative.logFailure

internal const val HANDS_OUT_FILES = false

internal class OfferRun(private val api: FileApi, private val ready: ReadyFiles, private val waits: OfferWaits) {
  suspend fun arrives(record: Record, content: Content, patience: Patience, sendToHub: suspend () -> Unit): Boolean {
    content.knownHash()
    if (record.current.size == 0L) return false
    record.save { copy(directKey = directKey ?: newKey()) }
    val port = ready.openDoor() ?: return false
    try {
      record.show(Phase.CONNECTING)
      val offer = make(record, port, patience) ?: return false
      record.save { copy(offerId = offer.id) }
      return when (endOf(StandingOffer(api, waits, record, content, port, sendToHub), offer)) {
        OfferEnd.TAKEN -> true.also { record.save { copy(way = Way.DIRECT, done = size) } }
        OfferEnd.ON_HUB -> true.also { withdraw(record.current) }
        OfferEnd.REFUSED -> false
      }
    } catch (failure: TransferException) {
      withdraw(record.current)
      throw failure
    } finally {
      ready.leave()
    }
  }

  private suspend fun make(record: Record, port: Int, patience: Patience): Offer? = try {
    untilAnswered(patience, { it is UnreachableException }) { api.offer(record.current, port) }
  } catch (refused: RefusedException) {
    logFailure("offering a file to a phone (status ${refused.status})", refused)
    null
  }

  private suspend fun endOf(standing: StandingOffer, offer: Offer): OfferEnd {
    if (offer.isTaken) return OfferEnd.TAKEN
    val file = offer.terms?.let { standing.fileFor(it, ready) } ?: return OfferEnd.REFUSED
    ready.put(offer.id, file)
    try {
      return standing.endOf(offer.id, file)
    } finally {
      ready.remove(offer.id)
    }
  }

  private suspend fun withdraw(transfer: Transfer) {
    val offerId = transfer.offerId ?: return
    try {
      api.withdrawOffer(transfer.hubUrl, offerId)
    } catch (failure: TransferException) {
      logFailure("withdrawing an offer", failure)
    }
  }
}
