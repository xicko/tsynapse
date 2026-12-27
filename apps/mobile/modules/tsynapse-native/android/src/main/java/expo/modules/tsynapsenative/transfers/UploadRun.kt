package expo.modules.tsynapsenative.transfers

import expo.modules.tsynapsenative.logFailure

internal class UploadRun(
  private val api: FileApi,
  private val direct: DirectRun,
  private val offers: OfferRun,
  private val chunks: ChunkSender,
  private val artist: Artist,
) {
  suspend fun send(record: Record, content: Content, patience: Patience) {
    if (record.current.isUnchecked) content.checkIsSame()
    val recipient = record.current.recipient
    if (recipient != null && record.current.way != Way.HUB) {
      val isThere = if (recipient.isPhone) {
        offers.arrives(record, content, patience) { sendToHub(record, content, patience) }
      } else {
        direct.arrives(record, content, patience)
      }
      if (isThere) return
      record.save { copy(way = Way.HUB, done = 0) }
    }
    sendToHub(record, content, patience)
  }

  suspend fun received(transfer: Transfer): Long? {
    if (transfer.way == Way.DIRECT) return if (transfer.recipient?.isPhone == true) transfer.done else direct.received(transfer)
    return transfer.uploadId?.let { api.find(Peer(transfer.hubUrl), it).received }
  }

  private suspend fun sendToHub(record: Record, content: Content, patience: Patience) {
    val hub = Peer(record.current.hubUrl)
    val known = record.current.uploadId
    val reached = if (known != null) {
      ask(hub, record, known, patience)
    } else {
      content.knownHash()
      begin(record, patience).also { addThumbnail(hub, record.current, it.uploadId) }
    }
    if (reached.offset >= record.current.size) return
    content.mustBeUnchanged()
    chunks.send(hub, reached, record, content.reader, patience) { ask(hub, record, reached.uploadId, patience).offset }
  }

  private suspend fun addThumbnail(hub: Peer, transfer: Transfer, uploadId: String) {
    val source = transfer.source ?: return
    val mediaType = transfer.mediaType?.takeIf(::needsArtist) ?: return
    val picture = artist.draw(source, mediaType) ?: return
    try {
      api.addThumbnail(hub, uploadId, picture)
    } catch (failure: TransferException) {
      logFailure("add a thumbnail", failure)
    }
  }

  private suspend fun ask(hub: Peer, record: Record, uploadId: String, patience: Patience): Reached =
    reached(record, untilAnswered(patience) { api.find(hub, uploadId) })

  private suspend fun begin(record: Record, patience: Patience): Reached {
    record.save { copy(idempotencyKey = idempotencyKey ?: directKey ?: newKey()) }
    return try {
      reached(record, untilAnswered(patience) { api.create(record.current) })
    } catch (failure: TransferException) {
      if (failure.isRefusal) record.save { copy(idempotencyKey = null) }
      throw failure
    }
  }

  private fun reached(record: Record, upload: Upload): Reached {
    record.save { copy(uploadId = upload.id, done = upload.received, discardedAt = upload.expiresAt) }
    return Reached(upload.id, upload.received, upload.mostPerChunk)
  }
}
