package expo.modules.tsynapsenative.bubble

import expo.modules.tsynapsenative.hub.HubReply

private const val MOST_LINES = 12
private const val FEW_LINES = 3
private const val MOST_NEW = 200
private val spans = listOf(50, 200, 500)

internal sealed interface SessionReading {
  data class Found(
    val session: SessionNow,
    val lines: List<SessionLine>,
    val requests: List<PendingRequest>,
  ) : SessionReading

  data class Gone(val isArchived: Boolean) : SessionReading

  data class Refused(val detail: String?) : SessionReading

  data object Away : SessionReading
}

internal class SessionReader(private val api: SessionApi, private val sessionId: String) {
  private var readThrough: Long? = null
  private var lines = emptyList<SessionLine>()
  private var toldSeen = 0L

  suspend fun read(): SessionReading {
    val session = when (val reply = api.session(sessionId)) {
      is HubReply.Given -> reply.value
      is HubReply.Refused -> return if (reply.isMissing) SessionReading.Gone(false) else SessionReading.Refused(reply.detail)
      HubReply.Away -> return SessionReading.Away
    }
    if (session.isArchived) return SessionReading.Gone(true)
    if (!follow(session)) return SessionReading.Away
    val requests = if (session.state == WAITING) api.requests(sessionId) else HubReply.Given(emptyList())
    return if (requests is HubReply.Given) SessionReading.Found(session, lines, requests.value) else SessionReading.Away
  }

  suspend fun tellSeen(session: SessionNow) {
    if (session.lastSequence <= maxOf(session.seenThrough, toldSeen)) return
    if (api.saw(sessionId, session.lastSequence) is HubReply.Given) toldSeen = session.lastSequence
  }

  private suspend fun follow(session: SessionNow): Boolean {
    val known = readThrough
    if (known == session.lastSequence) return true
    val isNear = known != null && session.lastSequence - known in 1..MOST_NEW
    val found = if (known != null && isNear) more(known) else newest(session)
    lines = (found ?: return false).takeLast(MOST_LINES)
    readThrough = maxOf(session.lastSequence, lines.lastOrNull()?.sequence ?: 0)
    return true
  }

  private suspend fun more(after: Long): List<SessionLine>? {
    val reply = api.lines(sessionId, after, MOST_NEW) as? HubReply.Given ?: return null
    return lines + reply.value
  }

  private suspend fun newest(session: SessionNow): List<SessionLine>? {
    var found = emptyList<SessionLine>()
    for (span in spans) {
      val after = maxOf(session.removedThrough, session.lastSequence - span, 0)
      val reply = api.lines(sessionId, after, span) as? HubReply.Given ?: return null
      found = reply.value
      if (found.size >= FEW_LINES || after == maxOf(session.removedThrough, 0)) break
    }
    return found
  }

  companion object {
    const val WAITING = "waiting"
    private val busy = setOf("starting", "working", WAITING)

    fun isBusy(session: SessionNow): Boolean = session.state in busy
  }
}
