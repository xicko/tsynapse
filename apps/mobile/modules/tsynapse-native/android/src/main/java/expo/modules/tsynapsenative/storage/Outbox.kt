package expo.modules.tsynapsenative.storage

import android.content.ContentValues
import android.database.sqlite.SQLiteDatabase
import androidx.core.database.sqlite.transaction
import java.util.concurrent.TimeUnit

internal data class NewNotification(
  val appId: String,
  val body: String,
  val key: String = "",
  val isMessage: Boolean = false,
  val isSilent: Boolean = false,
  val isUpdate: Boolean = false,
)

internal data class WaitingNotification(
  val sequence: Long,
  val body: String,
  val key: String,
  val isMessage: Boolean,
  val isDismissed: Boolean,
  val isSilent: Boolean,
  val isUpdate: Boolean,
)

internal data class WaitingBatch(
  val hubUrl: String,
  val queueId: String,
  val items: List<WaitingNotification>,
  val remaining: Int,
  val waitingSince: Long?,
  val leftOut: Long,
)

internal data class LeftOut(val appId: String, val count: Int, val firstAt: Long, val lastAt: Long)

private const val ROW_COST = 200
private const val MOST_BYTES = 16L * 1024 * 1024
private const val MOST_BYTES_WHEN_FULL = 2L * 1024 * 1024
private const val LITTLE_SPACE = 200L * 1024 * 1024
private const val MOST_BYTES_IN_BATCH = 256 * 1024

internal class Outbox(
  private val database: ServiceDatabase,
  private val now: () -> Long = System::currentTimeMillis,
  private val capacity: () -> Long = { if (database.freeSpace < LITTLE_SPACE) MOST_BYTES_WHEN_FULL else MOST_BYTES },
  private val longestWait: Long = TimeUnit.DAYS.toMillis(14),
) {
  val size: Int
    get() = database.readableDatabase.rawQuery(
      "SELECT count(*) FROM waiting WHERE stored_at >= ?",
      arrayOf(oldestAllowed().toString()),
    ).use { rows ->
      rows.moveToFirst()
      rows.getInt(0)
    }

  val waitingSince: Long?
    get() = database.readableDatabase.waitingSince()

  val leftOutInAll: Long
    get() = database.readableDatabase.leftOutInAll()

  val leftOut: List<LeftOut>
    get() = database.readableDatabase.rawQuery(
      "SELECT app_id, count, first_at, last_at FROM dropped ORDER BY count DESC, app_id",
      null,
    ).use { rows ->
      generateSequence { if (rows.moveToNext()) rows else null }
        .map { LeftOut(it.getString(0), it.getInt(1), it.getLong(2), it.getLong(3)) }
        .toList()
    }

  fun <Result> atOnce(changes: () -> Result): Result = database.writableDatabase.transaction { changes() }

  fun add(notification: NewNotification): Boolean = database.writableDatabase.transaction {
    val hasHub = readSetting(SettingName.HUB_URL) != null
    if (hasHub) {
      insertWaiting(notification, now())
      dropExpired()
      makeRoom()
    }
    hasHub
  }

  fun nextBatch(mostItems: Int, mostBytes: Int = MOST_BYTES_IN_BATCH): WaitingBatch? =
    batch(mostItems, mostBytes)?.takeIf { it.items.isNotEmpty() }

  fun emptyBatch(): WaitingBatch? = batch(mostItems = 0, mostBytes = 0)

  private fun batch(mostItems: Int, mostBytes: Int): WaitingBatch? = database.writableDatabase.transaction {
    dropExpired()
    val hubUrl = readSetting(SettingName.HUB_URL)
    if (hubUrl == null || queueWaitsForHubId) {
      null
    } else {
      val items = oldest(mostItems, mostBytes)
      WaitingBatch(
        hubUrl = hubUrl,
        queueId = queueId,
        items = items,
        remaining = countAfter(items.lastOrNull()?.sequence ?: 0),
        waitingSince = waitingSince(),
        leftOut = leftOutInAll(),
      )
    }
  }

  fun settle(batch: WaitingBatch, settledThrough: Long): Boolean = database.writableDatabase.transaction {
    when {
      queueId != batch.queueId -> true

      settledThrough > lastSequence -> {
        beginQueue()
        false
      }

      else -> delete("waiting", "id <= ?", arrayOf(settledThrough.toString())) > 0
    }
  }

  fun remove(sequence: Long) {
    database.writableDatabase.delete("waiting", "id = ?", arrayOf(sequence.toString()))
  }

  fun leaveOut(sequence: Long) = database.writableDatabase.transaction { leaveOut("id = ?", sequence) }

  fun moveBack(sequence: Long) = database.writableDatabase.transaction {
    execSQL(
      """
      INSERT INTO waiting (app_id, size, stored_at, shown_key, is_message, is_dismissed, is_silent, is_update, body)
      SELECT app_id, size, stored_at, shown_key, is_message, is_dismissed, is_silent, is_update, body
      FROM waiting WHERE id = ?
      """.trimIndent(),
      arrayOf(sequence),
    )
    execSQL("DELETE FROM waiting WHERE id = ?", arrayOf(sequence))
  }

  fun dismiss(key: String) {
    database.writableDatabase.execSQL("UPDATE waiting SET is_dismissed = 1 WHERE shown_key = ?", arrayOf(key))
  }

  fun dropExpired() = database.writableDatabase.transaction { dropExpired() }

  private fun oldestAllowed() = now() - longestWait

  private fun SQLiteDatabase.dropExpired() {
    leaveOut("stored_at < ?", oldestAllowed())
  }

  private fun SQLiteDatabase.oldest(mostItems: Int, mostBytes: Int): List<WaitingNotification> = rawQuery(
    "SELECT id, size, body, shown_key, is_message, is_dismissed, is_silent, is_update FROM waiting ORDER BY id LIMIT ?",
    arrayOf(mostItems.toString()),
  ).use { rows ->
    val items = mutableListOf<WaitingNotification>()
    var bytes = 0
    while (rows.moveToNext()) {
      bytes += rows.getInt(1)
      if (items.isNotEmpty() && bytes > mostBytes) break
      items += WaitingNotification(
        sequence = rows.getLong(0),
        body = rows.getString(2),
        key = rows.getString(3),
        isMessage = rows.getInt(4) != 0,
        isDismissed = rows.getInt(5) != 0,
        isSilent = rows.getInt(6) != 0,
        isUpdate = rows.getInt(7) != 0,
      )
    }
    items
  }

  private fun SQLiteDatabase.waitingSince(): Long? =
    rawQuery("SELECT min(stored_at) FROM waiting", null).use { rows ->
      if (rows.moveToFirst() && !rows.isNull(0)) rows.getLong(0) else null
    }

  private fun SQLiteDatabase.leftOutInAll(): Long =
    rawQuery("SELECT coalesce(sum(count), 0) FROM dropped", null).use { rows ->
      rows.moveToFirst()
      rows.getLong(0)
    }

  private fun SQLiteDatabase.countAfter(sequence: Long): Int =
    rawQuery("SELECT count(*) FROM waiting WHERE id > ?", arrayOf(sequence.toString())).use { rows ->
      rows.moveToFirst()
      rows.getInt(0)
    }

  private fun SQLiteDatabase.makeRoom() {
    val held = bytesOfEachApp()
    var excess = held.values.sum() - capacity()
    while (excess > 0) {
      val loudest = held.maxByOrNull { it.value }?.key ?: return
      val freed = leaveOutOldestOf(loudest)
      held[loudest] = held.getValue(loudest) - freed
      excess -= freed
    }
  }

  private fun SQLiteDatabase.bytesOfEachApp(): MutableMap<String, Long> =
    rawQuery("SELECT app_id, sum(size) FROM waiting GROUP BY app_id", null).use { rows ->
      val held = mutableMapOf<String, Long>()
      while (rows.moveToNext()) held[rows.getString(0)] = rows.getLong(1)
      held
    }

  private fun SQLiteDatabase.leaveOutOldestOf(appId: String): Long =
    rawQuery("SELECT id, size FROM waiting WHERE app_id = ? ORDER BY id LIMIT 1", arrayOf(appId)).use { rows ->
      check(rows.moveToFirst()) { "an app without notifications takes room" }
      leaveOut("id = ?", rows.getLong(0))
      rows.getLong(1)
    }

  private fun SQLiteDatabase.leaveOut(condition: String, value: Long) {
    val argument = arrayOf(value.toString())
    rawQuery(
      "SELECT app_id, count(*), min(stored_at), max(stored_at) FROM waiting WHERE $condition GROUP BY app_id",
      argument,
    ).use { rows ->
      while (rows.moveToNext()) {
        countLeftOut(LeftOut(rows.getString(0), rows.getInt(1), rows.getLong(2), rows.getLong(3)))
      }
    }
    delete("waiting", condition, argument)
  }

  private fun SQLiteDatabase.countLeftOut(more: LeftOut) {
    execSQL(
      "INSERT OR IGNORE INTO dropped (app_id, count, first_at, last_at) VALUES (?, 0, ?, ?)",
      arrayOf<Any>(more.appId, more.firstAt, more.lastAt),
    )
    execSQL(
      "UPDATE dropped SET count = count + ?, first_at = min(first_at, ?), last_at = max(last_at, ?) WHERE app_id = ?",
      arrayOf<Any>(more.count, more.firstAt, more.lastAt, more.appId),
    )
  }
}

internal fun SQLiteDatabase.insertWaiting(notification: NewNotification, storedAt: Long) {
  val row = ContentValues().apply {
    put("app_id", notification.appId)
    put("size", notification.body.toByteArray().size + ROW_COST)
    put("stored_at", storedAt)
    put("shown_key", notification.key)
    put("is_message", notification.isMessage)
    put("is_silent", notification.isSilent)
    put("is_update", notification.isUpdate)
    put("body", notification.body)
  }
  insertOrThrow("waiting", null, row)
}
