package expo.modules.tsynapsenative.hub

import expo.modules.tsynapsenative.storage.ServiceSettings

internal typealias DeviceCall = suspend HubApi.(hubUrl: String, deviceId: String) -> HubAnswer

internal class HubLink(private val api: HubApi, private val settings: ServiceSettings) {
  suspend fun identify(hubUrl: String): HubAnswer {
    val answer = api.me(hubUrl)
    if (answer !is HubAnswer.Accepted) return answer
    val deviceId = answer.deviceId ?: return HubAnswer.Unreachable
    settings.rememberDevice(hubUrl, deviceId, answer.onTailnet)
    return answer
  }

  suspend fun asDevice(hubUrl: String, call: DeviceCall): HubAnswer {
    val known = settings.deviceId ?: return asNewDevice(hubUrl, null, call)
    val answer = api.call(hubUrl, known)
    val refusedAsSomeoneElse = answer is HubAnswer.Refused && answer.status == 403
    return if (refusedAsSomeoneElse) asNewDevice(hubUrl, known, call) else answer
  }

  private suspend fun asNewDevice(hubUrl: String, refusedId: String?, call: DeviceCall): HubAnswer {
    val identity = identify(hubUrl)
    val deviceId = (identity as? HubAnswer.Accepted)?.deviceId ?: return identity
    return if (deviceId == refusedId) HubAnswer.Refused(403) else api.call(hubUrl, deviceId)
  }

  private val HubAnswer.Accepted.deviceId: String?
    get() = body?.optString("deviceId")?.takeIf { it.isNotBlank() }
}
