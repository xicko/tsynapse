package expo.modules.tsynapsenative.bubble

import expo.modules.tsynapsenative.hub.HubReply
import expo.modules.tsynapsenative.hub.text
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.storage.ServiceSettings
import expo.modules.tsynapsenative.storage.SettingName
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Deferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.async
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import org.json.JSONException
import org.json.JSONObject
import java.util.UUID

private const val MOST_DRAFTS = 20
private const val KEPT_FOR = 30 * 24 * 60 * 60 * 1000L
private const val IN_SHADE = "/shade"

internal data class Draft(val text: String, val key: String?, val at: Long)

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
  private val settings: ServiceSettings,
  private val api: SessionApi,
  private val scope: CoroutineScope,
  private val now: () -> Long = System::currentTimeMillis,
) {
  private val turn = Mutex()
  private val progress = MutableStateFlow<Map<AnswerPlace, AnswerState>>(emptyMap())

  val states: StateFlow<Map<AnswerPlace, AnswerState>> = progress

  fun draft(place: AnswerPlace): String = find(place)?.text.orEmpty()

  @Synchronized
  fun write(place: AnswerPlace, text: String) {
    val drafts = read()
    if (drafts[place.name]?.text.orEmpty() == text) return
    if (progress.value[place]?.step != AnswerStep.SENDING) progress.update { it - place }
    save(if (text.isBlank()) drafts - place.name else drafts + (place.name to Draft(text, null, now())))
  }

  fun send(place: AnswerPlace): Deferred<AnswerState>? {
    val draft = beginSending(place) ?: return null
    return scope.async(Dispatchers.IO) { turn.withLock { deliver(place, draft) } }
  }

  fun forgetOutcome(place: AnswerPlace) = progress.update { known ->
    if (known[place]?.isTaken == true) known - place else known
  }

  @Synchronized
  fun forget(sessionId: String) {
    val places = listOf(AnswerPlace(sessionId), AnswerPlace(sessionId, isInShade = true))
    progress.update { it - places.toSet() }
    save(read() - places.map { it.name }.toSet())
  }

  @Synchronized
  private fun beginSending(place: AnswerPlace): Draft? {
    if (progress.value[place]?.step == AnswerStep.SENDING) return null
    val drafts = read()
    val draft = drafts[place.name] ?: return null
    val keyed = if (draft.key == null) draft.copy(key = UUID.randomUUID().toString()) else draft
    if (keyed != draft) save(drafts + (place.name to keyed))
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
    val drafts = read()
    if (state.isTaken && drafts[place.name]?.key == sent.key) save(drafts - place.name)
    progress.update { it + (place to state) }
  }

  @Synchronized
  private fun find(place: AnswerPlace): Draft? = read()[place.name]

  private fun read(): Map<String, Draft> = try {
    val saved = JSONObject(settings.listing(SettingName.BUBBLE_ANSWERS) ?: "{}")
    saved.keys().asSequence().associateWith { place ->
      val entry = saved.getJSONObject(place)
      Draft(entry.getString("text"), entry.text("key"), entry.getLong("at"))
    }.filterValues { now() - it.at < KEPT_FOR }
  } catch (failure: JSONException) {
    logFailure("reading the answers that are not sent", failure)
    emptyMap()
  }

  private fun save(drafts: Map<String, Draft>) {
    val hubUrl = settings.hubUrl ?: return
    val entries = JSONObject()
    drafts.entries.sortedByDescending { it.value.at }.take(MOST_DRAFTS).forEach { (place, draft) ->
      entries.put(place, JSONObject().put("text", draft.text).putOpt("key", draft.key).put("at", draft.at))
    }
    settings.rememberListing(hubUrl, SettingName.BUBBLE_ANSWERS, entries.toString())
  }
}
