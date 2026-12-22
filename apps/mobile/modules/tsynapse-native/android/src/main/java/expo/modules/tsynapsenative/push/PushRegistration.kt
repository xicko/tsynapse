package expo.modules.tsynapsenative.push

import expo.modules.tsynapsenative.hub.HubAnswer
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.logInfo
import expo.modules.tsynapsenative.storage.ServiceSettings
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import java.io.IOException
import java.security.MessageDigest

internal class PushRegistration(
  private val settings: ServiceSettings,
  private val hub: HubLink,
  private val tokens: PushTokens,
) {
  private val turn = Mutex()

  val isSetUp: Boolean
    get() = tokens.isSetUp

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
    val fingerprint = fingerprint(token)
    val answer = hub.asDevice(hubUrl) { url, deviceId ->
      if (settings.hasSentPushToken(url, deviceId, fingerprint)) {
        HubAnswer.Accepted(null, onTailnet = false)
      } else {
        savePushToken(url, deviceId, token).also {
          if (it is HubAnswer.Accepted) settings.rememberPushToken(url, deviceId, fingerprint)
        }
      }
    }
    if (answer is HubAnswer.Refused) logInfo("the hub refused the push token: ${answer.status}")
    return answer is HubAnswer.Accepted || (answer is HubAnswer.Refused && answer.isFinal)
  }

  private fun fingerprint(token: String): String =
    MessageDigest.getInstance("SHA-256").digest(token.toByteArray()).joinToString("") { "%02x".format(it) }
}
