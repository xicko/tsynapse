package expo.modules.tsynapsenative.device

import expo.modules.tsynapsenative.hub.HubAnswer
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.logInfo
import expo.modules.tsynapsenative.storage.ServiceSettings
import java.util.concurrent.TimeUnit

internal class FactsReporter(
  private val settings: ServiceSettings,
  private val hub: HubLink,
  private val now: () -> Long = System::currentTimeMillis,
  private val read: () -> PhoneFacts,
) {
  suspend fun report(): Boolean {
    val hubUrl = settings.hubUrl ?: return true
    val facts = read().toJson()
    if (settings.hasSentFacts(facts, now() - atLeastEvery, now())) return true
    val answer = hub.asDevice(hubUrl) { url, deviceId -> reportFacts(url, deviceId, facts) }
    if (answer == HubAnswer.Unreachable) return false
    if (answer is HubAnswer.Refused) logInfo("the hub refused what this device is: ${answer.status}")
    settings.rememberFacts(hubUrl, facts, now())
    return true
  }

  private companion object {
    val atLeastEvery = TimeUnit.DAYS.toMillis(1)
  }
}
