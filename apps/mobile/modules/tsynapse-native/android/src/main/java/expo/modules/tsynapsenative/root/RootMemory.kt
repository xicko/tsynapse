package expo.modules.tsynapsenative.root

import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.SettingName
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
  SHELL_OPENED("shell-opened"),
  COPIES_READ("copies-read"),
  MOCK_LOCATION("mock-location"),
}

internal data class DoneWithRoot(val deed: RootDeed, val at: Long, val detail: String?)

internal class RootMemory(
  private val database: ServiceDatabase,
  private val now: () -> Long = System::currentTimeMillis,
) {
  var choice: RootChoice?
    get() = database.readSetting(SettingName.ROOT_USE).let { saved -> RootChoice.entries.find { it.value == saved } }
    set(choice) = database.saveSetting(SettingName.ROOT_USE, choice?.value)

  var hasDataRule: Boolean
    get() = database.readSetting(SettingName.ROOT_DATA_RULE) != null
    set(isSet) = database.saveSetting(SettingName.ROOT_DATA_RULE, if (isSet) "true" else null)

  var sendsCodes: Boolean
    get() = database.readSetting(SettingName.ROOT_CODES)?.toBooleanStrictOrNull() ?: true
    set(enabled) = database.saveSetting(SettingName.ROOT_CODES, enabled.toString())

  var setup: SetupRecord
    get() = SetupRecord.read(database.readSetting(SettingName.ROOT_SETUP))
    set(record) = database.saveSetting(SettingName.ROOT_SETUP, record.write())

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
    database.saveSetting(SettingName.ROOT_LOG, JSONArray(log).toString())
  }

  private fun readLog(): List<JSONObject> = try {
    val log = JSONArray(database.readSetting(SettingName.ROOT_LOG) ?: "[]")
    List(log.length()) { log.getJSONObject(it) }
  } catch (_: JSONException) {
    emptyList()
  }

  private fun readDeed(entry: JSONObject): DoneWithRoot? {
    val deed = RootDeed.entries.find { it.value == entry.optString("deed") } ?: return null
    return DoneWithRoot(deed, entry.optLong("at"), entry.optString("detail").ifEmpty { null })
  }
}
