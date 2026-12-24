package expo.modules.tsynapsenative.upkeep

import android.Manifest
import android.content.Context
import android.content.pm.PackageManager
import android.net.ConnectivityManager
import android.net.ConnectivityManager.RESTRICT_BACKGROUND_STATUS_DISABLED
import android.net.ConnectivityManager.RESTRICT_BACKGROUND_STATUS_WHITELISTED
import android.os.Build
import android.os.PowerManager
import androidx.core.content.ContextCompat
import androidx.core.content.pm.PackageInfoCompat
import expo.modules.tsynapsenative.mirror.MirrorListener
import expo.modules.tsynapsenative.mirror.OneTimeCodes
import expo.modules.tsynapsenative.root.AppOnPhone
import expo.modules.tsynapsenative.root.RootCommand
import expo.modules.tsynapsenative.root.RootMemory
import expo.modules.tsynapsenative.root.SetupPlaces
import expo.modules.tsynapsenative.root.SetupStep

internal class PhoneSetup(
  private val context: Context,
  private val app: AppOnPhone,
  private val memory: RootMemory,
  private val codes: OneTimeCodes,
  private val updatesByItself: () -> Boolean,
) : SetupPlaces {
  override val build: String
    get() {
      val installed = context.packageManager.getPackageInfo(context.packageName, 0)
      return "${PackageInfoCompat.getLongVersionCode(installed)} ${Build.FINGERPRINT}"
    }

  override fun isWanted(step: SetupStep): Boolean = when (step) {
    SetupStep.CODES -> memory.sendsCodes
    SetupStep.UPDATES -> updatesByItself()
    else -> true
  }

  override fun isInPlace(step: SetupStep): Boolean = when (step) {
    SetupStep.ACCESS -> MirrorListener.isAllowed(context)
    SetupStep.MESSAGES -> maySendMessages()
    SetupStep.BATTERY -> worksWhileThePhoneSleeps()
    SetupStep.BACKGROUND_DATA -> mayUseBackgroundData()
    SetupStep.CODES -> !codes.areHidden
    SetupStep.UPDATES -> mayInstall()
    SetupStep.UNUSED -> keepsPermissions()
  }

  override fun commandFor(step: SetupStep): RootCommand = when (step) {
    SetupStep.ACCESS -> RootCommand.allowListener(app, MirrorListener::class.java.name)
    SetupStep.MESSAGES -> RootCommand.allowMessages(app)
    SetupStep.BATTERY -> RootCommand.allowBackgroundWork(app)
    SetupStep.BACKGROUND_DATA -> RootCommand.allowBackgroundData(app)
    SetupStep.CODES -> RootCommand.showCodes(app)
    SetupStep.UPDATES -> RootCommand.allowInstalls(app)
    SetupStep.UNUSED -> RootCommand.keepPermissions(app)
  }

  override fun wasAccepted(step: SetupStep) {
    if (step == SetupStep.BACKGROUND_DATA) memory.hasDataRule = true
  }

  fun worksWhileThePhoneSleeps(): Boolean =
    context.getSystemService(PowerManager::class.java)?.isIgnoringBatteryOptimizations(context.packageName) == true

  private fun maySendMessages(): Boolean {
    if (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU) return true
    val answer = ContextCompat.checkSelfPermission(context, Manifest.permission.POST_NOTIFICATIONS)
    return answer == PackageManager.PERMISSION_GRANTED
  }

  private fun mayUseBackgroundData(): Boolean =
    when (context.getSystemService(ConnectivityManager::class.java)?.restrictBackgroundStatus) {
      RESTRICT_BACKGROUND_STATUS_WHITELISTED -> true
      RESTRICT_BACKGROUND_STATUS_DISABLED -> memory.hasDataRule
      else -> false
    }

  private fun mayInstall(): Boolean =
    Build.VERSION.SDK_INT < Build.VERSION_CODES.O || context.packageManager.canRequestPackageInstalls()

  private fun keepsPermissions(): Boolean =
    Build.VERSION.SDK_INT < Build.VERSION_CODES.R || context.packageManager.isAutoRevokeWhitelisted
}
