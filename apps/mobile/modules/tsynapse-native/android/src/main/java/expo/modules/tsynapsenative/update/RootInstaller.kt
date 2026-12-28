package expo.modules.tsynapsenative.update

import android.content.pm.PackageInstaller
import expo.modules.tsynapsenative.logInfo
import expo.modules.tsynapsenative.root.AppOnPhone
import expo.modules.tsynapsenative.root.RootAccess
import expo.modules.tsynapsenative.root.RootAnswer
import expo.modules.tsynapsenative.root.RootCommand
import expo.modules.tsynapsenative.root.RootDeed
import expo.modules.tsynapsenative.root.RootMemory
import java.io.File

private const val NO_SPACE = "INSTALL_FAILED_INSUFFICIENT_STORAGE"

internal class RootInstaller(
  private val app: AppOnPhone,
  private val root: RootAccess,
  private val memory: RootMemory,
  private val withoutRoot: Installer,
) : Installer {
  override val isAllowed: Boolean
    get() = root.isOn || withoutRoot.isAllowed

  override suspend fun install(apk: File, offer: OfferedApp, isAwaited: Boolean): InstallResult? {
    if (!root.isOn) return withoutRoot.install(apk, offer, isAwaited)
    val noted = memory.note(RootDeed.APP_INSTALLED, offer.release)
    val answer = root.run(RootCommand.install(app, apk, offer.size, offer.sha256))
    if (answer is RootAnswer.Finished && answer.code == 0) return null
    memory.takeBack(noted)
    val refusal = (answer as? RootAnswer.Finished)?.lines?.firstOrNull { it.startsWith("Failure") }
    if (refusal == null) {
      logInfo("root did not install the new app, so Android is asked")
      return withoutRoot.install(apk, offer, isAwaited)
    }
    return refusedWith(refusal, offer)
  }

  private fun refusedWith(refusal: String, offer: OfferedApp): InstallResult {
    val status = if (NO_SPACE in refusal) PackageInstaller.STATUS_FAILURE_STORAGE else PackageInstaller.STATUS_FAILURE
    val reason = refusal.substringAfter("[").substringBefore("]")
    return InstallResult(status, offer.release, offer.sha256, reason)
  }
}
