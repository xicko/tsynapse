package expo.modules.tsynapsenative.camera

import android.content.ContentValues
import android.database.Cursor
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

internal data class CameraChoice(
  val computer: Recipient,
  val folder: String,
  val everything: Boolean = false,
  val onlyCharging: Boolean = false,
)

internal data class CameraPlan(val choice: CameraChoice, val onSince: Long) {
  val computer get() = choice.computer
  val since get() = onSince.takeUnless { choice.everything }
}

internal class CameraMemory(
  private val database: ServiceDatabase,
  private val now: () -> Long = System::currentTimeMillis,
) {
  val plan: CameraPlan?
    get() = database.readSetting(SettingName.CAMERA)?.readAsObject {
      val choice = CameraChoice(
        computer = Recipient(getString("computerId"), getString("computerName")),
        folder = getString("folder"),
        everything = getBoolean("everything"),
        onlyCharging = getBoolean("onlyCharging"),
      )
      CameraPlan(choice, getLong("since"))
    }

  val obstacle: Obstacle?
    get() = Obstacle.read(database.readSetting(SettingName.CAMERA_OBSTACLE))

  val seen: String?
    get() = database.readSetting(SettingName.CAMERA_SEEN)

  fun choose(choice: CameraChoice) = database.writableDatabase.transaction {
    val chosen = JSONObject()
      .put("computerId", choice.computer.id)
      .put("computerName", choice.computer.name)
      .put("folder", choice.folder)
      .put("everything", choice.everything)
      .put("onlyCharging", choice.onlyCharging)
      .put("since", plan?.onSince ?: now())
    saveSetting(SettingName.CAMERA, chosen.toString())
    forgetSetting(SettingName.CAMERA_OBSTACLE)
    forgetSetting(SettingName.CAMERA_SEEN)
  }

  fun end() = database.writableDatabase.transaction {
    for (name in listOf(SettingName.CAMERA, SettingName.CAMERA_OBSTACLE, SettingName.CAMERA_SEEN)) forgetSetting(name)
  }

  fun note(plan: CameraPlan, obstacle: Obstacle?) = whileUsing(plan) {
    if (obstacle == null) forgetSetting(SettingName.CAMERA_OBSTACLE) else saveSetting(SettingName.CAMERA_OBSTACLE, obstacle.write())
  }

  fun rememberSeen(plan: CameraPlan, seen: String?) = whileUsing(plan) {
    if (seen == null) forgetSetting(SettingName.CAMERA_SEEN) else saveSetting(SettingName.CAMERA_SEEN, seen)
  }

  fun rememberSent(computer: Recipient, picture: Picture, sha256: String) {
    val row = ContentValues().apply {
      put("computer_id", computer.id)
      put("media_id", picture.id)
      put("taken_at", picture.takenAt)
      put("size", picture.size)
      put("sha256", sha256)
      put("sent_at", now())
    }
    database.writableDatabase.insertWithOnConflict("sent_photos", null, row, SQLiteDatabase.CONFLICT_REPLACE)
  }

  fun hasSent(computer: Recipient, sha256: String): Boolean =
    ask("SELECT EXISTS (SELECT 1 FROM sent_photos WHERE computer_id = ? AND sha256 = ?)", computer.id, sha256) { it.getInt(0) == 1 }

  fun sentTo(computer: Recipient): Sent =
    ask("SELECT COUNT(DISTINCT sha256), MAX(sent_at) FROM sent_photos WHERE computer_id = ?", computer.id) {
      Sent(it.getInt(0), if (it.isNull(1)) null else it.getLong(1))
    }

  fun unsent(computer: Recipient, found: List<Picture>): List<Picture> {
    val question = "SELECT media_id, taken_at, size FROM sent_photos WHERE computer_id = ?"
    val known = database.readableDatabase.rawQuery(question, arrayOf(computer.id)).use { rows ->
      buildSet { while (rows.moveToNext()) add(Triple(rows.getString(0), rows.getLong(1), rows.getLong(2))) }
    }
    return found.filter { Triple(it.id, it.takenAt, it.size) !in known }
  }

  private fun <T> ask(question: String, vararg about: String, read: (Cursor) -> T): T =
    database.readableDatabase.rawQuery(question, about).use { row ->
      row.moveToFirst()
      read(row)
    }

  private fun whileUsing(used: CameraPlan, change: SQLiteDatabase.() -> Unit) = database.writableDatabase.transaction {
    if (plan == used) change()
  }
}
