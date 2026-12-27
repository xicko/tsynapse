package expo.modules.tsynapsenative.storage

import android.content.ContentValues
import android.database.Cursor
import android.database.sqlite.SQLiteDatabase
import androidx.core.database.sqlite.transaction
import expo.modules.tsynapsenative.transfers.Direction
import expo.modules.tsynapsenative.transfers.Problem
import expo.modules.tsynapsenative.transfers.Recipient
import expo.modules.tsynapsenative.transfers.SentGroup
import expo.modules.tsynapsenative.transfers.Source
import expo.modules.tsynapsenative.transfers.State
import expo.modules.tsynapsenative.transfers.Transfer
import expo.modules.tsynapsenative.transfers.Way

internal fun SQLiteDatabase.moveTransfers(from: String, to: String) =
  update("transfers", ContentValues(1).apply { put("hub_url", to) }, "hub_url = ?", arrayOf(from))

internal class TransferTable(
  private val database: ServiceDatabase,
  private val now: () -> Long = System::currentTimeMillis,
) {
  fun all(): List<Transfer> = read("SELECT * FROM transfers ORDER BY started_at, id")

  fun find(id: String): Transfer? = read("SELECT * FROM transfers WHERE id = ?", id).firstOrNull()

  fun ofHub(hubUrl: String): List<Transfer> =
    read("SELECT * FROM transfers WHERE hub_url = ? ORDER BY started_at, id", hubUrl)

  fun withWork(hubUrl: String): List<Transfer> = read(
    "SELECT * FROM transfers WHERE hub_url = ? AND state IN (?, ?) ORDER BY started_at, id",
    hubUrl,
    State.RUNNABLE.value,
    State.CANCELLED.value,
  )

  fun together(transfer: Transfer): List<Transfer> {
    val group = transfer.group ?: return listOfNotNull(find(transfer.id))
    return read(
      "SELECT * FROM transfers WHERE group_key = ? AND direction = ? AND hub_url = ? ORDER BY started_at, id",
      group.key,
      transfer.direction.value,
      transfer.hubUrl,
    )
  }

  fun isGroupMoving(transfer: Transfer): Boolean = has(
    "group_key = ? AND direction = ? AND hub_url = ? AND state = ?",
    transfer.group?.key.orEmpty(),
    transfer.direction.value,
    transfer.hubUrl,
    State.RUNNABLE.value,
  )

  fun add(transfer: Transfer): Boolean =
    database.writableDatabase.insertWithOnConflict(
      "transfers",
      null,
      transfer.toRow(),
      SQLiteDatabase.CONFLICT_IGNORE,
    ) >= 0

  fun change(id: String, change: (Transfer) -> Transfer): Transfer? = database.writableDatabase.transaction {
    val known = find(id) ?: return@transaction null
    val changed = change(known).copy(changedAt = now())
    update("transfers", changed.toRow(), "id = ?", arrayOf(id))
    changed
  }

  fun remove(id: String) {
    database.writableDatabase.delete("transfers", "id = ?", arrayOf(id))
  }

  fun removeCancelled(id: String) {
    database.writableDatabase.delete("transfers", "id = ? AND state = ?", arrayOf(id, State.CANCELLED.value))
  }

  fun reads(uri: String): Boolean =
    has("source_uri = ? OR substr(source_uri, 1, length(?)) = ?", uri, "$uri/", "$uri/")

  private fun has(condition: String, vararg arguments: String): Boolean =
    database.readableDatabase
      .rawQuery("SELECT 1 FROM transfers WHERE $condition LIMIT 1", arguments)
      .use { it.moveToFirst() }

  private fun read(query: String, vararg arguments: String): List<Transfer> =
    database.writableDatabase.rawQuery(query, arguments).use { rows ->
      List(rows.count) { rows.apply { moveToPosition(it) }.toTransfer() }
    }

  private fun Transfer.toRow() = ContentValues().apply {
    put("id", id)
    put("direction", direction.value)
    put("hub_url", hubUrl)
    put("name", name)
    put("size", size)
    put("started_at", startedAt)
    put("media_type", mediaType)
    put("sha256", sha256)
    put("done", done)
    put("state", state.value)
    put("problem", problem?.value)
    put("detail", detail)
    put("changed_at", changedAt)
    put("source_uri", source?.uri)
    put("source_size", source?.size)
    put("source_modified_at", source?.modifiedAt)
    put("recipient_id", recipient?.id)
    put("recipient_name", recipient?.name)
    put("recipient_is_phone", recipient?.isPhone == true)
    put("keep_seconds", keepSeconds)
    put("upload_id", uploadId)
    put("idempotency_key", idempotencyKey)
    put("direct_key", directKey)
    put("offer_id", offerId)
    put("way", way?.value)
    put("discarded_at", discardedAt)
    put("is_unchecked", isUnchecked)
    put("uses_mobile_data", usesMobileData)
    put("file_id", fileId)
    put("file_name", fileName)
    put("saved_uri", savedUri)
    put("saved_in", savedIn)
    put("group_key", group?.key)
    put("group_name", group?.name)
    put("group_count", group?.count)
    put("group_size", group?.size)
    put("group_is_folder", group?.isFolder)
    put("folder", folder)
  }

  private fun Cursor.toTransfer() = Transfer(
    id = text("id").orEmpty(),
    direction = Direction.entries.first { it.value == text("direction") },
    hubUrl = text("hub_url").orEmpty(),
    name = text("name").orEmpty(),
    size = number("size") ?: 0,
    startedAt = number("started_at") ?: 0,
    mediaType = text("media_type"),
    sha256 = text("sha256"),
    done = number("done") ?: 0,
    state = State.entries.first { it.value == text("state") },
    problem = text("problem")?.let { saved -> Problem.entries.find { it.value == saved } },
    detail = text("detail"),
    changedAt = number("changed_at") ?: 0,
    source = text("source_uri")?.let { Source(it, number("source_size") ?: 0, number("source_modified_at")) },
    recipient = text("recipient_id")?.let { Recipient(it, text("recipient_name").orEmpty(), number("recipient_is_phone") == 1L) },
    keepSeconds = number("keep_seconds"),
    uploadId = text("upload_id"),
    idempotencyKey = text("idempotency_key"),
    directKey = text("direct_key"),
    offerId = text("offer_id"),
    way = text("way")?.let { saved -> Way.entries.find { it.value == saved } },
    discardedAt = text("discarded_at"),
    isUnchecked = number("is_unchecked") == 1L,
    usesMobileData = number("uses_mobile_data") == 1L,
    fileId = text("file_id"),
    fileName = text("file_name"),
    savedUri = text("saved_uri"),
    savedIn = text("saved_in"),
    group = text("group_key")?.let { toGroup(it) },
    folder = text("folder"),
  )

  private fun Cursor.toGroup(key: String) = SentGroup(
    key = key,
    name = text("group_name").orEmpty(),
    count = number("group_count")?.toInt() ?: 0,
    size = number("group_size"),
    isFolder = number("group_is_folder") == 1L,
  )

  private fun Cursor.text(column: String): String? =
    getColumnIndexOrThrow(column).takeUnless(::isNull)?.let(::getString)

  private fun Cursor.number(column: String): Long? =
    getColumnIndexOrThrow(column).takeUnless(::isNull)?.let(::getLong)
}
