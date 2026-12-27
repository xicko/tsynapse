package expo.modules.tsynapsenative.tiles

import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.forgetSetting
import expo.modules.tsynapsenative.storage.readSetting
import expo.modules.tsynapsenative.storage.saveSetting
import org.json.JSONException
import org.json.JSONObject

internal data class Chosen(val id: String, val name: String)

internal class TileMemory(private val database: ServiceDatabase, private val setting: String) {
  val chosen: Chosen?
    get() = try {
      database.readableDatabase.readSetting(setting)?.let(::JSONObject)?.run { Chosen(getString("id"), getString("name")) }
    } catch (_: JSONException) {
      null
    }

  @Synchronized
  fun choose(wanted: Chosen?) {
    val settings = database.writableDatabase
    if (wanted == null) return settings.forgetSetting(setting)
    settings.saveSetting(setting, JSONObject().put("id", wanted.id).put("name", wanted.name).toString())
  }

  @Synchronized
  fun replace(before: Chosen?, after: Chosen?) {
    if (before != after && chosen == before) choose(after)
  }
}
