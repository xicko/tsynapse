package expo.modules.tsynapsenative.storage

import android.content.ContentValues
import android.database.sqlite.SQLiteDatabase
import androidx.core.database.sqlite.transaction
import java.security.MessageDigest

private const val MOST_SHOWN = 500
private const val MOST_MESSAGES = 2_000
private const val FINGERPRINT_BYTES = 16

internal enum class ShownChange { NONE, NEW, UPDATED }

internal class ShownNotifications(private val database: ServiceDatabase) {
  var mirrorsSince: Long?
    get() = database.readableDatabase.readSetting(SettingName.MIRRORS_SINCE)?.toLongOrNull()
    set(moment) = database.writableDatabase.saveSetting(SettingName.MIRRORS_SINCE, moment.toString())

  fun change(key: String, content: String): ShownChange = database.writableDatabase.transaction {
    val before = contentOf(key)
    if (before != content) {
      val row = ContentValues(2).apply {
        put("shown_key", key)
        put("content", content)
      }
      insertWithOnConflict("shown", null, row, SQLiteDatabase.CONFLICT_REPLACE)
      keepNewest("shown", MOST_SHOWN)
    }
    when (before) {
      content -> ShownChange.NONE
      null -> ShownChange.NEW
      else -> ShownChange.UPDATED
    }
  }

  fun isNewMessage(fingerprint: String): Boolean = database.writableDatabase.transaction {
    val row = ContentValues(1).apply { put("fingerprint", fingerprint) }
    val isNew = insertWithOnConflict("seen_messages", null, row, SQLiteDatabase.CONFLICT_IGNORE) != -1L
    if (isNew) keepNewest("seen_messages", MOST_MESSAGES)
    isNew
  }

  fun forget(key: String) {
    database.writableDatabase.delete("shown", "shown_key = ?", arrayOf(key))
  }

  private fun SQLiteDatabase.contentOf(key: String): String? =
    rawQuery("SELECT content FROM shown WHERE shown_key = ?", arrayOf(key)).use { rows ->
      if (rows.moveToFirst()) rows.getString(0) else null
    }

  private fun SQLiteDatabase.keepNewest(table: String, count: Int) =
    execSQL("DELETE FROM $table WHERE id <= (SELECT max(id) FROM $table) - ?", arrayOf(count))
}

internal fun fingerprint(vararg parts: Any?): String =
  MessageDigest.getInstance("SHA-256")
    .digest(parts.joinToString("\u0000").toByteArray())
    .take(FINGERPRINT_BYTES)
    .joinToString("") { "%02x".format(it) }
