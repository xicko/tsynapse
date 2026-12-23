package expo.modules.tsynapsenative.mirror

import expo.modules.tsynapsenative.hub.timestamp
import expo.modules.tsynapsenative.storage.WaitingBatch
import expo.modules.tsynapsenative.storage.WaitingNotification

internal fun WaitingBatch.toJson(sentAt: Long): String = buildString {
  append("""{"queueId":"$queueId","sentAt":"${timestamp(sentAt)}","remaining":$remaining,"items":[""")
  items.joinTo(this, ",") { it.toJson() }
  append("]}")
}

private fun WaitingNotification.toJson(): String = buildString {
  append("""{"sequence":$sequence,""")
  if (isMessage) append(""""distinct":true,""")
  if (isDismissed) append(""""dismissed":true,""")
  append(body, 1, body.length)
}
