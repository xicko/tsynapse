package expo.modules.tsynapsenative.screenshots

import android.content.ContentValues
import android.database.sqlite.SQLiteDatabase
import androidx.core.database.sqlite.transaction
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.SettingName
import expo.modules.tsynapsenative.storage.forgetSetting
import expo.modules.tsynapsenative.storage.readSetting
import expo.modules.tsynapsenative.storage.saveSetting
import expo.modules.tsynapsenative.transfers.Recipient
import org.json.JSONException
import org.json.JSONObject

internal data class ScreenshotPlan(val folder: String, val computer: Recipient, val since: Long)

internal data class Screenshot(val documentId: String, val name: String, val size: Long, val takenAt: Long)

internal enum class Reason(val value: String) {
  NO_ACCESS("no-access"),
  HUB_AWAY("hub-away"),
  HUB_TOO_OLD("hub-too-old"),
  COMPUTER_AWAY("computer-away"),
  COMPUTER_GONE("computer-gone"),
  COMPUTER_TOO_OLD("computer-too-old"),
  COMPUTER_REFUSES("computer-refuses"),
  WIFI("wifi"),
}

internal data class Obstacle(val reason: Reason, val waiting: Int = 0, val detail: String? = null)

internal data class Sent(val count: Int, val lastAt: Long?)

internal class ScreenshotMemory(
  private val database: ServiceDatabase,
  private val now: () -> Long = System::currentTimeMillis,
) {
  val plan: ScreenshotPlan?
    get() = read(SettingName.SCREENSHOTS) {
      ScreenshotPlan(
        folder = getString("folder"),
        computer = Recipient(getString("computerId"), getString("computerName")),
        since = getLong("since"),
      )
    }

  val obstacle: Obstacle?
    get() = read(SettingName.SCREENSHOT_OBSTACLE) {
      val reason = getString("reason")
      Reason.entries.find { it.value == reason }?.let { Obstacle(it, getInt("waiting"), optString("detail").ifEmpty { null }) }
    }

  val sent: Sent
    get() = database.readableDatabase.rawQuery("SELECT COUNT(*), MAX(sent_at) FROM sent_screenshots", null).use { row ->
      row.moveToFirst()
      Sent(row.getInt(0), if (row.isNull(1)) null else row.getLong(1))
    }

  fun reads(folder: String): Boolean = plan?.folder == folder

  fun begin(folder: String, computer: Recipient) = database.writableDatabase.transaction {
    val since = plan?.since
    if (since == null) delete("sent_screenshots", null, null)
    val wanted = JSONObject()
      .put("folder", folder)
      .put("computerId", computer.id)
      .put("computerName", computer.name)
      .put("since", since ?: now())
    saveSetting(SettingName.SCREENSHOTS, wanted.toString())
    forgetSetting(SettingName.SCREENSHOT_OBSTACLE)
  }

  fun end() = database.writableDatabase.transaction {
    delete("sent_screenshots", null, null)
    forgetSetting(SettingName.SCREENSHOTS)
    forgetSetting(SettingName.SCREENSHOT_OBSTACLE)
  }

  fun note(plan: ScreenshotPlan, obstacle: Obstacle?) = whileUsing(plan) {
    if (obstacle == null) return@whileUsing forgetSetting(SettingName.SCREENSHOT_OBSTACLE)
    val noted = JSONObject()
      .put("reason", obstacle.reason.value)
      .put("waiting", obstacle.waiting)
      .putOpt("detail", obstacle.detail)
    saveSetting(SettingName.SCREENSHOT_OBSTACLE, noted.toString())
  }

  fun rememberSent(plan: ScreenshotPlan, screenshot: Screenshot) = whileUsing(plan) {
    val row = ContentValues().apply {
      put("document_id", screenshot.documentId)
      put("taken_at", screenshot.takenAt)
      put("size", screenshot.size)
      put("sent_at", now())
    }
    insertWithOnConflict("sent_screenshots", null, row, SQLiteDatabase.CONFLICT_IGNORE)
  }

  fun unsent(found: List<Screenshot>): List<Screenshot> {
    val known = database.readableDatabase.rawQuery("SELECT document_id, taken_at, size FROM sent_screenshots", null).use { rows ->
      buildSet { while (rows.moveToNext()) add(Triple(rows.getString(0), rows.getLong(1), rows.getLong(2))) }
    }
    return found.filter { Triple(it.documentId, it.takenAt, it.size) !in known }
  }

  private fun whileUsing(used: ScreenshotPlan, change: SQLiteDatabase.() -> Unit) = database.writableDatabase.transaction {
    if (plan == used) change()
  }

  private fun <T> read(name: String, parse: JSONObject.() -> T?): T? {
    val saved = database.readableDatabase.readSetting(name) ?: return null
    return try {
      JSONObject(saved).parse()
    } catch (_: JSONException) {
      null
    }
  }
}
