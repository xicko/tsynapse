package expo.modules.tsynapsenative.transfers

import kotlinx.coroutines.async
import kotlinx.coroutines.cancelChildren
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.selects.select
import kotlinx.coroutines.withTimeoutOrNull
import kotlin.time.Duration
import kotlin.time.Duration.Companion.minutes
import kotlin.time.Duration.Companion.seconds
import kotlin.time.TimeSource

internal data class OfferWaits(
  val comes: Duration = 10.seconds,
  val silent: Duration = 30.seconds,
  val settles: Duration = 2.minutes,
  val absent: Duration = 1.minutes,
  val lasts: Duration = 5.minutes,
  val soon: Duration = 1.seconds,
  val later: Duration = 5.seconds,
  val seldom: Duration = 30.seconds,
)

internal enum class OfferEnd { TAKEN, REFUSED, ON_HUB, LOST }

internal class StandingOffer(
  private val api: FileApi,
  private val waits: OfferWaits,
  private val record: Record,
  private val content: Content,
  private val ready: ReadyFiles,
  private val door: FileDoor,
  private val sendToHub: suspend () -> Unit,
) {
  fun fileFor(terms: OfferTerms) = ReadyFile(
    size = record.current.size,
    sha256 = record.current.sha256.orEmpty(),
    fetcher = ready.fetcher(record.current.recipient?.id.orEmpty()),
    terms = terms,
    lasts = waits.lasts,
    open = content::another,
    isUnchanged = content::isUnchangedNow,
    mayGoOn = { !record.waitsForWifi },
    progressed = { record.show(Phase.MOVING, it) },
  )

  suspend fun endOf(offerId: String, file: ReadyFile): OfferEnd =
    firstOf({ endAtRecipient(offerId, file) }, { arriveOnHub(file) })

  private suspend fun arriveOnHub(file: ReadyFile): OfferEnd {
    while (true) {
      untilQuiet(file)
      record.save { copy(way = Way.HUB, done = 0) }
      val movedAt = file.fetcher.movedAt.value
      val isThere = firstOf(
        { true.also { sendToHub() } },
        { false.also { file.fetcher.movedAt.first { it != movedAt } } },
      )
      if (isThere) return OfferEnd.ON_HUB
    }
  }

  private suspend fun untilQuiet(file: ReadyFile) {
    while (true) {
      val seen = file.visits.value
      if (file.reached > 0) record.save { copy(way = Way.DIRECT, done = file.reached) }
      record.mustNotWaitForWifi()
      content.mustBeUnchanged()
      val left = file.quietIn(waits)
      if (left <= Duration.ZERO) break
      withTimeoutOrNull(left) { file.visits.first { it != seen } }
    }
    file.fetcher.missedAt = TimeSource.Monotonic.markNow()
  }

  private suspend fun endAtRecipient(offerId: String, file: ReadyFile): OfferEnd {
    while (!file.isExpired && ready.isStillAt(door)) {
      val ended = file.visits.value.ended
      withTimeoutOrNull(file.asksAgainIn(waits)) { file.visits.first { it.ended != ended } }
      val offer = askAgain(offerId) ?: continue
      if (offer.isTaken) return OfferEnd.TAKEN
      if (offer.isRefused) return OfferEnd.REFUSED
      offer.terms?.let(file::confirm)
    }
    return OfferEnd.LOST
  }

  private suspend fun askAgain(offerId: String): Offer? = try {
    val offer = api.renewOffer(record.current.hubUrl, offerId)
    if (offer.isClosed) api.offer(record.current, door.port) else offer
  } catch (failure: TransferException) {
    if (failure.isConflict || failure.isGone) Offer(offerId, isRefused = true) else null
  }
}

private suspend fun <T> firstOf(vararg ways: suspend () -> T): T = coroutineScope {
  val running = ways.map { way -> async { way() } }
  select { running.forEach { way -> way.onAwait { it } } }.also { coroutineContext.cancelChildren() }
}
