package expo.modules.tsynapsenative.tiles

import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.readSetting
import expo.modules.tsynapsenative.storage.saveSetting
import org.json.JSONException
import org.json.JSONObject

internal data class TileTarget(val id: String, val name: String)

internal class TileMemory(private val database: ServiceDatabase, private val setting: String) {
  val chosen: TileTarget?
    get() = try {
      database.readSetting(setting)?.let(::JSONObject)?.run { TileTarget(getString("id"), getString("name")) }
    } catch (_: JSONException) {
      null
    }

  @Synchronized
  fun choose(wanted: TileTarget?) =
    database.saveSetting(setting, wanted?.let { JSONObject().put("id", it.id).put("name", it.name).toString() })

  @Synchronized
  fun replace(before: TileTarget?, after: TileTarget?) {
    if (before != after && chosen == before) choose(after)
  }
}
