package expo.modules.tsynapsenative.clipboard

import android.app.Activity
import android.content.Intent
import android.content.pm.PackageManager
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.mirror.nameOf
import expo.modules.tsynapsenative.storage.ServiceSettings
import org.json.JSONArray
import org.json.JSONException
import org.json.JSONObject

internal data class CallingApp(val packageName: String, val name: String, val installedAt: Long)

internal fun Activity.whoAsks(): CallingApp? {
  val isPassedOn = intent.flags and Intent.FLAG_ACTIVITY_FORWARD_RESULT != 0
  val caller = callingPackage?.takeUnless { isPassedOn } ?: return null
  val installedAt = try {
    packageManager.getPackageInfo(caller, 0).firstInstallTime
  } catch (_: PackageManager.NameNotFoundException) {
    return null
  }
  return CallingApp(caller, packageManager.nameOf(caller).ifBlank { caller }, installedAt)
}

internal class TrustedApps(private val settings: ServiceSettings) {
  fun all(): List<CallingApp> = try {
    val saved = JSONArray(settings.trustedApps.orEmpty().ifEmpty { "[]" })
    List(saved.length()) { index ->
      val entry = saved.getJSONObject(index)
      CallingApp(entry.getString("packageName"), entry.getString("name"), entry.getLong("installedAt"))
    }
  } catch (failure: JSONException) {
    logFailure("reading which apps may send a text", failure)
    emptyList()
  }

  fun trusts(app: CallingApp): Boolean =
    all().any { it.packageName == app.packageName && it.installedAt == app.installedAt }

  @Synchronized
  fun trust(app: CallingApp) = save(others(app.packageName) + app)

  @Synchronized
  fun forget(packageName: String) = save(others(packageName))

  private fun others(packageName: String) = all().filterNot { it.packageName == packageName }

  private fun save(apps: List<CallingApp>) {
    val entries = apps.map { (packageName, name, installedAt) ->
      JSONObject().put("packageName", packageName).put("name", name).put("installedAt", installedAt)
    }
    settings.trustedApps = JSONArray(entries).toString()
  }
}
