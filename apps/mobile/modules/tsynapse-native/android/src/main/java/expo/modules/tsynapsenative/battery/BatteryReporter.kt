package expo.modules.tsynapsenative.battery

import expo.modules.tsynapsenative.hub.HubAnswer
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.logInfo
import expo.modules.tsynapsenative.storage.ServiceSettings

internal class BatteryReporter(
  private val settings: ServiceSettings,
  private val hub: HubLink,
  private val measure: () -> Battery?,
) {
  suspend fun report(): Boolean {
    val hubUrl = settings.hubUrl ?: return true
    val battery = measure() ?: return true
    val answer = hub.asDevice(hubUrl) { url, deviceId ->
      val answer = reportBattery(url, deviceId, battery)
      val isTooNew = battery.holding && answer is HubAnswer.Refused && answer.status == NOT_UNDERSTOOD
      if (isTooNew) reportBattery(url, deviceId, battery.copy(holding = false)) else answer
    }
    if (answer is HubAnswer.Refused) logInfo("the hub refused the battery: ${answer.status}")
    return answer != HubAnswer.Unreachable
  }

  private companion object {
    const val NOT_UNDERSTOOD = 422
  }
}
