package expo.modules.tsynapsenative.device

import expo.modules.tsynapsenative.hub.HubAnswer
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.logInfo
import expo.modules.tsynapsenative.storage.ServiceSettings

internal class PhoneStateReporter(
  private val settings: ServiceSettings,
  private val hub: HubLink,
  private val read: () -> PhoneState?,
) {
  suspend fun report(): Boolean {
    val hubUrl = settings.hubUrl ?: return true
    val state = read() ?: return true
    val answer = hub.asDevice(hubUrl) { url, deviceId -> reportPhoneState(url, deviceId, state.toJson()) }
    if (answer is HubAnswer.Refused) logInfo("the hub refused the state of the phone: ${answer.status}")
    return answer != HubAnswer.Unreachable
  }
}
