package expo.modules.tsynapsenative.transfers

import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.logInfo

internal const val HANDS_OUT_FILES = false

private class Made(val door: FileDoor, val offer: Offer)

internal class OfferRun(private val api: FileApi, private val ready: ReadyFiles, private val waits: OfferWaits) {
  suspend fun arrives(record: Record, content: Content, patience: Patience, sendToHub: suspend () -> Unit): Boolean {
    content.knownHash()
    if (record.current.size == 0L) return false
    record.save { copy(directKey = directKey ?: newKey()) }
    try {
      while (true) {
        val made = make(record, patience) ?: return false
        when (endOf(made, record, content, sendToHub)) {
          OfferEnd.TAKEN -> return true.also { record.save { copy(way = Way.DIRECT, done = size) } }
          OfferEnd.ON_HUB -> return true.also { withdraw(record.current) }
          OfferEnd.REFUSED -> return false
          OfferEnd.LOST -> logInfo("the offer of a file ended, because the hub was away or this phone moved")
        }
      }
    } catch (failure: TransferException) {
      withdraw(record.current)
      throw failure
    }
  }

  private suspend fun make(record: Record, patience: Patience): Made? = try {
    untilAnswered(patience, { it is UnreachableException }) { makeOnce(record) }
  } catch (refused: RefusedException) {
    logFailure("offering a file to a phone (status ${refused.status})", refused)
    null
  }

  private suspend fun makeOnce(record: Record): Made? {
    val door = ready.openDoor() ?: return null
    var made: Made? = null
    try {
      record.show(Phase.CONNECTING)
      made = Made(door, api.offer(record.current, door.port))
      return made
    } finally {
      if (made == null) ready.leave(door)
    }
  }

  private suspend fun endOf(made: Made, record: Record, content: Content, sendToHub: suspend () -> Unit): OfferEnd {
    try {
      val offer = made.offer
      record.save { copy(offerId = offer.id) }
      if (offer.isTaken) return OfferEnd.TAKEN
      val standing = StandingOffer(api, waits, record, content, ready, made.door, sendToHub)
      val file = offer.terms?.let(standing::fileFor) ?: return OfferEnd.REFUSED
      ready.put(offer.id, file)
      return try {
        standing.endOf(offer.id, file)
      } finally {
        ready.remove(offer.id)
      }
    } finally {
      ready.leave(made.door)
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
