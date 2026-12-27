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
  val receivesCopies: Boolean = false,
  val receivesChats: Boolean = false,
  val fetchesStraight: Boolean = false,
) {
  fun toJson(): String = withChats().put("fetchesStraight", fetchesStraight).toString()

  fun toJsonForOldHubs(): List<String> =
    listOf(withChats(), withCopies(), withFiles(), basics()).map(JSONObject::toString)

  private fun withChats() = withCopies().put("receivesChats", receivesChats)

  private fun withCopies() = withFiles().put("receivesCopies", receivesCopies)

  private fun withFiles() = basics().put("receivesFiles", receivesFiles)

  private fun basics() = JSONObject()
    .put("kind", kind)
    .put("model", model)
    .put("system", system)
    .put("chosenName", chosenName)
    .put("appVersion", appVersion)

  companion object {
    fun read(context: Context, receivesFiles: Boolean, receivesCopies: Boolean) = PhoneFacts(
      kind = if (context.resources.configuration.smallestScreenWidthDp >= TABLET_WIDTH) "tablet" else "phone",
      model = modelOf(Build.MANUFACTURER.orEmpty(), Build.MODEL.orEmpty()),
      system = "Android ${Build.VERSION.RELEASE}",
      chosenName = Settings.Global.getString(context.contentResolver, Settings.Global.DEVICE_NAME).orEmpty(),
      appVersion = context.packageManager.getPackageInfo(context.packageName, 0).versionName.orEmpty(),
      receivesFiles = receivesFiles,
      receivesCopies = receivesCopies,
      receivesChats = true,
      fetchesStraight = receivesFiles,
    )

    fun modelOf(maker: String, product: String): String {
      if (maker.isBlank() || product.startsWith(maker, ignoreCase = true)) return product
      return "${maker.replaceFirstChar(Char::uppercaseChar)} $product".trim()
    }
  }
}
