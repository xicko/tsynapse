package expo.modules.tsynapsenative.wireless

import expo.modules.tsynapsenative.hub.HubAnswer
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.logInfo
import expo.modules.tsynapsenative.storage.ServiceSettings
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

internal class AdbPortReporter(
  private val settings: ServiceSettings,
  private val hub: HubLink,
  private val call: AdbPortCall,
  private val look: () -> SeenPort,
  private val wirelessDebuggingPort: suspend () -> Int?,
) {
  suspend fun report() = withContext(Dispatchers.IO) {
    val hubUrl = settings.hubUrl ?: return@withContext
    val open = find()
    val answer = hub.asDevice(hubUrl) { url, deviceId -> call.report(url, deviceId, open) }
    if (answer is HubAnswer.Refused) logInfo("the hub refused the ADB port: ${answer.status}")
  }

  private suspend fun find(): OpenAdb? {
    val seen = look()
    if (seen.access == PortAccess.TAILNET) return OpenAdb(seen.number, wirelessDebugging = false)
    return wirelessDebuggingPort()?.let { OpenAdb(it, wirelessDebugging = true) }
  }
}
