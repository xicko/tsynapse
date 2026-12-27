package expo.modules.tsynapsenative.mirror

import expo.modules.tsynapsenative.hub.HubAnswer
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.hub.timestamp
import expo.modules.tsynapsenative.storage.RemovalBatch
import expo.modules.tsynapsenative.storage.RemovalKind
import expo.modules.tsynapsenative.storage.Removals
import org.json.JSONArray
import org.json.JSONObject

internal class RemovalReport(
  private val removals: Removals,
  private val hub: HubLink,
  private val now: () -> Long = System::currentTimeMillis,
) {
  val isDue: Boolean
    get() = removals.size > 0

  suspend fun send(): Boolean {
    while (isDue) {
      if (!hub.knowsThisDevice()) return false
      val batch = removals.next() ?: return false
      if (!isSettledBy(tell(batch))) return false
      removals.settle(batch)
    }
    return true
  }

  private suspend fun tell(batch: RemovalBatch): HubAnswer = hub.asDevice(batch.hubUrl) { hubUrl, deviceId ->
    when (batch.kind) {
      RemovalKind.SHOWN -> tellRemoved(hubUrl, deviceId, batch.toShownJson(now()))
      RemovalKind.PUSHED -> tellRead(hubUrl, deviceId, batch.toPushedJson())
      RemovalKind.ARRIVED -> tellArrived(hubUrl, batch.items.first().messageId, batch.toArrivedJson())
    }
  }

  private fun isSettledBy(answer: HubAnswer) =
    answer is HubAnswer.Accepted || (answer is HubAnswer.Refused && (answer.isFinal || answer.status in unknownRoute))
}

private fun RemovalBatch.toShownJson(sentAt: Long): String {
  val told = items.map { JSONObject().put("shownAs", it.key).put("removedAt", timestamp(it.removedAt)) }
  return JSONObject().put("sentAt", timestamp(sentAt)).put("items", JSONArray(told)).toString()
}

private fun RemovalBatch.toPushedJson(): String {
  val told = items.map { JSONObject().put("key", it.key).put("id", it.messageId) }
  return JSONObject().put("items", JSONArray(told)).toString()
}

private fun RemovalBatch.toArrivedJson(): String =
  JSONObject().put("noteIds", JSONArray(items.map { it.key })).toString()
