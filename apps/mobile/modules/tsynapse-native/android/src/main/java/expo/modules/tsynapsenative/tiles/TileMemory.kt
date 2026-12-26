package expo.modules.tsynapsenative.tiles

import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.SettingName.WAKE_TILE
import expo.modules.tsynapsenative.storage.forgetSetting
import expo.modules.tsynapsenative.storage.readSetting
import expo.modules.tsynapsenative.storage.saveSetting
import org.json.JSONException
import org.json.JSONObject

internal data class Chosen(val id: String, val name: String)

internal class TileMemory(private val database: ServiceDatabase) {
  val chosen: Chosen?
    get() = try {
      database.readableDatabase.readSetting(WAKE_TILE)?.let(::JSONObject)?.run { Chosen(getString("id"), getString("name")) }
    } catch (_: JSONException) {
      null
    }

  @Synchronized
  fun choose(computer: Chosen?) {
    val settings = database.writableDatabase
    if (computer == null) return settings.forgetSetting(WAKE_TILE)
    settings.saveSetting(WAKE_TILE, JSONObject().put("id", computer.id).put("name", computer.name).toString())
  }

  @Synchronized
  fun replace(before: Chosen?, after: Chosen?) {
    if (before != after && chosen == before) choose(after)
  }
}
