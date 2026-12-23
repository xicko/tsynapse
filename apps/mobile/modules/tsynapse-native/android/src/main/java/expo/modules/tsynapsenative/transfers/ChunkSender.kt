package expo.modules.tsynapsenative.transfers

import expo.modules.tsynapsenative.documents.ContentReader

private const val LONGEST_CHUNK = 64L shl 20

internal data class Reached(val uploadId: String, val offset: Long, val mostPerChunk: Long)

internal class ChunkSender(private val api: FileApi) {
  suspend fun send(
    peer: Peer,
    from: Reached,
    record: Record,
    content: ContentReader,
    patience: Patience,
    ask: suspend () -> Long,
  ) {
    val size = record.current.size
    val longest = from.mostPerChunk.coerceIn(1, LONGEST_CHUNK)
    var offset = from.offset
    var furthest = offset
    while (offset < size) {
      record.mustNotWaitForWifi()
      record.show(Phase.MOVING, offset)
      val piece = PieceBody(content, offset, minOf(longest, size - offset)) { record.show(Phase.MOVING, it) }
      val reached = try {
        api.append(peer, from.uploadId, offset, piece)
      } catch (failure: TransferException) {
        if (!failure.mayGoOn) throw failure
        val named = (failure as? RefusedException)?.offset
        val moved = named != null && named > offset
        if (!moved && !patience.canWaitAfter(failure)) throw failure
        named ?: ask()
      }
      if (reached > furthest) {
        patience.progressed()
        furthest = reached
      }
      offset = reached
      record.save { copy(done = reached) }
    }
  }
}
