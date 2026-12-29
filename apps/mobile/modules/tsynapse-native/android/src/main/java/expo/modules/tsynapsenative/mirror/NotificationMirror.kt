package expo.modules.tsynapsenative.mirror

import android.database.SQLException
import android.service.notification.StatusBarNotification
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.storage.Ending
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withTimeoutOrNull

private const val MOST_IN_MEMORY = 200

internal class NotificationMirror(
  private val filter: NotificationFilter,
  private val reader: NotificationReader,
  private val keeper: NotificationKeeper,
  private val delivery: OutboxDelivery,
  private val pause: DeliveryPause,
  private val scope: CoroutineScope,
  private val inOrder: CoroutineDispatcher,
  private val deliverLater: () -> Unit,
  private val gatheringMillis: Long = 2_000,
) {
  private val stored = Channel<Unit>(Channel.CONFLATED)
  private val arrivals = Channel<Unit>(Channel.CONFLATED)
  private val hurries = Channel<Unit>(Channel.CONFLATED)
  private val notStored = ArrayDeque<SeenNotification>()

  init {
    scope.launch {
      for (signal in stored) {
        deliver()
        withTimeoutOrNull(gatheringMillis) { hurries.receive() }
      }
    }
    scope.launch {
      for (signal in arrivals) {
        delay(gatheringMillis)
        arrivals.tryReceive()
        pause.end()
        attempt("looking for waiting notifications") { if (delivery.isDue) stored.trySend(Unit) }
      }
    }
  }

  fun posted(notification: StatusBarNotification, standing: Standing = Standing()) {
    if (!filter.accepts(notification)) return
    scope.launch(inOrder) { attempt("storing a notification") { store(notification, standing) } }
  }

  fun removed(notification: StatusBarNotification, ending: Ending?) {
    scope.launch(inOrder) {
      attempt("removing a notification") {
        if (keeper.removed(notification.key, ending.takeIf { filter.accepts(notification) })) deliverSoon()
      }
    }
  }

  fun listenerConnected(active: List<StatusBarNotification>, standingOf: (StatusBarNotification) -> Standing = { Standing() }) {
    scope.launch(inOrder) {
      attempt("catching up") {
        val seen = active.filter(filter::accepts).sortedBy { it.postTime }.mapNotNull { read(it, standingOf(it)) }
        keeper.catchUp(seen)
        deliverSoon()
      }
    }
  }

  fun listenerDisconnected() = deliverSoon()

  fun sendNow() {
    pause.end()
    stored.trySend(Unit)
  }

  fun appCameToFront() {
    scope.launch(inOrder) { attempt("looking for something to report") { if (delivery.mustReport) sendNow() } }
  }

  fun networkArrived() {
    arrivals.trySend(Unit)
  }

  private fun read(notification: StatusBarNotification, standing: Standing): SeenNotification? =
    reader.read(notification, standing.channelName)?.let { SeenNotification(notification, it, standing.isSilent) }

  private fun store(notification: StatusBarNotification, standing: Standing) {
    notStored += read(notification, standing) ?: return
    if (notStored.size > MOST_IN_MEMORY) notStored.removeFirst()
    var hasNews = false
    var hurries = false
    while (notStored.isNotEmpty()) {
      val next = notStored.first()
      if (keep(next)) {
        hasNews = true
        hurries = hurries || next.mayHoldCode
      }
      notStored.removeFirst()
    }
    if (hurries) {
      deliverNow()
    } else if (hasNews) {
      deliverSoon()
    }
  }

  private fun keep(seen: SeenNotification): Boolean = try {
    keeper.keep(seen)
  } catch (failure: SQLException) {
    throw failure
  } catch (failure: RuntimeException) {
    logFailure("reading a notification", failure)
    false
  }

  private fun deliverNow() {
    sendNow()
    hurries.trySend(Unit)
  }

  private fun deliverSoon() {
    if (pause.isOver) stored.trySend(Unit)
  }

  private suspend fun deliver() {
    val delivered = try {
      delivery.deliverAll()
    } catch (cancelled: CancellationException) {
      throw cancelled
    } catch (failure: RuntimeException) {
      logFailure("delivering notifications", failure)
      false
    }
    if (!delivered) deliverLater()
  }

  private inline fun attempt(action: String, change: () -> Unit) = try {
    change()
  } catch (failure: RuntimeException) {
    logFailure(action, failure)
  }
}
