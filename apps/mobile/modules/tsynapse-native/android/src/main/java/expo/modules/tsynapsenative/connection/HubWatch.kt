package expo.modules.tsynapsenative.connection

import expo.modules.tsynapsenative.hub.HubAnswer
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.storage.Connection
import expo.modules.tsynapsenative.storage.ServiceSettings
import kotlinx.coroutines.delay
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock

private val reconnectPauses = listOf(3_000L, 7_000L)

internal class HubWatch(
  private val settings: ServiceSettings,
  private val hub: HubLink,
  private val reconnect: () -> Unit,
  private val announce: (Connection) -> Unit,
) {
  private val turn = Mutex()

  suspend fun check(): Connection? = turn.withLock {
    val hubUrl = settings.hubUrl
    if (hubUrl == null || !settings.connectionServiceEnabled) null else check(hubUrl)
  }

  private suspend fun check(hubUrl: String): Connection? {
    var found = look(hubUrl)
    for (pause in reconnectPauses) {
      if (found != Connection.LOST) break
      reconnect()
      delay(pause)
      found = look(hubUrl)
    }
    if (settings.hubUrl != hubUrl || !settings.connectionServiceEnabled) return null
    if (found != settings.connection) {
      settings.connection = found
      if (found == Connection.OK || settings.connectionNoticesEnabled) announce(found)
    }
    return found
  }

  private suspend fun look(hubUrl: String): Connection = when (val answer = hub.identify(hubUrl)) {
    is HubAnswer.Accepted -> Connection.OK
    is HubAnswer.Refused -> if (answer.status in setOf(401, 403)) Connection.REFUSED else Connection.OK
    HubAnswer.Unreachable -> Connection.LOST
  }
}
