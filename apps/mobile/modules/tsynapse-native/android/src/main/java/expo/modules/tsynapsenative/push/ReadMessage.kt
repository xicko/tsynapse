package expo.modules.tsynapsenative.push

import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.net.Uri
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.inBackground

private const val KEY = "tsynapse.read-key"
private const val ID = "tsynapse.read-id"
private const val STAYS_ELSEWHERE = "tsynapse.read-stays-elsewhere"
private const val SESSION = "tsynapse.read-session"
private const val BUNDLE_NAME = "tsynapse.read-bundle"

internal data class ReadMessage(
  val key: String,
  val id: String,
  val staysElsewhere: Boolean = false,
  val sessionId: String? = null,
)

internal fun PushedMessage.asRead(): ReadMessage? = if (isGoneOnceRead) ReadMessage(key, id.orEmpty()) else null

internal fun Intent.whenRead(message: PushedMessage, sessionId: String? = null): Intent =
  putExtra(KEY, message.key)
    .putExtra(ID, message.id)
    .putExtra(STAYS_ELSEWHERE, (!message.isGoneOnceRead).toString())
    .putExtra(SESSION, sessionId)

internal fun takeReadMessage(intent: Intent?): ReadMessage? {
  val key = intent?.readableText(KEY) ?: return null
  val read = ReadMessage(
    key = key,
    id = intent.readableText(ID).orEmpty(),
    staysElsewhere = intent.readableText(STAYS_ELSEWHERE).toBoolean(),
    sessionId = intent.readableText(SESSION),
  )
  listOf(KEY, ID, STAYS_ELSEWHERE, SESSION).forEach(intent::removeExtra)
  return read
}

internal fun Intent.whenBundleRead(name: String): Intent = putExtra(BUNDLE_NAME, name)

internal fun takeReadBundle(intent: Intent?): String? {
  val name = intent?.readableText(BUNDLE_NAME) ?: return null
  intent.removeExtra(BUNDLE_NAME)
  return name
}

internal fun swipedAwayIntent(context: Context, message: PushedMessage, sessionId: String? = null): PendingIntent {
  val intent = Intent(context, SwipedAway::class.java)
    .setData(Uri.fromParts("message", message.key, sessionId))
    .whenRead(message, sessionId)
  val flags = PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
  return PendingIntent.getBroadcast(context, 0, intent, flags)
}

internal class SwipedAway : BroadcastReceiver() {
  override fun onReceive(context: Context, intent: Intent) = tellWhatWasRead(context, intent)
}

internal fun BroadcastReceiver.tellWhatWasRead(context: Context, intent: Intent) {
  val read = takeReadMessage(intent) ?: return
  inBackground("telling the hub what was read") { Services.of(context).readMessages.wasRead(read) }
}
