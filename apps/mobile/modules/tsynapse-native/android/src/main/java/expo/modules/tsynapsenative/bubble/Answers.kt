package expo.modules.tsynapsenative.bubble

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
private const val IN_SHADE = "/shade"

internal enum class AnswerStep { SENDING, SENT, WAITS_FOR_COMPUTER, REFUSED, UNKNOWN }

internal data class AnswerState(val step: AnswerStep, val detail: String? = null) {
  val isTaken: Boolean
    get() = step == AnswerStep.SENT || step == AnswerStep.WAITS_FOR_COMPUTER
}

internal data class AnswerPlace(val sessionId: String, val isInShade: Boolean = false) {
  val name: String
    get() = if (isInShade) sessionId + IN_SHADE else sessionId
}

internal class Answers(
  settings: ServiceSettings,
  private val api: SessionApi,
  private val scope: CoroutineScope,
  private val now: () -> Long = System::currentTimeMillis,
) {
  private val store = DraftStore(settings)
  private val inOrder = Dispatchers.IO.limitedParallelism(1)
  private val turn = Mutex()
  private val progress = MutableStateFlow<Map<AnswerPlace, AnswerState>>(emptyMap())
  private var known: Drafts? = null
  private var saving: Job? = null

  val states: StateFlow<Map<AnswerPlace, AnswerState>> = progress

  @Synchronized
  fun draft(place: AnswerPlace): String = find(place)?.text.orEmpty()

  @Synchronized
  fun write(place: AnswerPlace, text: String) {
    if (find(place)?.text.orEmpty() == text) return
    if (progress.value[place]?.step != AnswerStep.SENDING) progress.update { it - place }
    keep(place, if (text.isBlank()) null else Draft(text, null, now()))
  }

  fun send(place: AnswerPlace): Deferred<AnswerState>? {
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

  fun forgetOutcome(place: AnswerPlace) = progress.update { known ->
    if (known[place]?.isTaken == true) known - place else known
  }

  @Synchronized
  fun forget(sessionId: String) {
    val places = listOf(AnswerPlace(sessionId), AnswerPlace(sessionId, isInShade = true))
    progress.update { it - places.toSet() }
    places.forEach { keep(it, null) }
  }

  @Synchronized
  fun hubChanged() {
    known = null
  }

  @Synchronized
  private fun beginSending(place: AnswerPlace): Draft? {
    if (progress.value[place]?.step == AnswerStep.SENDING) return null
    val draft = find(place) ?: return null
    val keyed = if (draft.key == null) draft.copy(key = UUID.randomUUID().toString()) else draft
    keep(place, keyed)
    progress.update { it + (place to AnswerState(AnswerStep.SENDING)) }
    return keyed
  }

  private suspend fun deliver(place: AnswerPlace, draft: Draft): AnswerState {
    var state = AnswerState(AnswerStep.UNKNOWN)
    try {
      state = when (val reply = api.answer(place.sessionId, draft.text.trim(), draft.key.orEmpty())) {
        is HubReply.Given -> AnswerState(if (reply.value) AnswerStep.WAITS_FOR_COMPUTER else AnswerStep.SENT)
        is HubReply.Refused -> AnswerState(AnswerStep.REFUSED, reply.detail)
        HubReply.Away -> AnswerState(AnswerStep.UNKNOWN)
      }
    } finally {
      ended(place, draft, state)
    }
    return state
  }

  @Synchronized
  private fun ended(place: AnswerPlace, sent: Draft, state: AnswerState) {
    if (state.isTaken && find(place)?.key == sent.key) keep(place, null)
    progress.update { it + (place to state) }
  }

  private fun find(place: AnswerPlace): Draft? = drafts().byPlace[place.name]

  private fun drafts(): Drafts {
    val drafts = known ?: store.read()
    return drafts.copy(byPlace = drafts.byPlace.filterValues { now() - it.at < KEPT_FOR }).also { known = it }
  }

  private fun keep(place: AnswerPlace, draft: Draft?) {
    val before = drafts()
    if (before.byPlace[place.name] == draft) return
    val others = before.byPlace - place.name
    val drafts = before.copy(byPlace = if (draft == null) others else others + (place.name to draft))
    known = drafts
    saving = scope.launch(inOrder) { store.write(drafts) }
  }
}
