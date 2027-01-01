package expo.modules.tsynapsenative.hub

import expo.modules.tsynapsenative.storage.ServiceSettings
import org.json.JSONObject

internal typealias DeviceCall = suspend HubApi.(hubUrl: String, deviceId: String) -> HubAnswer

private const val LARGEST_PAGE = 100

internal class HubLink(
  private val api: HubApi,
  private val settings: ServiceSettings,
  private val wasSentAway: () -> Unit = {},
) {
  suspend fun identify(hubUrl: String): HubAnswer {
    val answer = api.me(hubUrl)
    if (answer is HubAnswer.Refused && answer.isAboutThisDevice && settings.hubUrl == hubUrl) wasSentAway()
    if (answer !is HubAnswer.Accepted) return answer
    val deviceId = answer.deviceId ?: return HubAnswer.Unreachable
    settings.rememberDevice(hubUrl, deviceId, answer.onTailnet)
    return answer
  }

  suspend fun read(
    hubUrl: String,
    path: String,
    query: Map<String, String> = emptyMap(),
    whenMissing: JSONObject? = null,
    whenRefused: JSONObject? = null,
  ): JSONObject? = api.read(hubUrl, listOf(path), query, whenMissing, whenRefused)

  suspend fun soughtComputers(hubUrl: String): JSONObject? {
    val deviceId = settings.deviceId ?: return null
    return api.read(hubUrl, listOf("devices", deviceId, "neighbours"), emptyMap(), whenMissing = JSONObject())
  }

  suspend fun thisDevice(hubUrl: String): JSONObject? {
    if (settings.deviceId == null) identify(hubUrl)
    val deviceId = settings.deviceId ?: return null
    return api.read(hubUrl, listOf("devices", deviceId), emptyMap())
  }

  suspend fun mockLocation(hubUrl: String): JSONObject? {
    if (settings.deviceId == null) identify(hubUrl)
    val known = settings.deviceId ?: return null
    val answer = mockLocationOf(hubUrl, known)
    if (answer == null || answer.length() > 0) return answer
    identify(hubUrl)
    return settings.deviceId?.takeIf { it != known }?.let { mockLocationOf(hubUrl, it) } ?: answer
  }

  private suspend fun mockLocationOf(hubUrl: String, deviceId: String): JSONObject? {
    val none = JSONObject()
    return api.read(hubUrl, listOf("devices", deviceId, "mock-location"), emptyMap(), whenMissing = none, whenForbidden = none)
  }

  suspend fun unreadMessages(hubUrl: String): JSONObject? {
    if (settings.deviceId == null) identify(hubUrl)
    val deviceId = settings.deviceId ?: return null
    return api.read(hubUrl, listOf("devices", deviceId, "unread-messages"), emptyMap(), whenMissing = JSONObject())
  }

  suspend fun withdrawnMessages(hubUrl: String, cursor: String?): JSONObject? {
    val query = mapOf("limit" to LARGEST_PAGE.toString()) + listOfNotNull(cursor?.let { "cursor" to it })
    return api.read(hubUrl, listOf("withdrawn-messages"), query, whenMissing = JSONObject())
  }

  suspend fun reportRun(hubUrl: String, run: JSONObject): JSONObject? {
    if (settings.deviceId == null) identify(hubUrl)
    val deviceId = settings.deviceId ?: return null
    return api.reportRun(hubUrl, deviceId, run)
  }

  suspend fun reportDelivery(hubUrl: String, fileId: String, problem: String?): HubAnswer =
    api.reportDelivery(hubUrl, fileId, problem)

  suspend fun knowsThisDevice(): Boolean {
    val hubUrl = settings.hubUrl ?: return false
    return settings.deviceId != null || identify(hubUrl) is HubAnswer.Accepted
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
}
