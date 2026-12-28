package expo.modules.tsynapsenative.transfers

import android.net.Uri
import expo.modules.kotlin.records.Field
import expo.modules.kotlin.records.Record

internal class GroupOfFiles : Record {
  @Field val key: String = ""

  @Field val name: String = ""

  @Field val count: Int = 0

  @Field val sizeBytes: Long? = null

  @Field val fromFolder: Boolean = false

  fun toGroup() = SentGroup(key, name, count, sizeBytes, fromFolder)
}

internal class FileOnHub : Record {
  @Field val fileId: String = ""

  @Field val name: String = ""

  @Field val fileName: String = ""

  @Field val mediaType: String = ""

  @Field val sizeBytes: Long = 0

  @Field val sha256: String = ""

  @Field val recipientId: String? = null

  @Field val folder: String? = null

  fun toTransfer(group: SentGroup?) = Transfer(
    id = downloadIdOf(fileId),
    direction = Direction.DOWNLOAD,
    hubUrl = "",
    name = name,
    size = sizeBytes,
    startedAt = 0,
    mediaType = mediaType,
    sha256 = sha256,
    recipient = recipientId?.let { Recipient(it, "") },
    fileId = fileId,
    fileName = fileName,
    group = group,
    folder = folder,
  )
}

internal class EarlierTransfer : Record {
  @Field val id: String = ""

  @Field val kind: String = ""

  @Field val hubUrl: String = ""

  @Field val name: String = ""

  @Field val sizeBytes: Long = 0

  @Field val doneBytes: Long = 0

  @Field val startedAt: Long = 0

  @Field val state: String = ""

  @Field val mediaType: String? = null

  @Field val sha256: String? = null

  @Field val sourceUri: Uri? = null

  @Field val sourceSizeBytes: Long? = null

  @Field val sourceModifiedAt: Long? = null

  @Field val keepSeconds: Long? = null

  @Field val recipientId: String? = null

  @Field val recipientName: String? = null

  @Field val uploadId: String? = null

  @Field val idempotencyKey: String? = null

  @Field val directKey: String? = null

  @Field val way: String? = null

  @Field val discardedAt: String? = null

  @Field val unchecked: Boolean = false

  @Field val fileId: String? = null

  @Field val fileName: String? = null

  fun toTransfer() = Transfer(
    id = id,
    direction = if (kind == Direction.DOWNLOAD.value) Direction.DOWNLOAD else Direction.UPLOAD,
    hubUrl = hubUrl,
    name = name,
    size = sizeBytes,
    done = doneBytes,
    startedAt = startedAt,
    state = State.entries.find { it.value == state } ?: State.PAUSED,
    mediaType = mediaType,
    sha256 = sha256,
    source = sourceUri?.let { Source(it.toString(), sourceSizeBytes ?: sizeBytes, sourceModifiedAt) },
    keepSeconds = keepSeconds,
    recipient = recipientId?.let { Recipient(it, recipientName.orEmpty()) },
    uploadId = uploadId,
    idempotencyKey = idempotencyKey,
    directKey = directKey,
    way = Way.entries.find { it.value == way },
    discardedAt = discardedAt,
    isUnchecked = unchecked,
    fileId = fileId,
    fileName = fileName,
  )
}

internal fun ShownTransfer.toMap(): Map<String, Any?> = transfer.toMap() + mapOf(
  "phase" to if (transfer.state == State.RUNNABLE) shown.phase.value else transfer.state.value,
  "phaseBytes" to shown.bytes,
  "bytesPerSecond" to shown.bytesPerSecond,
)

internal fun Ending.toMap(): Map<String, Any?> = transfer.toMap() + ("outcome" to outcome.value)

private fun Transfer.toMap(): Map<String, Any?> = mapOf(
  "id" to id,
  "kind" to direction.value,
  "hubUrl" to hubUrl,
  "name" to name,
  "mediaType" to mediaType,
  "sizeBytes" to size,
  "doneBytes" to done,
  "startedAt" to startedAt,
  "sha256" to sha256,
  "problem" to problem?.value,
  "detail" to detail,
  "recipientId" to recipient?.id,
  "recipientName" to recipient?.name,
  "way" to way?.value,
  "triedDirectly" to (if (recipient?.isPhone == true) offerId != null else directKey != null),
  "discardedAt" to discardedAt,
  "fileId" to fileId,
  "savedUri" to savedUri,
  "savedIn" to savedIn,
  "group" to group?.toMap(),
  "folder" to folder,
)

private fun SentGroup.toMap() = mapOf(
  "key" to key,
  "name" to name,
  "count" to count,
  "sizeBytes" to size,
  "fromFolder" to isFolder,
)
