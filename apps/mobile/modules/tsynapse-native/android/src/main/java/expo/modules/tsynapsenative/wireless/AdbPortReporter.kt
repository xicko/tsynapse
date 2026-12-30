package expo.modules.tsynapsenative.wireless

import expo.modules.tsynapsenative.SwitchState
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
  private val wirelessDebugging: () -> SwitchState?,
  private val opensItself: () -> Boolean,
) {
  suspend fun report(): Boolean = withContext(Dispatchers.IO) {
    val hubUrl = settings.hubUrl ?: return@withContext true
    val open = find()
    val switch = if (open == null) wirelessDebugging() else null
    val needs = switch.takeIf { (it == SwitchState.OFF || it == SwitchState.UNKNOWN) && !opensItself() }
    val answer = hub.asDevice(hubUrl) { url, deviceId ->
      val answer = call.report(url, deviceId, open, needs)
      val isTooNew = needs != null && answer is HubAnswer.Refused && answer.status == NOT_UNDERSTOOD
      if (isTooNew) call.report(url, deviceId, open) else answer
    }
    if (answer is HubAnswer.Refused) logInfo("the hub refused the ADB port: ${answer.status}")
    switch != SwitchState.ON
  }

  private suspend fun find(): OpenAdb? {
    val seen = look()
    if (seen.access == PortAccess.TAILNET) return OpenAdb(seen.number, wirelessDebugging = false)
    return wirelessDebuggingPort()?.let { OpenAdb(it, wirelessDebugging = true) }
  }

  private companion object {
    const val NOT_UNDERSTOOD = 422
  }
}
