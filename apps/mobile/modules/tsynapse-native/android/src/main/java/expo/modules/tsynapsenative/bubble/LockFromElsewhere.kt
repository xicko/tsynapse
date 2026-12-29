package expo.modules.tsynapsenative.bubble

import android.app.KeyguardManager
import android.content.Context
import expo.modules.tsynapsenative.hub.HubAnswer
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.logInfo
import expo.modules.tsynapsenative.mirror.unknownRoute
import expo.modules.tsynapsenative.schedule.WorkSchedule
import expo.modules.tsynapsenative.storage.ServiceSettings
import expo.modules.tsynapsenative.widgets.Widgets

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
    if (answer is HubAnswer.Refused) logInfo("the hub refused that the app is locked: ${answer.status}")
    return when {
      answer is HubAnswer.Refused && answer.isAboutThisDevice -> true

      answer is HubAnswer.Accepted || (answer is HubAnswer.Refused && (answer.isFinal || answer.status in unknownRoute)) -> {
        settings.untoldLock = null
        true
      }

      else -> false
    }
  }
}
