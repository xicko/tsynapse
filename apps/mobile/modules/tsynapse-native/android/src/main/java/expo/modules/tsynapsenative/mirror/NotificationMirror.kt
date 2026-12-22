package expo.modules.tsynapsenative.mirror

import android.service.notification.StatusBarNotification
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.storage.Outbox
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.launch

internal class NotificationMirror(
  private val filter: NotificationFilter,
  private val reader: NotificationReader,
  private val outbox: Outbox,
  private val delivery: Delivery,
  private val scope: CoroutineScope,
  private val inOrder: CoroutineDispatcher,
  private val deliverLater: () -> Unit,
) {
  private val repeats = RepeatFilter()
  private val stored = Channel<Unit>(Channel.CONFLATED)

  init {
    scope.launch {
      for (signal in stored) deliver()
    }
  }

  fun posted(notification: StatusBarNotification) {
    if (!filter.accepts(notification)) return
    scope.launch(inOrder) { store(notification) }
  }

  fun removed(notification: StatusBarNotification) {
    scope.launch(inOrder) { repeats.forget(notification.key) }
  }

  private fun store(notification: StatusBarNotification) = try {
    val content = reader.read(notification)
    val isNew = content != null &&
      !repeats.isRepeat(notification.key, content, notification.notification.`when`)
    if (content != null && isNew && outbox.add(content.toJson())) stored.trySend(Unit)
    Unit
  } catch (failure: RuntimeException) {
    logFailure("storing a notification", failure)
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
}
