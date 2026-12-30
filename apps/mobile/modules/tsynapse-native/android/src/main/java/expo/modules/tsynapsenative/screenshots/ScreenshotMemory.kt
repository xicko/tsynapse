package expo.modules.tsynapsenative.screenshots

import android.content.ContentValues
import android.database.sqlite.SQLiteDatabase
import androidx.core.database.sqlite.transaction
import expo.modules.tsynapsenative.shelves.Obstacle
import expo.modules.tsynapsenative.shelves.Picture
import expo.modules.tsynapsenative.shelves.Sent
import expo.modules.tsynapsenative.shelves.readAsObject
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.SettingName
import expo.modules.tsynapsenative.storage.forgetSetting
import expo.modules.tsynapsenative.storage.readSetting
import expo.modules.tsynapsenative.storage.saveSetting
import expo.modules.tsynapsenative.transfers.Recipient
import org.json.JSONObject

internal data class ScreenshotPlan(val folder: String, val computer: Recipient, val since: Long)

internal class ScreenshotMemory(
  private val database: ServiceDatabase,
  private val now: () -> Long = System::currentTimeMillis,
) {
  val plan: ScreenshotPlan?
    get() = database.readSetting(SettingName.SCREENSHOTS)?.readAsObject {
      ScreenshotPlan(
        folder = getString("folder"),
        computer = Recipient(getString("computerId"), getString("computerName")),
        since = getLong("since"),
      )
    }

  val obstacle: Obstacle?
    get() = Obstacle.read(database.readSetting(SettingName.SCREENSHOT_OBSTACLE))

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
    if (obstacle == null) forgetSetting(SettingName.SCREENSHOT_OBSTACLE) else saveSetting(SettingName.SCREENSHOT_OBSTACLE, obstacle.write())
  }

  fun rememberSent(plan: ScreenshotPlan, screenshot: Picture) = whileUsing(plan) {
    val row = ContentValues().apply {
      put("document_id", screenshot.id)
      put("taken_at", screenshot.takenAt)
      put("size", screenshot.size)
      put("sent_at", now())
    }
    insertWithOnConflict("sent_screenshots", null, row, SQLiteDatabase.CONFLICT_IGNORE)
  }

  fun unsent(found: List<Picture>): List<Picture> {
    val known = database.readableDatabase.rawQuery("SELECT document_id, taken_at, size FROM sent_screenshots", null).use { rows ->
      buildSet { while (rows.moveToNext()) add(Triple(rows.getString(0), rows.getLong(1), rows.getLong(2))) }
    }
    return found.filter { Triple(it.id, it.takenAt, it.size) !in known }
  }

  private fun whileUsing(used: ScreenshotPlan, change: SQLiteDatabase.() -> Unit) = database.writableDatabase.transaction {
    if (plan == used) change()
  }
}
