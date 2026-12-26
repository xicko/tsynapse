package expo.modules.tsynapsenative.storage

import android.content.ContentValues
import android.database.sqlite.SQLiteDatabase
import androidx.core.database.sqlite.transaction
import java.util.concurrent.TimeUnit

internal const val MOST_KEPT = 200
private const val TABLE = "kept_messages"

internal data class KeptMessage(
  val key: String,
  val messageId: String,
  val sentAt: Long,
  val shownAt: Long,
  val endsAt: Long?,
  val sessionId: String?,
  val content: String,
)

internal class KeptMessages(
  private val database: ServiceDatabase,
  private val now: () -> Long = System::currentTimeMillis,
  private val longestStay: Long = TimeUnit.DAYS.toMillis(7),
  private val waitUntil: (Long) -> Unit = {},
) {
  fun all(): List<KeptMessage> = database.readableDatabase.rawQuery(
    """
    SELECT item_key, message_id, sent_at, shown_at, ends_at, session_id, content FROM $TABLE
    WHERE shown_at >= ? AND (ends_at IS NULL OR ends_at > ?) ORDER BY id
    """.trimIndent(),
    arrayOf((now() - longestStay).toString(), now().toString()),
  ).use { rows ->
    generateSequence { if (rows.moveToNext()) rows else null }
      .map {
        KeptMessage(
          key = it.getString(0),
          messageId = it.getString(1),
          sentAt = it.getLong(2),
          shownAt = it.getLong(3),
          endsAt = if (it.isNull(4)) null else it.getLong(4),
          sessionId = it.getString(5),
          content = it.getString(6),
        )
      }
      .toList()
  }

  fun keep(message: KeptMessage) = change {
    val row = ContentValues(7).apply {
      put("item_key", message.key)
      put("message_id", message.messageId)
      put("sent_at", message.sentAt)
      put("shown_at", message.shownAt)
      put("ends_at", message.endsAt)
      put("session_id", message.sessionId)
      put("content", message.content)
    }
    insertWithOnConflict(TABLE, null, row, SQLiteDatabase.CONFLICT_REPLACE)
    deleteOld()
    execSQL("DELETE FROM $TABLE WHERE id NOT IN (SELECT id FROM $TABLE ORDER BY id DESC LIMIT $MOST_KEPT)")
  }

  fun dropOld() {
    change { deleteOld() }
    database.emptyLog()
  }

  fun forget(key: String, messageId: String) = forget(mapOf(key to messageId))

  fun forget(messageIds: Map<String, String>) = change {
    messageIds.forEach { (key, messageId) ->
      delete(TABLE, "item_key = ? AND message_id = ?", arrayOf(key, messageId))
    }
  }

  fun forgetSentUntil(moments: Map<String, Long>) = change {
    moments.forEach { (key, moment) -> delete(TABLE, "item_key = ? AND sent_at <= ?", arrayOf(key, moment.toString())) }
  }

  fun forgetSession(sessionId: String) = change { delete(TABLE, "session_id = ?", arrayOf(sessionId)) }

  fun forgetAll() {
    change { forgetKeptMessages() }
    database.emptyLog()
  }

  @Synchronized
  private fun change(work: SQLiteDatabase.() -> Unit) = waitUntil(
    database.writableDatabase.transaction {
      work()
      lastEnd()
    },
  )

  private fun SQLiteDatabase.lastEnd(): Long =
    rawQuery("SELECT max(min(ifnull(ends_at, shown_at + $longestStay), shown_at + $longestStay)) FROM $TABLE", null).use {
      it.moveToFirst()
      it.getLong(0)
    }

  private fun SQLiteDatabase.deleteOld() {
    execSQL("DELETE FROM $TABLE WHERE shown_at < ? OR ends_at <= ?", arrayOf<Any>(now() - longestStay, now()))
  }
}

internal fun SQLiteDatabase.forgetKeptMessages() {
  delete(TABLE, null, null)
}
