package expo.modules.tsynapsenative.inuse

import expo.modules.tsynapsenative.hub.HubAnswer
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.logInfo
import expo.modules.tsynapsenative.storage.ServiceSettings
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.NonCancellable
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext

private const val USE_HOLDS_SECONDS = 600

private const val LONGER_THAN_A_GLANCE = 3_000L
private const val UNTIL_SAID_AGAIN = (USE_HOLDS_SECONDS - 60) * 1_000L
private const val UNTIL_TRIED_AGAIN = 60_000L

internal suspend fun HubLink.tellUse(hubUrl: String, inUse: Boolean): HubAnswer =
  asDevice(hubUrl) { url, deviceId -> reportUse(url, deviceId, inUse, USE_HOLDS_SECONDS) }

internal class UseReporter(
  private val settings: ServiceSettings,
  private val screen: PhoneScreen,
  private val scope: CoroutineScope,
  private val isAlwaysAwake: () -> Boolean,
  private val send: suspend (hubUrl: String, inUse: Boolean) -> HubAnswer,
) {
  private val turn = Mutex()
  private var telling: Job? = null
  private var toldTo: String? = null
  private var listened = false
  private var isInFront = false

  fun switch(on: Boolean) {
    settings.tellsUse = on
    look()
  }

  @Synchronized
  fun appIsInFront(inFront: Boolean) {
    isInFront = inFront
    look()
  }

  @Synchronized
  fun look(): Job {
    val listens = settings.hubUrl != null && settings.tellsUse && (isInFront || isAlwaysAwake())
    if (listens) screen.follow(::look) else screen.leave()
    val current = telling
    if (current?.isActive == true && listens && listened && screen.isInUse) return current
    listened = listens
    current?.cancel()
    return scope.launch { if (listens) tellWhileUsed() else tell(inUse = false) }.also { telling = it }
  }

  private suspend fun tellWhileUsed() {
    if (screen.isOn) delay(LONGER_THAN_A_GLANCE)
    while (screen.isInUse) {
      when (tell(inUse = true)) {
        is HubAnswer.Accepted -> delay(UNTIL_SAID_AGAIN)
        is HubAnswer.Refused -> return
        HubAnswer.Unreachable, null -> delay(UNTIL_TRIED_AGAIN)
      }
    }
    tell(inUse = false)
  }

  private suspend fun tell(inUse: Boolean): HubAnswer? = turn.withLock {
    withContext(NonCancellable) {
      val hubUrl = settings.hubUrl
      if (hubUrl == null || (!inUse && toldTo != hubUrl)) return@withContext null
      toldTo = hubUrl
      val answer = send(hubUrl, inUse)
      if (answer is HubAnswer.Refused) logInfo("the hub refused whether the phone is in use: ${answer.status}")
      if (answer is HubAnswer.Refused || (!inUse && answer is HubAnswer.Accepted)) toldTo = null
      answer
    }
  }
}
