package expo.modules.tsynapsenative.storage

import android.content.ContentValues
import android.database.Cursor
import android.database.sqlite.SQLiteDatabase
import androidx.core.database.sqlite.transaction
import expo.modules.tsynapsenative.transfers.Direction
import expo.modules.tsynapsenative.transfers.Problem
import expo.modules.tsynapsenative.transfers.Recipient
import expo.modules.tsynapsenative.transfers.Source
import expo.modules.tsynapsenative.transfers.State
import expo.modules.tsynapsenative.transfers.Transfer
import expo.modules.tsynapsenative.transfers.Way

internal class TransferTable(
  private val database: ServiceDatabase,
  private val now: () -> Long = System::currentTimeMillis,
) {
  fun all(): List<Transfer> = read("SELECT * FROM transfers ORDER BY started_at, id")

  fun find(id: String): Transfer? = read("SELECT * FROM transfers WHERE id = ?", id).firstOrNull()

  fun ofHub(hubUrl: String): List<Transfer> =
    read("SELECT * FROM transfers WHERE hub_url = ? ORDER BY started_at, id", hubUrl)

  fun withWork(hubUrl: String): List<Transfer> = ofHub(hubUrl).filter { it.hasWork }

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
    database.readableDatabase
      .rawQuery("SELECT 1 FROM transfers WHERE source_uri = ? LIMIT 1", arrayOf(uri))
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
    put("keep_seconds", keepSeconds)
    put("upload_id", uploadId)
    put("idempotency_key", idempotencyKey)
    put("direct_key", directKey)
    put("way", way?.value)
    put("discarded_at", discardedAt)
    put("is_unchecked", isUnchecked)
    put("uses_mobile_data", usesMobileData)
    put("file_id", fileId)
    put("file_name", fileName)
    put("saved_uri", savedUri)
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
    recipient = text("recipient_id")?.let { Recipient(it, text("recipient_name").orEmpty()) },
    keepSeconds = number("keep_seconds"),
    uploadId = text("upload_id"),
    idempotencyKey = text("idempotency_key"),
    directKey = text("direct_key"),
    way = text("way")?.let { saved -> Way.entries.find { it.value == saved } },
    discardedAt = text("discarded_at"),
    isUnchecked = number("is_unchecked") == 1L,
    usesMobileData = number("uses_mobile_data") == 1L,
    fileId = text("file_id"),
    fileName = text("file_name"),
    savedUri = text("saved_uri"),
  )

  private fun Cursor.text(column: String): String? =
    getColumnIndexOrThrow(column).takeUnless(::isNull)?.let(::getString)

  private fun Cursor.number(column: String): Long? =
    getColumnIndexOrThrow(column).takeUnless(::isNull)?.let(::getLong)
}
