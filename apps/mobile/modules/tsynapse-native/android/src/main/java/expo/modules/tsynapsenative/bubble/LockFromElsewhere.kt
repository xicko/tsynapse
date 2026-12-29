package expo.modules.tsynapsenative.bubble

import android.app.KeyguardManager
import android.content.Context
import expo.modules.tsynapsenative.hub.HubAnswer
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.logInfo
import expo.modules.tsynapsenative.schedule.WorkSchedule
import expo.modules.tsynapsenative.storage.ServiceSettings
import expo.modules.tsynapsenative.widgets.Widgets

private const val NO_ACCESS = 403

internal class LockFromElsewhere(
  private val context: Context,
  private val settings: ServiceSettings,
  private val hub: HubLink,
  private val appLock: AppLock,
  private val widgets: Widgets,
  private val schedule: WorkSchedule,
) {
  val isUntold: Boolean
    get() = settings.untoldLock != null

  fun carryOut() {
    val hasScreenLock = context.getSystemService(KeyguardManager::class.java).isDeviceSecure
    if (hasScreenLock) {
      appLock.lockNow()
      widgets.paint()
    }
    settings.untoldLock = hasScreenLock
    schedule.deliver()
  }

  suspend fun tell(): Boolean {
    val hubUrl = settings.hubUrl ?: return true
    val isLocked = settings.untoldLock ?: return true
    val answer = hub.asDevice(hubUrl) { url, deviceId -> reportAppLock(url, deviceId, isLocked) }
    if (answer == HubAnswer.Unreachable) return false
    if (answer is HubAnswer.Refused) {
      logInfo("the hub refused that the app is locked: ${answer.status}")
      if (answer.status == NO_ACCESS) return true
    }
    settings.untoldLock = null
    return true
  }
}
