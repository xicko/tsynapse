package expo.modules.tsynapsenative.push

import android.app.PendingIntent
import android.content.Context
import android.content.Intent

private const val CATEGORY = "category"
private const val LONGEST_VALUE = 200
private val messageKeys = setOf(CATEGORY, "deviceId", "fileId", "jobId", "noteId", "notificationId")

internal fun openAppIntent(context: Context, tag: String, data: Map<String, String>): PendingIntent? {
  val intent = context.packageManager.getLaunchIntentForPackage(context.packageName) ?: return null
  data.filterKeys { it in messageKeys }.forEach { (name, value) -> intent.putExtra(name, value) }
  val flags = PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
  return PendingIntent.getActivity(context, tag.hashCode(), intent, flags)
}

internal fun takeOpenedMessage(intent: Intent?): Map<String, String>? {
  if (intent == null || intent.flags and Intent.FLAG_ACTIVITY_LAUNCHED_FROM_HISTORY != 0) return null
  val data = messageKeys.mapNotNull { name -> intent.getStringExtra(name)?.let { name to it } }.toMap()
  messageKeys.forEach(intent::removeExtra)
  return data.takeIf { CATEGORY in data && data.values.all { it.length <= LONGEST_VALUE } }
}
