package expo.modules.tsynapsenative

import android.content.ActivityNotFoundException
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Build
import android.provider.Settings
import android.widget.Toast
import androidx.core.content.ContextCompat
import expo.modules.tsynapsenative.mirror.MirrorListener

private const val SHOWN_SETTING = ":settings:fragment_args_key"
private const val WIRELESS_DEBUGGING = "toggle_adb_wireless"
private const val MOCK_LOCATION_APP = "mock_location_app"
private const val VOICE_SETTINGS = "com.android.settings.TTS_SETTINGS"

internal fun wirelessDebuggingSettings(): Intent =
  Intent(Settings.ACTION_APPLICATION_DEVELOPMENT_SETTINGS).putExtra(SHOWN_SETTING, WIRELESS_DEBUGGING)

internal fun mockLocationSettings(): Intent =
  Intent(Settings.ACTION_APPLICATION_DEVELOPMENT_SETTINGS).putExtra(SHOWN_SETTING, MOCK_LOCATION_APP)

internal class SystemScreens(private val context: Context, private val sdk: Int = Build.VERSION.SDK_INT) {
  private val thisApp = Uri.fromParts("package", context.packageName, null)

  fun openAppInfo(): Boolean = openFirst(appInfo())

  fun openNotificationSettings(): Boolean = openFirst(notificationSettings(), appInfo())

  fun openChannelSettings(channel: String): Boolean =
    openFirst(channelSettings(context.packageName, channel), appInfo())

  fun openKindSettings(app: String, channel: String): Boolean = when (channel) {
    "" -> openFirst(notificationSettings(app))
    else -> openFirst(channelSettings(app, channel), notificationSettings(app))
  }

  fun openBubbleSettings(): Boolean {
    if (Build.VERSION.SDK_INT < Build.VERSION_CODES.Q) return openNotificationSettings()
    val bubbles = Intent(Settings.ACTION_APP_NOTIFICATION_BUBBLE_SETTINGS)
      .putExtra(Settings.EXTRA_APP_PACKAGE, context.packageName)
    return openFirst(bubbles, notificationSettings(), appInfo())
  }

  fun openMirrorSettings(): Boolean {
    val allListeners = Intent(Settings.ACTION_NOTIFICATION_LISTENER_SETTINGS)
    if (Build.VERSION.SDK_INT < Build.VERSION_CODES.R) return openFirst(allListeners)
    val thisListener = Intent(Settings.ACTION_NOTIFICATION_LISTENER_DETAIL_SETTINGS).putExtra(
      Settings.EXTRA_NOTIFICATION_LISTENER_COMPONENT_NAME,
      MirrorListener.component(context).flattenToString(),
    )
    return openFirst(thisListener, allListeners)
  }

  fun askForUnrestrictedBattery(): Boolean = openFirst(
    Intent(Settings.ACTION_REQUEST_IGNORE_BATTERY_OPTIMIZATIONS, thisApp),
    Intent(Settings.ACTION_IGNORE_BATTERY_OPTIMIZATION_SETTINGS),
  )

  val lacksDeveloperOptions: Boolean
    get() = debuggingSetting(context.contentResolver, Settings.Global.DEVELOPMENT_SETTINGS_ENABLED, sdk) == SwitchState.OFF

  fun openDeveloperOptions(): Boolean = openOrSayWhere(Intent(Settings.ACTION_APPLICATION_DEVELOPMENT_SETTINGS))

  fun openMockLocationChoice(): Boolean = openOrSayWhere(mockLocationSettings())

  private fun openOrSayWhere(page: Intent): Boolean {
    val leadsToBuildNumber = lacksDeveloperOptions
    val isOpen = openForDevelopers(page)
    if (isOpen && leadsToBuildNumber) sayWhereTheyAre()
    return isOpen
  }

  private fun sayWhereTheyAre() = ContextCompat.getMainExecutor(context).execute {
    val buildNumber = wordOfThePhone(context, R.string.tsynapse_setting_build_number)
    Toast.makeText(context, context.getString(R.string.tsynapse_build_number, buildNumber), Toast.LENGTH_LONG).show()
  }

  fun openWirelessDebugging(): Boolean = openForDevelopers(wirelessDebuggingSettings())

  fun openInstallPermission(): Boolean =
    openFirst(Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES, thisApp), appInfo())

  fun openAllFilesAccess(): Boolean {
    if (Build.VERSION.SDK_INT < Build.VERSION_CODES.R) return false
    return openFirst(
      Intent(Settings.ACTION_MANAGE_APP_ALL_FILES_ACCESS_PERMISSION, thisApp),
      Intent(Settings.ACTION_MANAGE_ALL_FILES_ACCESS_PERMISSION),
      appInfo(),
    )
  }

  fun openVoiceSettings(): Boolean =
    openFirst(Intent(VOICE_SETTINGS), Intent(Settings.ACTION_ACCESSIBILITY_SETTINGS), Intent(Settings.ACTION_SETTINGS))

  private fun notificationSettings(app: String = context.packageName) =
    Intent(Settings.ACTION_APP_NOTIFICATION_SETTINGS).putExtra(Settings.EXTRA_APP_PACKAGE, app)

  private fun channelSettings(app: String, channel: String) = Intent(Settings.ACTION_CHANNEL_NOTIFICATION_SETTINGS)
    .putExtra(Settings.EXTRA_APP_PACKAGE, app)
    .putExtra(Settings.EXTRA_CHANNEL_ID, channel)

  private fun appInfo() = Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, thisApp)

  private fun openForDevelopers(page: Intent): Boolean {
    val aboutThePhone = Intent(Settings.ACTION_DEVICE_INFO_SETTINGS)
    return if (lacksDeveloperOptions) openFirst(aboutThePhone, page) else openFirst(page, aboutThePhone)
  }

  private fun openFirst(vararg screens: Intent): Boolean = screens.any { screen ->
    try {
      context.startActivity(screen.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
      true
    } catch (_: ActivityNotFoundException) {
      false
    }
  }
}
