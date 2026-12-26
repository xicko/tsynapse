package expo.modules.tsynapsenative

import android.content.ActivityNotFoundException
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Build
import android.provider.Settings
import expo.modules.tsynapsenative.mirror.MirrorListener

private const val SHOWN_SETTING = ":settings:fragment_args_key"
private const val WIRELESS_DEBUGGING = "toggle_adb_wireless"

internal fun wirelessDebuggingSettings(): Intent =
  Intent(Settings.ACTION_APPLICATION_DEVELOPMENT_SETTINGS).putExtra(SHOWN_SETTING, WIRELESS_DEBUGGING)

internal class SystemScreens(private val context: Context) {
  private val thisApp = Uri.fromParts("package", context.packageName, null)

  fun openAppInfo(): Boolean = openFirst(appInfo())

  fun openNotificationSettings(): Boolean = openFirst(notificationSettings(), appInfo())

  fun openChannelSettings(channel: String): Boolean {
    if (Build.VERSION.SDK_INT < Build.VERSION_CODES.O) return openNotificationSettings()
    return openFirst(
      Intent(Settings.ACTION_CHANNEL_NOTIFICATION_SETTINGS)
        .putExtra(Settings.EXTRA_APP_PACKAGE, context.packageName)
        .putExtra(Settings.EXTRA_CHANNEL_ID, channel),
      appInfo(),
    )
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

  fun openDeveloperOptions(): Boolean = openFirst(
    Intent(Settings.ACTION_APPLICATION_DEVELOPMENT_SETTINGS),
    Intent(Settings.ACTION_DEVICE_INFO_SETTINGS),
  )

  fun openWirelessDebugging(): Boolean =
    openFirst(wirelessDebuggingSettings(), Intent(Settings.ACTION_DEVICE_INFO_SETTINGS))

  fun openInstallPermission(): Boolean {
    if (Build.VERSION.SDK_INT < Build.VERSION_CODES.O) return false
    return openFirst(Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES, thisApp), appInfo())
  }

  private fun notificationSettings() =
    Intent(Settings.ACTION_APP_NOTIFICATION_SETTINGS).putExtra(Settings.EXTRA_APP_PACKAGE, context.packageName)

  private fun appInfo() = Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, thisApp)

  private fun openFirst(vararg screens: Intent): Boolean = screens.any { screen ->
    try {
      context.startActivity(screen.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
      true
    } catch (_: ActivityNotFoundException) {
      false
    }
  }
}
