package expo.modules.tsynapsenative.mirror

import expo.modules.tsynapsenative.hub.timestamp
import expo.modules.tsynapsenative.storage.WaitingBatch
import expo.modules.tsynapsenative.storage.WaitingNotification

internal fun WaitingBatch.toJson(sentAt: Long, state: String): String = buildString {
  append("""{"queueId":"$queueId","sentAt":"${timestamp(sentAt)}","state":"$state","leftOut":$leftOut,""")
  if (waitingSince != null) append(""""waitingSince":"${timestamp(waitingSince)}",""")
  append(""""remaining":$remaining,"items":[""")
  items.joinTo(this, ",") { it.toJson() }
  append("]}")
}

private fun WaitingNotification.toJson(): String = buildString {
  append("""{"sequence":$sequence,""")
  if (isMessage) append(""""distinct":true,""")
  if (isDismissed) append(""""dismissed":true,""")
  if (isSilent) append(""""silent":true,""")
  if (isUpdate) append(""""update":true,""")
  if (key.isNotEmpty()) append(""""shownAs":"$key",""")
  append(body, 1, body.length)
}
