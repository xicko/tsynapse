package expo.modules.tsynapsenative.storage

import android.database.sqlite.SQLiteDatabase
import expo.modules.tsynapsenative.storage.SettingName.HUB_ID
import expo.modules.tsynapsenative.storage.SettingName.MIRRORS_SINCE
import expo.modules.tsynapsenative.storage.SettingName.QUEUE_ID
import expo.modules.tsynapsenative.storage.SettingName.QUEUE_OF_HUB
import expo.modules.tsynapsenative.storage.SettingName.QUEUE_OF_HUB_UNTIL
import java.util.UUID

internal val SQLiteDatabase.queueId: String
  get() = readSetting(QUEUE_ID) ?: beginQueue()

internal val SQLiteDatabase.queueWaitsForHubId: Boolean
  get() = readSetting(QUEUE_OF_HUB) != null

internal val SQLiteDatabase.lastSequence: Long
  get() = rawQuery("SELECT seq FROM sqlite_sequence WHERE name = 'waiting'", null).use { rows ->
    if (rows.moveToFirst()) rows.getLong(0) else 0
  }

internal fun SQLiteDatabase.beginQueue(): String =
  UUID.randomUUID().toString().also { saveSetting(QUEUE_ID, it) }

internal fun SQLiteDatabase.setQueueAside(now: Long) {
  val hubId = readSetting(HUB_ID)
  when {
    queueWaitsForHubId -> delete("waiting", "id > ?", arrayOf(readSetting(QUEUE_OF_HUB_UNTIL)))

    hubId == null -> emptyQueue(through = lastSequence, now)

    else -> {
      saveSetting(QUEUE_OF_HUB, hubId)
      saveSetting(QUEUE_OF_HUB_UNTIL, lastSequence.toString())
    }
  }
}

internal fun SQLiteDatabase.giveQueueTo(hubId: String?, now: Long) {
  val owner = readSetting(QUEUE_OF_HUB) ?: return
  val until = readSetting(QUEUE_OF_HUB_UNTIL)?.toLongOrNull() ?: lastSequence
  if (owner != hubId) emptyQueue(through = until, now)
  forgetSetting(QUEUE_OF_HUB)
  forgetSetting(QUEUE_OF_HUB_UNTIL)
}

private fun SQLiteDatabase.emptyQueue(through: Long, now: Long) {
  delete("waiting", "id <= ?", arrayOf(through.toString()))
  delete("dropped", null, null)
  delete("removals", null, null)
  if (readSetting(MIRRORS_SINCE) != null) saveSetting(MIRRORS_SINCE, now.toString())
  beginQueue()
}
