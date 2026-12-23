package expo.modules.tsynapsenative.push

import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.net.Uri
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.logFailure
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch

private const val KEY = "tsynapse.read-key"
private const val ID = "tsynapse.read-id"

internal data class ReadMessage(val key: String, val id: String)

internal fun PushedMessage.asRead(): ReadMessage? = if (isGoneOnceRead) ReadMessage(key, id.orEmpty()) else null

internal fun Intent.whenRead(message: PushedMessage): Intent =
  message.asRead()?.let { putExtra(KEY, it.key).putExtra(ID, it.id) } ?: this

internal fun takeReadMessage(intent: Intent?): ReadMessage? {
  val key = intent?.getStringExtra(KEY) ?: return null
  val read = ReadMessage(key, intent.getStringExtra(ID).orEmpty())
  intent.removeExtra(KEY)
  intent.removeExtra(ID)
  return read
}

internal fun swipedAwayIntent(context: Context, message: PushedMessage): PendingIntent? {
  if (!message.isGoneOnceRead) return null
  val intent = Intent(context, SwipedAway::class.java)
    .setData(Uri.fromParts("message", message.key, null))
    .whenRead(message)
  val flags = PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
  return PendingIntent.getBroadcast(context, 0, intent, flags)
}

internal class SwipedAway : BroadcastReceiver() {
  override fun onReceive(context: Context, intent: Intent) = tellWhatWasRead(context, intent)
}

internal fun BroadcastReceiver.tellWhatWasRead(context: Context, intent: Intent) {
  val read = takeReadMessage(intent) ?: return
  val answer = goAsync()
  CoroutineScope(Dispatchers.IO).launch {
    try {
      Services.of(context).messageRead(read)
    } catch (failure: RuntimeException) {
      logFailure("telling the hub what was read", failure)
    } finally {
      answer?.finish()
    }
  }
}
