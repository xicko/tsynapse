package expo.modules.tsynapsenative.push

import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import expo.modules.tsynapsenative.chat.CHAT_WITH

private const val CATEGORY = "category"
private const val MESSAGE_ID = "google.message_id"
private const val LONGEST_VALUE = 200
private val messageKeys =
  setOf(
    CATEGORY,
    CHAT_WITH,
    "approvalId",
    "deviceId",
    "fileId",
    "folder",
    "groupId",
    "jobId",
    "noteId",
    "notificationId",
    "projectId",
    "pullRequest",
    "ruleId",
    "sessionId",
    "shows",
    "tmux",
  )

internal fun openAppIntent(
  context: Context,
  tag: String,
  data: Map<String, String> = emptyMap(),
  messageId: String? = null,
  change: Intent.() -> Unit = {},
): PendingIntent? {
  val intent = openedAt(context, data) ?: return null
  messageId?.let { intent.putExtra(MESSAGE_ID, it) }
  intent.change()
  val flags = PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
  return PendingIntent.getActivity(context, tag.hashCode(), intent, flags)
}

internal fun openedAt(context: Context, data: Map<String, String>): Intent? {
  val intent = context.packageManager.getLaunchIntentForPackage(context.packageName) ?: return null
  data.filterKeys { it in messageKeys }.forEach { (name, value) -> intent.putExtra(name, value) }
  return intent
}

internal fun takeOpenedMessage(intent: Intent?, isFirstTime: (messageId: String) -> Boolean): Map<String, String>? {
  if (intent == null || intent.flags and Intent.FLAG_ACTIVITY_LAUNCHED_FROM_HISTORY != 0) return null
  val data = messageKeys.mapNotNull { name -> intent.readableText(name)?.let { name to it } }.toMap()
  messageKeys.forEach(intent::removeExtra)
  val messageId = intent.readableText(MESSAGE_ID)
  val isUsable = CATEGORY in data && (data.values + messageId.orEmpty()).all { it.length <= LONGEST_VALUE }
  return data.takeIf { isUsable && (messageId == null || isFirstTime(messageId)) }
}
