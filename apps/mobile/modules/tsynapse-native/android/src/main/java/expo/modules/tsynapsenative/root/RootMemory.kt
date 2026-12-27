package expo.modules.tsynapsenative.root

import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.SettingName
import expo.modules.tsynapsenative.storage.forgetSetting
import expo.modules.tsynapsenative.storage.readSetting
import expo.modules.tsynapsenative.storage.saveSetting
import org.json.JSONArray
import org.json.JSONException
import org.json.JSONObject

private const val MOST_REMEMBERED = 30

internal enum class RootChoice(val value: String) {
  AGREED("agreed"),
  REFUSED("refused"),
}

internal enum class RootDeed(val value: String) {
  ACCESS("access"),
  MESSAGES("messages"),
  BATTERY("battery"),
  BACKGROUND_DATA("background-data"),
  CODES("codes"),
  UPDATES("updates"),
  UNUSED("unused"),
  TAILSCALE("tailscale"),
  LISTENER_BOUND("listener-bound"),
  APP_INSTALLED("app-installed"),
  ADB_OPENED("adb-opened"),
  ADB_CLOSED("adb-closed"),
  MODULE_INSTALLED("module-installed"),
  BUBBLES_ALLOWED("bubbles-allowed"),
  TAILSCALE_STARTED("tailscale-started"),
}

internal data class DoneWithRoot(val deed: RootDeed, val at: Long, val detail: String?)

internal class RootMemory(
  private val database: ServiceDatabase,
  private val now: () -> Long = System::currentTimeMillis,
) {
  var choice: RootChoice?
    get() = read(SettingName.ROOT_USE).let { saved -> RootChoice.entries.find { it.value == saved } }
    set(choice) = if (choice == null) forget(SettingName.ROOT_USE) else write(SettingName.ROOT_USE, choice.value)

  var hasDataRule: Boolean
    get() = read(SettingName.ROOT_DATA_RULE) != null
    set(isSet) = if (isSet) write(SettingName.ROOT_DATA_RULE, "true") else forget(SettingName.ROOT_DATA_RULE)

  var sendsCodes: Boolean
    get() = read(SettingName.ROOT_CODES)?.toBooleanStrictOrNull() ?: true
    set(enabled) = write(SettingName.ROOT_CODES, enabled.toString())

  var setup: SetupRecord
    get() = SetupRecord.read(read(SettingName.ROOT_SETUP))
    set(record) = write(SettingName.ROOT_SETUP, record.write())

  val done: List<DoneWithRoot>
    get() = readLog().mapNotNull(::readDeed)

  @Synchronized
  fun note(deed: RootDeed, detail: String? = null): DoneWithRoot {
    val entry = DoneWithRoot(deed, now(), detail)
    keep(done + entry)
    return entry
  }

  @Synchronized
  fun takeBack(entry: DoneWithRoot) = keep(done - entry)

  private fun keep(entries: List<DoneWithRoot>) {
    val log = entries.takeLast(MOST_REMEMBERED).map { entry ->
      JSONObject().put("deed", entry.deed.value).put("at", entry.at).putOpt("detail", entry.detail)
    }
    write(SettingName.ROOT_LOG, JSONArray(log).toString())
  }

  private fun readLog(): List<JSONObject> = try {
    val log = JSONArray(read(SettingName.ROOT_LOG) ?: "[]")
    List(log.length()) { log.getJSONObject(it) }
  } catch (_: JSONException) {
    emptyList()
  }

  private fun readDeed(entry: JSONObject): DoneWithRoot? {
    val deed = RootDeed.entries.find { it.value == entry.optString("deed") } ?: return null
    return DoneWithRoot(deed, entry.optLong("at"), entry.optString("detail").ifEmpty { null })
  }

  private fun read(name: String): String? = database.readableDatabase.readSetting(name)

  private fun write(name: String, value: String) = database.writableDatabase.saveSetting(name, value)

  private fun forget(name: String) = database.writableDatabase.forgetSetting(name)
}
