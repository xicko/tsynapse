package expo.modules.tsynapsenative.mirror

import expo.modules.tsynapsenative.hub.HubAnswer
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.logInfo
import expo.modules.tsynapsenative.storage.Outbox
import expo.modules.tsynapsenative.storage.WaitingNotification
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock

internal class Delivery(private val outbox: Outbox, private val hub: HubLink) {
  private val turn = Mutex()

  suspend fun deliverAll(): Boolean = turn.withLock {
    var waiting = outbox.next()
    while (waiting != null) {
      if (!deliver(waiting)) return@withLock false
      waiting = outbox.next()
    }
    true
  }

  private suspend fun deliver(waiting: WaitingNotification): Boolean {
    val answer = hub.asDevice(waiting.hubUrl) { hubUrl, deviceId -> mirror(hubUrl, deviceId, waiting.body) }
    if (answer is HubAnswer.Refused) logInfo("the hub refused a notification: ${answer.status}")
    val done = answer is HubAnswer.Accepted || (answer is HubAnswer.Refused && answer.isFinal)
    if (done) outbox.remove(waiting.id)
    if (answer == HubAnswer.Refused(500)) outbox.moveBack(waiting.id)
    return done
  }
}
