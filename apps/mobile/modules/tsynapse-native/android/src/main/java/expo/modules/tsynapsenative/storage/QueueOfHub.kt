package expo.modules.tsynapsenative.storage

import android.database.sqlite.SQLiteDatabase
import expo.modules.tsynapsenative.storage.SettingName.MIRRORS_SINCE
import expo.modules.tsynapsenative.storage.SettingName.QUEUE_ID
import java.util.UUID

private const val WAITS_UNTIL = "queue-of-hub-until"

private val waitedForTheHub = listOf(WAITS_UNTIL, "queue-of-hub", "hub-id")

internal val SQLiteDatabase.queueId: String
  get() = readSetting(QUEUE_ID) ?: beginQueue()

internal val SQLiteDatabase.lastSequence: Long
  get() = rawQuery("SELECT seq FROM sqlite_sequence WHERE name = 'waiting'", null).use { rows ->
    if (rows.moveToFirst()) rows.getLong(0) else 0
  }

internal fun SQLiteDatabase.beginQueue(): String =
  UUID.randomUUID().toString().also { saveSetting(QUEUE_ID, it) }

internal fun SQLiteDatabase.emptyQueue(now: Long, through: Long = lastSequence) {
  delete("waiting", "id <= ?", arrayOf(through.toString()))
  delete("dropped", null, null)
  delete("removals", null, null)
  if (readSetting(MIRRORS_SINCE) != null) saveSetting(MIRRORS_SINCE, now.toString())
  beginQueue()
}

internal fun SQLiteDatabase.emptyQueueThatWaitedForTheHub(now: Long) {
  readSetting(WAITS_UNTIL)?.toLongOrNull()?.let { emptyQueue(now, through = it) }
  waitedForTheHub.forEach(::forgetSetting)
}
