package expo.modules.tsynapsenative.transfers

import expo.modules.tsynapsenative.logFailure

internal class DiscardRun(private val api: FileApi, private val direct: DirectRun) {
  suspend fun discard(transfer: Transfer, patience: Patience): Boolean {
    if (transfer.recipient?.isPhone == true) {
      if (wasTaken(transfer, patience)) return false
      if (!transfer.mayBeOnHub) return true
    }
    if (!transfer.mayBeOnHub) return direct.discard(transfer)
    return try {
      val uploadId = transfer.uploadId ?: untilRefused(patience) { api.create(transfer) }.id
      untilRefused(patience) { api.discard(Peer(transfer.hubUrl), uploadId) }
      true
    } catch (failure: TransferException) {
      !failure.isConflict
    }
  }

  private suspend fun wasTaken(transfer: Transfer, patience: Patience): Boolean {
    val offerId = transfer.offerId ?: return false
    try {
      untilRefused(patience) { api.withdrawOffer(transfer.hubUrl, offerId) }
    } catch (failure: TransferException) {
      logFailure("withdrawing an offer", failure)
    }
    return try {
      untilRefused(patience) { api.renewOffer(transfer.hubUrl, offerId).isTaken }
    } catch (failure: TransferException) {
      logFailure("asking what became of an offer", failure)
      false
    }
  }

  private suspend fun <T> untilRefused(patience: Patience, ask: suspend () -> T): T =
    untilAnswered(patience, { !it.isRefusal }, ask)
}
