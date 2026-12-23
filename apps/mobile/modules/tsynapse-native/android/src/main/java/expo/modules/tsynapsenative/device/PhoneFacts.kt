package expo.modules.tsynapsenative.device

import android.content.Context
import android.os.Build
import android.provider.Settings
import org.json.JSONObject

private const val TABLET_WIDTH = 600

internal data class PhoneFacts(
  val kind: String,
  val model: String,
  val system: String,
  val chosenName: String,
  val appVersion: String,
  val receivesFiles: Boolean = false,
) {
  fun toJson(): String = basics().put("receivesFiles", receivesFiles).toString()

  fun toJsonForOldHub(): String = basics().toString()

  private fun basics() = JSONObject()
    .put("kind", kind)
    .put("model", model)
    .put("system", system)
    .put("chosenName", chosenName)
    .put("appVersion", appVersion)

  companion object {
    fun read(context: Context, receivesFiles: Boolean) = PhoneFacts(
      kind = if (context.resources.configuration.smallestScreenWidthDp >= TABLET_WIDTH) "tablet" else "phone",
      model = modelOf(Build.MANUFACTURER.orEmpty(), Build.MODEL.orEmpty()),
      system = "Android ${Build.VERSION.RELEASE}",
      chosenName = Settings.Global.getString(context.contentResolver, Settings.Global.DEVICE_NAME).orEmpty(),
      appVersion = context.packageManager.getPackageInfo(context.packageName, 0).versionName.orEmpty(),
      receivesFiles = receivesFiles,
    )

    fun modelOf(maker: String, product: String): String {
      if (maker.isBlank() || product.startsWith(maker, ignoreCase = true)) return product
      return "${maker.replaceFirstChar(Char::uppercaseChar)} $product".trim()
    }
  }
}
