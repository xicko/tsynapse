package expo.modules.tsynapsenative.bubble

import android.content.Context
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.hub.HubReply
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.push.PushedMessage
import expo.modules.tsynapsenative.push.ReadMessage
import expo.modules.tsynapsenative.push.RecentWithdrawals
import expo.modules.tsynapsenative.push.Withdrawal
import expo.modules.tsynapsenative.push.asRead
import expo.modules.tsynapsenative.storage.ServiceSettings
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Deferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.async
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withTimeoutOrNull

private const val MOST_UNREAD = 5
private const val LONGEST_TITLE = 200
private const val LOOK_AGAIN_AFTER = 10 * 60 * 1000L
private const val UNTIL_IN_FRONT = 500L
private const val PATIENCE = 2_000L
private const val PAUSE = 100L
private const val READING_TIME = 2_500L

internal enum class BubbleOutcome(val value: String) {
  OPENED("opened"),
  BUBBLES_OFF("bubbles-off"),
  MESSAGES_OFF("messages-off"),
  NOT_SHOWN("not-shown"),
}

internal class Bubbles(
  private val context: Context,
  settings: ServiceSettings,
  private val api: SessionApi,
  private val answers: Answers,
  private val scope: CoroutineScope,
  private val tellRead: (ReadMessage) -> Unit,
  private val forgetMessages: (sessionId: String) -> Unit,
  private val settleLater: (Long) -> Unit,
  private val allowWithRoot: suspend () -> Unit,
  private val now: () -> Long = System::currentTimeMillis,
) {
  private class OpenPage(val sessionId: String, val refresh: () -> Unit)

  private val store = BubbleStore(settings)
  private val shortcuts = SessionShortcuts(context)
  private val notice = BubbleNotice(context)
  private val permission = BubblePermission(context)
  private var refused: BubbledSession? = null
  private var waitsForSettings = false
  private var lookedAt = 0L

  @Volatile
  private var page: OpenPage? = null

  val isSupported: Boolean
    get() = permission.isSupported

  suspend fun open(sessionId: String, title: String): BubbleOutcome {
    val session = BubbledSession(sessionId, nameOf(title), now())
    if (permission.of(sessionId) == BubbleAccess.OFF) allowWithRoot()
    val access = permission.of(sessionId)
    if (!access.isAllowed) {
      refused = session
      return if (access == BubbleAccess.MESSAGES_OFF) BubbleOutcome.MESSAGES_OFF else BubbleOutcome.BUBBLES_OFF
    }
    keep(session)
    notice.show(session, emptyList(), channelWhenRead(access), Entrance.OPEN)
    if (hasAppeared(sessionId)) return BubbleOutcome.OPENED
    remove(sessionId)
    return BubbleOutcome.NOT_SHOWN
  }

  fun waitForSettings() {
    waitsForSettings = true
  }

  fun appCameToFront() {
    val wanted = refused.takeIf { waitsForSettings }
    waitsForSettings = false
    refused = null
    scope.launch(Dispatchers.IO) {
      if (wanted != null && permission.of(wanted.id).isAllowed) {
        delay(UNTIL_IN_FRONT)
        open(wanted.id, wanted.title)
      }
      if (now() - lookedAt >= LOOK_AGAIN_AFTER) {
        lookedAt = now()
        store.sessions.forEach { look(it.id) }
      }
    }
  }

  fun titleOf(sessionId: String): String? = store.find(sessionId)?.title

  fun deny(requestId: String): Deferred<HubReply<Unit>> = scope.async(Dispatchers.IO) { api.deny(requestId) }

  fun isOnPage(message: PushedMessage): Boolean {
    val open = page?.takeIf { it.sessionId == message.data["sessionId"] } ?: return false
    open.refresh()
    return true
  }

  @Synchronized
  fun show(message: PushedMessage): Boolean {
    val known = message.data["sessionId"]?.let(store::find) ?: return false
    if (RecentWithdrawals.covers(message)) return false
    val access = permission.of(known.id)
    if (!access.isAllowed) return false
    val session = renamed(known, message.title)
    val before = notice.find(session.id)?.unread.orEmpty()
    val isRepeated = message.id != null && before.any { it.id == message.id }
    val unread = before.filterNot { it.key == message.key || it.isOver(now()) } + unreadOf(message, now())
    val isOnItsChannel = access == BubbleAccess.EVERYWHERE || message.channel == Channels.AGENTS
    notice.show(
      session,
      unread.takeLast(MOST_UNREAD),
      if (isOnItsChannel) message.channel else Channels.AGENTS,
      if (isOnItsChannel && !isRepeated) Entrance.RING else Entrance.QUIET,
    )
    planToSettle(unread)
    return isOnItsChannel || message.channel == Channels.QUIET
  }

  @Synchronized
  fun showAgain(messages: List<PushedMessage>): List<PushedMessage> = messages
    .groupBy { it.data["sessionId"]?.let(store::find) }
    .flatMap { (session, ofSession) -> if (session == null) ofSession else showAgain(session, ofSession) }

  private fun showAgain(session: BubbledSession, messages: List<PushedMessage>): List<PushedMessage> {
    val access = permission.of(session.id)
    if (!access.isAllowed) return messages
    val before = notice.find(session.id)?.unread.orEmpty()
    val missing = messages.filterNot { message -> RecentWithdrawals.covers(message) || before.any { it.key == message.key } }
    if (missing.isNotEmpty()) {
      val unread = (missing.map { unreadOf(it, now()) } + before).takeLast(MOST_UNREAD)
      val channel = if (access == BubbleAccess.EVERYWHERE) missing.last().channel else Channels.AGENTS
      notice.show(session, unread, channel, Entrance.SILENT)
      planToSettle(unread)
    }
    return messages.filterNot { access == BubbleAccess.EVERYWHERE || it.channel in setOf(Channels.AGENTS, Channels.QUIET) }
  }

  fun takeBack(withdrawal: Withdrawal) {
    drop { it.key in withdrawal.keys && withdrawal.covers(it.sentAt) }
    val touched = store.sessions.filter { shortcutIdOf(it.id) in withdrawal.keys }
    if (touched.isNotEmpty()) scope.launch(Dispatchers.IO) { touched.forEach { look(it.id) } }
  }

  fun wasRead(message: ReadMessage) = drop { it.key == message.key }

  fun settle() {
    drop { it.isOver(now()) }
    planToSettle(notice.shown.flatMap { it.unread })
  }

  fun opened(sessionId: String, refresh: () -> Unit) {
    page = OpenPage(sessionId, refresh)
    scope.launch(Dispatchers.IO) { markRead(sessionId) }
  }

  @Synchronized
  fun left(sessionId: String) {
    if (page?.sessionId == sessionId) page = null
  }

  @Synchronized
  fun hasTitle(sessionId: String, title: String) {
    val known = store.find(sessionId)
    if (known != null) {
      renamed(known, title)
      return
    }
    val session = BubbledSession(sessionId, nameOf(title), now())
    keep(session)
    showRead(session)
  }

  @Synchronized
  fun closed(sessionId: String) {
    store.remove(sessionId)
    shortcuts.remove(sessionId)
    if (notice.find(sessionId)?.unread.isNullOrEmpty()) notice.hide(sessionId)
  }

  @Synchronized
  fun remove(sessionId: String, withDraft: Boolean = false) {
    if (withDraft) answers.forget(sessionId)
    forgetMessages(sessionId)
    store.remove(sessionId)
    shortcuts.remove(sessionId)
    notice.hide(sessionId)
  }

  fun removeSoon(sessionId: String, withDraft: Boolean) {
    scope.launch(Dispatchers.IO) {
      delay(READING_TIME)
      remove(sessionId, withDraft)
    }
  }

  @Synchronized
  fun clear() {
    notice.shown.forEach { notice.hide(it.sessionId) }
    shortcuts.sessionIds.forEach(shortcuts::remove)
  }

  @Synchronized
  private fun markRead(sessionId: String) {
    val session = store.find(sessionId)?.copy(usedAt = now()) ?: return
    store.put(session)
    forgetMessages(sessionId)
    val shown = notice.find(sessionId) ?: return
    shown.unread.mapNotNull { it.asMessage(session, shown.channel).asRead() }.forEach(tellRead)
    if (shown.unread.isNotEmpty()) showRead(session)
  }

  private fun drop(isGone: (Unread) -> Boolean) = synchronized(this) {
    for (shown in notice.shown) {
      val left = shown.unread.filterNot(isGone)
      if (left.size == shown.unread.size) continue
      val session = store.find(shown.sessionId)
      when {
        session == null && left.isEmpty() -> notice.hide(shown.sessionId)
        session == null -> Unit
        left.isEmpty() -> showRead(session)
        else -> notice.show(session, left, shown.channel, Entrance.QUIET)
      }
    }
  }

  private fun showRead(session: BubbledSession) =
    notice.show(session, emptyList(), channelWhenRead(permission.of(session.id)), Entrance.QUIET)

  private fun channelWhenRead(access: BubbleAccess): String =
    if (access == BubbleAccess.EVERYWHERE) Channels.QUIET else Channels.AGENTS

  @Synchronized
  private fun keep(session: BubbledSession) {
    store.put(session).forEach { oldest -> closed(oldest.id) }
    shortcuts.show(session)
  }

  private fun renamed(known: BubbledSession, title: String?): BubbledSession {
    val renamed = known.copy(title = nameOf(title.orEmpty()))
    if (title.isNullOrBlank() || renamed == known) return known
    store.put(renamed)
    shortcuts.show(renamed)
    return renamed
  }

  private fun nameOf(title: String): String =
    title.trim().take(LONGEST_TITLE).ifBlank { context.getString(R.string.tsynapse_bubble_session) }

  private suspend fun look(sessionId: String) {
    when (val reply = api.session(sessionId)) {
      is HubReply.Given -> if (reply.value.isArchived) remove(sessionId)
      is HubReply.Refused -> if (reply.isMissing) remove(sessionId, withDraft = true)
      HubReply.Away -> Unit
    }
  }

  private fun planToSettle(unread: List<Unread>) {
    val next = unread.mapNotNull { it.endsAt }.filter { it > now() }.minOrNull() ?: return
    settleLater(next - now())
  }

  private suspend fun hasAppeared(sessionId: String): Boolean = withTimeoutOrNull(PATIENCE) {
    while (notice.find(sessionId)?.isBubble != true) delay(PAUSE)
    true
  } ?: false
}
