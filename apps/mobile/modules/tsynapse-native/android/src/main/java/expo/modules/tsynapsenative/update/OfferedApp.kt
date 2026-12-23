package expo.modules.tsynapsenative.update

import org.json.JSONObject

private const val ANDROID = "android"
private const val APK = "apk"
private const val LARGEST_APP = 1L shl 30

private val processors = mapOf("arm64" to "arm64-v8a", "amd64" to "x86_64")
private val nameShape = Regex("^tsynapse-[0-9a-z][0-9a-z.-]{0,80}$")
private val digestShape = Regex("^[0-9a-f]{64}$")

internal data class OfferedApp(
  val release: String,
  val name: String,
  val versionCode: Long,
  val certificate: String,
  val size: Long,
  val sha256: String,
)

internal fun offerIn(list: JSONObject, phoneRuns: List<String>): OfferedApp? {
  val apps = list.optJSONArray("apps") ?: return null
  return (0 until apps.length())
    .mapNotNull(apps::optJSONObject)
    .filter { it.optString("os") == ANDROID && it.optString("bundle") == APK }
    .filter { processors[it.optString("arch")] in phoneRuns }
    .firstNotNullOfOrNull { readOffer(list.optString("version"), it) }
}

private fun readOffer(release: String, app: JSONObject): OfferedApp? = OfferedApp(
  release = release,
  name = app.optString("name"),
  versionCode = app.optLong("versionCode"),
  certificate = app.optString("certificate"),
  size = app.optLong("sizeBytes"),
  sha256 = app.optString("sha256"),
).takeIf {
  nameShape.matches(it.name) && digestShape.matches(it.sha256) && digestShape.matches(it.certificate) &&
    it.versionCode > 0 && it.size in 1..LARGEST_APP
}
