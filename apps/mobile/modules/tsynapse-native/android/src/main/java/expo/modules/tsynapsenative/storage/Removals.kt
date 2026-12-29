package expo.modules.tsynapsenative.storage

import androidx.core.database.sqlite.transaction
import java.util.concurrent.TimeUnit

private const val MOST_REMOVALS = 500
private const val MOST_IN_REPORT = 100

internal enum class RemovalKind { SHOWN, PUSHED, ARRIVED }

internal data class Removal(val id: Long, val key: String, val messageId: String, val removedAt: Long, val ending: String)

internal data class RemovalBatch(val hubUrl: String, val kind: RemovalKind, val items: List<Removal>)

internal class Removals(
  private val database: ServiceDatabase,
  private val now: () -> Long = System::currentTimeMillis,
  private val longestWait: Long = TimeUnit.DAYS.toMillis(14),
) {
  val size: Int
    get() = database.readableDatabase.rawQuery("SELECT count(*) FROM removals", null).use { rows ->
      rows.moveToFirst()
      rows.getInt(0)
    }

  fun add(kind: RemovalKind, key: String, messageId: String = "", ending: Ending = Ending.UNCLEAR): Boolean =
    addAll(kind, mapOf(key to messageId), ending)

  fun addAll(kind: RemovalKind, messageIds: Map<String, String>, ending: Ending = Ending.UNCLEAR): Boolean =
    database.writableDatabase.transaction {
      val hasHub = readSetting(SettingName.HUB_URL) != null
      if (hasHub) {
        messageIds.forEach { (key, messageId) ->
          execSQL(
            "INSERT OR REPLACE INTO removals (kind, item_key, message_id, removed_at, ending) VALUES (?, ?, ?, ?, ?)",
            arrayOf<Any>(kind.name, key, messageId, now(), ending.word),
          )
        }
        execSQL(
          "DELETE FROM removals WHERE removed_at < ? OR id <= (SELECT max(id) FROM removals) - ?",
          arrayOf<Any>(now() - longestWait, MOST_REMOVALS),
        )
      }
      hasHub
    }

  fun next(): RemovalBatch? {
    val stored = database.readableDatabase
    val hubUrl = stored.readSetting(SettingName.HUB_URL) ?: return null
    return RemovalKind.entries.map { RemovalBatch(hubUrl, it, toldTogether(it)) }.firstOrNull { it.items.isNotEmpty() }
  }

  private fun toldTogether(kind: RemovalKind): List<Removal> {
    val oldest = oldest(kind)
    return if (kind == RemovalKind.ARRIVED) oldest.filter { it.messageId == oldest.first().messageId } else oldest
  }

  fun waiting(kind: RemovalKind): Set<Pair<String, String>> = database.readableDatabase.rawQuery(
    "SELECT item_key, message_id FROM removals WHERE kind = ?",
    arrayOf(kind.name),
  ).use { rows ->
    generateSequence { if (rows.moveToNext()) rows else null }.map { it.getString(0) to it.getString(1) }.toSet()
  }

  fun settle(batch: RemovalBatch) = database.writableDatabase.transaction {
    batch.items.forEach { delete("removals", "id = ?", arrayOf(it.id.toString())) }
  }

  private fun oldest(kind: RemovalKind): List<Removal> = database.readableDatabase.rawQuery(
    "SELECT id, item_key, message_id, removed_at, ending FROM removals WHERE kind = ? ORDER BY id LIMIT ?",
    arrayOf(kind.name, MOST_IN_REPORT.toString()),
  ).use { rows ->
    generateSequence { if (rows.moveToNext()) rows else null }
      .map { Removal(it.getLong(0), it.getString(1), it.getString(2), it.getLong(3), it.getString(4)) }
      .toList()
  }
}
