package expo.modules.tsynapsenative.transfers

internal class DiscardRun(private val api: FileApi, private val direct: DirectRun) {
  suspend fun discard(transfer: Transfer, patience: Patience): Boolean {
    if (!transfer.mayBeOnHub) return direct.discard(transfer)
    return try {
      val uploadId = transfer.uploadId ?: untilRefused(patience) { api.create(transfer) }.id
      untilRefused(patience) { api.discard(Peer(transfer.hubUrl), uploadId) }
      true
    } catch (failure: TransferException) {
      !failure.isConflict
    }
  }

  private suspend fun <T> untilRefused(patience: Patience, ask: suspend () -> T): T =
    untilAnswered(patience, { !it.isRefusal }, ask)
}
