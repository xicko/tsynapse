package expo.modules.tsynapsenative.bubble

import expo.modules.tsynapsenative.chat.ChatApi
import expo.modules.tsynapsenative.hub.HubReply
import expo.modules.tsynapsenative.storage.ServiceSettings
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Deferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.async
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import java.util.UUID

private const val KEPT_FOR = 30 * 24 * 60 * 60 * 1000L

internal enum class AnswerStep { SENDING, SENT, WAITS_FOR_COMPUTER, REFUSED, UNKNOWN }

internal data class AnswerState(val step: AnswerStep, val detail: String? = null) {
  val isTaken: Boolean
    get() = step == AnswerStep.SENT || step == AnswerStep.WAITS_FOR_COMPUTER
}

internal data class Unsent(val name: String, val place: Place, val text: String, val key: String?) {
  val isLatest: Boolean
    get() = name == place.name || name == (place as? ChatPlace)?.oldName
}

internal class Answers(
  settings: ServiceSettings,
  private val sessions: SessionApi,
  private val chats: ChatApi,
  private val scope: CoroutineScope,
  private val now: () -> Long = System::currentTimeMillis,
) {
  private val store = DraftStore(settings)
  private val inOrder = Dispatchers.IO.limitedParallelism(1)
  private val turn = Mutex()
  private val progress = MutableStateFlow<Map<Place, AnswerState>>(emptyMap())
  private var known: Drafts? = null
  private var saving: Job? = null

  val states: StateFlow<Map<Place, AnswerState>> = progress

  @Synchronized
  fun draft(place: Place): String = find(place)?.text.orEmpty()

  @Synchronized
  fun write(place: Place, text: String) {
    if (find(place)?.text.orEmpty() == text) return
    if (progress.value[place]?.step != AnswerStep.SENDING) progress.update { it - place }
    keep(place.name, if (text.isBlank()) null else Draft(text, null, now()))
  }

  @Synchronized
  fun writeAnother(place: Place, text: String) {
    val earlier = find(place)
    val isLeft = earlier != null && earlier.text != text && progress.value[place]?.step != AnswerStep.SENDING
    if (isLeft) keep("${place.name}/${earlier.at}", earlier)
    write(place, text)
  }

  @Synchronized
  fun unsentInShade(): List<Unsent> = drafts().byPlace
    .mapNotNull { (name, draft) -> placeInShade(name)?.let { Unsent(name, it, draft.text, draft.key) } }
    .filterNot { isSending(it.name) }

  @Synchronized
  fun take(name: String, text: String): Boolean {
    if (isSending(name) || drafts().byPlace[name]?.text != text) return false
    progress.update { known -> known.filterKeys { it.name != name } }
    keep(name, null)
    return true
  }

  fun send(place: Place): Deferred<AnswerState>? {
    val draft = beginSending(place) ?: return null
    return scope.async(Dispatchers.IO) {
      turn.withLock {
        saved()
        deliver(place, draft).also { saved() }
      }
    }
  }

  suspend fun saved() {
    synchronized(this) { saving }?.join()
  }

  fun forgetOutcome(place: Place) = progress.update { known ->
    if (known[place]?.isTaken == true) known - place else known
  }

  @Synchronized
  fun forget(sessionId: String) {
    progress.update { it - setOf(AnswerPlace(sessionId), AnswerPlace(sessionId, isInShade = true)) }
    val names = drafts().byPlace.keys.filter { it == sessionId || it.startsWith("$sessionId/") }
    names.forEach { keep(it, null) }
  }

  @Synchronized
  fun hubChanged() {
    known = null
  }

  @Synchronized
  private fun beginSending(place: Place): Draft? {
    if (progress.value[place]?.step == AnswerStep.SENDING) return null
    val draft = find(place) ?: return null
    val keyed = if (draft.key == null) draft.copy(key = UUID.randomUUID().toString()) else draft
    keep(place.name, keyed)
    progress.update { it + (place to AnswerState(AnswerStep.SENDING)) }
    return keyed
  }

  private suspend fun deliver(place: Place, draft: Draft): AnswerState {
    var state = AnswerState(AnswerStep.UNKNOWN)
    try {
      state = hand(place, draft.text.trim(), draft.key.orEmpty())
    } finally {
      ended(place, draft, state)
    }
    return state
  }

  private suspend fun hand(place: Place, text: String, key: String): AnswerState = when (place) {
    is AnswerPlace -> sessions.answer(place.sessionId, text, key)
      .toState { isQueued -> if (isQueued) AnswerStep.WAITS_FOR_COMPUTER else AnswerStep.SENT }

    is ChatPlace -> chats.write(place.message.chatWith, text, key).toState { AnswerStep.SENT }
  }

  @Synchronized
  private fun ended(place: Place, sent: Draft, state: AnswerState) {
    if (state.isTaken && find(place)?.key == sent.key) keep(place.name, null)
    progress.update { it + (place to state) }
  }

  private fun isSending(name: String) =
    progress.value.any { (place, state) -> place.name == name && state.step == AnswerStep.SENDING }

  private fun find(place: Place): Draft? {
    if (place is ChatPlace) rename(place.oldName, place.name)
    return drafts().byPlace[place.name]
  }

  private fun rename(oldName: String, name: String) {
    val kept = drafts().byPlace
    val draft = kept[oldName] ?: return
    if (name in kept) return
    keep(oldName, null)
    keep(name, draft)
  }

  private fun drafts(): Drafts {
    val drafts = known ?: store.read()
    return drafts.copy(byPlace = drafts.byPlace.filterValues { now() - it.at < KEPT_FOR }).also { known = it }
  }

  private fun keep(name: String, draft: Draft?) {
    val before = drafts()
    if (before.byPlace[name] == draft) return
    val others = before.byPlace - name
    val drafts = before.copy(byPlace = if (draft == null) others else others + (name to draft))
    known = drafts
    saving = scope.launch(inOrder) { store.write(drafts) }
  }
}

private fun <T> HubReply<T>.toState(whenTaken: (T) -> AnswerStep): AnswerState = when (this) {
  is HubReply.Given -> AnswerState(whenTaken(value))
  is HubReply.Refused -> AnswerState(AnswerStep.REFUSED, detail)
  HubReply.Away -> AnswerState(AnswerStep.UNKNOWN)
}
