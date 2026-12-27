package expo.modules.tsynapsenative.push

import expo.modules.tsynapsenative.hub.HubAnswer
import expo.modules.tsynapsenative.hub.HubApi
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.logInfo
import expo.modules.tsynapsenative.storage.ServiceSettings
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import java.io.IOException
import java.security.MessageDigest

private const val DATA = "data"
private const val WITH_WORK = "+work"
private const val WITH_SEAL = "+seal"
private const val NOT_UNDERSTOOD = 422
private const val SAY_AGAIN_AFTER = 24 * 60 * 60 * 1000L

internal class PushRegistration(
  private val settings: ServiceSettings,
  private val hub: HubLink,
  private val tokens: PushTokens,
  private val seal: PushSeal,
  private val showsWork: () -> Boolean = { false },
  private val now: () -> Long = System::currentTimeMillis,
) {
  private val turn = Mutex()

  val isSetUp: Boolean
    get() = tokens.isSetUp

  val isDue: Boolean
    get() = tokens.isSetUp && settings.hubUrl != null && !settings.hasSentAPushToken

  suspend fun register(): Boolean = turn.withLock {
    val hubUrl = settings.hubUrl
    if (hubUrl == null || !tokens.isSetUp) return@withLock true
    try {
      val token = freshToken()
      settings.hubUrl == hubUrl && send(hubUrl, token)
    } catch (failure: IOException) {
      logFailure("registering for push messages", failure)
      false
    }
  }

  private suspend fun freshToken(): String {
    if (settings.pushTokenIsOutdated) {
      tokens.replace()
      settings.pushTokenWasRenewed()
    }
    return tokens.current()
  }

  private suspend fun send(hubUrl: String, token: String): Boolean {
    val showsWork = showsWork()
    val fingerprint = fingerprint(token) + WITH_SEAL + if (showsWork) WITH_WORK else ""
    val answer = hub.asDevice(hubUrl) { url, deviceId ->
      if (settings.hasSentPushToken(url, deviceId, fingerprint, during = now() - SAY_AGAIN_AFTER..now())) {
        HubAnswer.Accepted(null, onTailnet = false)
      } else {
        val saved = saveDrawing(url, deviceId, token, showsWork)
        if (saved is HubAnswer.Accepted) settings.rememberPushToken(url, deviceId, fingerprint, sentAt = now())
        if (saved.isNotUnderstood) savePushToken(url, deviceId, token) else saved
      }
    }
    if (answer is HubAnswer.Refused) logInfo("the hub refused the push token: ${answer.status}")
    return answer is HubAnswer.Accepted || (answer is HubAnswer.Refused && answer.isFinal)
  }

  private suspend fun HubApi.saveDrawing(url: String, deviceId: String, token: String, showsWork: Boolean): HubAnswer {
    val key = seal.keyToAgreeOn()
    val sealed = savePushToken(url, deviceId, token, accepts = DATA, showsWork = showsWork, sealKey = key)
    if (sealed is HubAnswer.Accepted) settings.agreeOnPushSeal(url, key)
    if (!sealed.isNotUnderstood) return sealed
    settings.forgetPushSeal(url)
    val saved = savePushToken(url, deviceId, token, accepts = DATA, showsWork = showsWork)
    return if (showsWork && saved.isNotUnderstood) savePushToken(url, deviceId, token, accepts = DATA) else saved
  }

  private val HubAnswer.isNotUnderstood: Boolean
    get() = this is HubAnswer.Refused && status == NOT_UNDERSTOOD

  private fun fingerprint(token: String): String =
    MessageDigest.getInstance("SHA-256").digest(token.toByteArray()).joinToString("") { "%02x".format(it) }
}
