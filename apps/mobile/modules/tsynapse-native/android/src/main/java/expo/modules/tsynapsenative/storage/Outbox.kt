package expo.modules.tsynapsenative.storage

import android.database.sqlite.SQLiteDatabase
import androidx.core.database.sqlite.transaction
import java.util.concurrent.TimeUnit

internal data class WaitingNotification(
  val id: Long,
  val hubUrl: String,
  val body: String,
)

internal class Outbox(
  private val database: ServiceDatabase,
  private val now: () -> Long = System::currentTimeMillis,
  private val capacity: Int = 200,
  private val longestWait: Long = TimeUnit.HOURS.toMillis(24),
) {
  val size: Int
    get() = database.readableDatabase.rawQuery(
      "SELECT count(*) FROM waiting WHERE stored_at >= ?",
      arrayOf(oldestAllowed().toString())
    ).use { rows ->
      rows.moveToFirst()
      rows.getInt(0)
    }

  fun add(body: String): Boolean = database.writableDatabase.transaction {
    val hasHub = rawQuery("SELECT 1 FROM settings WHERE name = 'hub-url'", null).use { it.moveToFirst() }
    if (hasHub) {
      execSQL("INSERT INTO waiting (body, stored_at) VALUES (?, ?)", arrayOf<Any>(body, now()))
      dropExpired()
      execSQL(
        "DELETE FROM waiting WHERE id NOT IN (SELECT id FROM waiting ORDER BY id DESC LIMIT ?)",
        arrayOf(capacity)
      )
    }
    hasHub
  }

  fun next(): WaitingNotification? = database.writableDatabase.transaction {
    dropExpired()
    rawQuery(
      """
      SELECT waiting.id, settings.value, waiting.body
      FROM waiting JOIN settings ON settings.name = 'hub-url'
      ORDER BY waiting.failures, waiting.id LIMIT 1
      """.trimIndent(),
      null
    ).use { rows ->
      if (rows.moveToFirst()) WaitingNotification(rows.getLong(0), rows.getString(1), rows.getString(2)) else null
    }
  }

  fun dropExpired() = database.writableDatabase.dropExpired()

  fun remove(id: Long) {
    database.writableDatabase.delete("waiting", "id = ?", arrayOf(id.toString()))
  }

  fun moveBack(id: Long) {
    database.writableDatabase.execSQL("UPDATE waiting SET failures = failures + 1 WHERE id = ?", arrayOf(id))
  }

  private fun oldestAllowed() = now() - longestWait

  private fun SQLiteDatabase.dropExpired() {
    execSQL("DELETE FROM waiting WHERE stored_at < ?", arrayOf(oldestAllowed()))
  }
}
