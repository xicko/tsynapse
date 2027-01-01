package expo.modules.tsynapsenative.mocklocation

import android.content.Context
import android.provider.Settings
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.SettingName
import expo.modules.tsynapsenative.storage.readSetting
import expo.modules.tsynapsenative.storage.saveSetting
import org.json.JSONException
import org.json.JSONObject

internal class ThisStart(private val context: Context) {
  val ofThePhone by lazy { Settings.Global.getInt(context.contentResolver, Settings.Global.BOOT_COUNT, 0).toString() }
  val ofPhoneAndApp by lazy { "$ofThePhone ${context.packageManager.getPackageInfo(context.packageName, 0).lastUpdateTime}" }
}

internal class MockMemory(private val database: ServiceDatabase, private val start: ThisStart) {
  var hasTakenProviders: Boolean
    get() = database.readSetting(SettingName.MOCK_TAKEN)?.let { it == start.ofThePhone } ?: false
    set(taken) = database.saveSetting(SettingName.MOCK_TAKEN, if (taken) start.ofThePhone else null)

  var owesALook: Boolean
    get() = database.readSetting(SettingName.MOCK_ASKED) != null
    set(owes) = database.saveSetting(SettingName.MOCK_ASKED, if (owes) "true" else null)

  var untold: MockReport?
    get() = database.readSetting(SettingName.MOCK_UNTOLD)?.let(MockReport::read)
    set(report) = database.saveSetting(SettingName.MOCK_UNTOLD, report?.write())

  var begunStart: Long?
    get() = database.readSetting(SettingName.MOCK_BEGUN)?.toLongOrNull()
    set(firstRevision) = database.saveSetting(SettingName.MOCK_BEGUN, firstRevision?.toString())

  val revision: Long?
    get() = saved()?.optJSONObject("document")?.optLong("revision")

  fun ofThisStart(): MockLocation? {
    val saved = saved()?.takeIf { it.optString("start") == start.ofPhoneAndApp } ?: return null
    return readToldLocation(saved.getJSONObject("document"), saved.optLong("readAt"))?.mock
  }

  fun keep(document: JSONObject, readAt: Long) {
    val saved = JSONObject().put("document", document).put("readAt", readAt).put("start", start.ofPhoneAndApp)
    database.saveSetting(SettingName.MOCK_LOCATION, saved.toString())
  }

  fun forget() = database.saveSetting(SettingName.MOCK_LOCATION, null)

  private fun saved(): JSONObject? = try {
    database.readSetting(SettingName.MOCK_LOCATION)?.let(::JSONObject)
  } catch (_: JSONException) {
    null
  }
}
