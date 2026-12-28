package expo.modules.tsynapsenative.connection

import expo.modules.tsynapsenative.hub.HubAnswer
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.storage.Connection
import expo.modules.tsynapsenative.storage.ServiceSettings
import kotlinx.coroutines.delay
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock

internal interface Notice {
  fun mayShow(connection: Connection): Boolean

  fun show(connection: Connection)
}

private val reconnectPauses = listOf(3_000L, 7_000L)
private val rescuePauses = listOf(5_000L, 10_000L, 15_000L)
private val outages = setOf(Connection.LOST, Connection.AWAY)

internal class HubWatch(
  private val settings: ServiceSettings,
  private val hub: HubLink,
  private val reconnect: () -> Unit,
  private val notice: Notice,
  private val rescue: Rescue,
) {
  private val turn = Mutex()

  private val isWanted: Boolean
    get() = settings.connectionServiceEnabled || settings.announcedConnection == Connection.AWAY

  suspend fun check(isEarly: Boolean = false): Connection? = turn.withLock {
    val hubUrl = settings.hubUrl
    if (hubUrl == null || !isWanted) return@withLock null
    val found = find(hubUrl)
    if (settings.hubUrl != hubUrl || !isWanted) return@withLock null
    if (!isEarly || found != Connection.LOST) announce(found)
    found
  }

  suspend fun checkWhatAnotherSaw() = turn.withLock {
    val hubUrl = settings.hubUrl ?: return@withLock
    val isAway = find(hubUrl) == Connection.LOST && settings.hubUrl == hubUrl
    if (isAway && mayTell(Connection.AWAY)) tell(Connection.AWAY)
  }

  fun endsAnOutage(): Boolean {
    val wasOne = settings.announcedConnection in outages
    forget()
    return wasOne
  }

  fun forget() = tell(Connection.OK)

  private suspend fun find(hubUrl: String): Connection {
    var found = look(hubUrl)
    if (found == Connection.LOST) found = lookAgain(hubUrl, reconnectPauses, reconnect)
    if (found == Connection.LOST && rescue.start()) {
      found = lookAgain(hubUrl, rescuePauses)
      if (found != Connection.LOST) rescue.helped()
    }
    if (found == Connection.OK) rescue.hubAnswered(hubUrl)
    return found
  }

  private suspend fun lookAgain(hubUrl: String, pauses: List<Long>, before: () -> Unit = {}): Connection {
    for (pause in pauses) {
      before()
      delay(pause)
      val found = look(hubUrl)
      if (found != Connection.LOST) return found
    }
    return Connection.LOST
  }

  private fun announce(found: Connection) {
    val announced = settings.announcedConnection
    val state = if (found == Connection.LOST && announced == Connection.AWAY) announced else found
    val news = if (mayTell(state)) state else Connection.OK
    if (news != announced) tell(news)
  }

  private fun mayTell(connection: Connection) = settings.connectionNoticesEnabled && notice.mayShow(connection)

  private fun tell(connection: Connection) {
    notice.show(connection)
    settings.announcedConnection = connection
  }

  private suspend fun look(hubUrl: String): Connection = when (val answer = hub.identify(hubUrl)) {
    is HubAnswer.Accepted -> Connection.OK
    is HubAnswer.Refused -> if (answer.isAboutThisDevice) Connection.REFUSED else Connection.OK
    HubAnswer.Unreachable -> Connection.LOST
  }
}
