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
    val answer = hub.asDevice(hubUrl) { url, deviceId -> reportBattery(url, deviceId, battery) }
    if (answer is HubAnswer.Refused) logInfo("the hub refused the battery: ${answer.status}")
    return answer != HubAnswer.Unreachable
  }
}
