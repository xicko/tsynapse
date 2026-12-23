package expo.modules.tsynapsenative.transfers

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

private const val SCHEME = "tsynapse-transfer"
private const val ENTRIES = "ids"

internal enum class TransferAction {
  PAUSE,
  CANCEL,
  CONTINUE,
  USE_MOBILE_DATA,
  ;

  private val key: String
    get() = "expo.modules.tsynapsenative.transfers.$name"

  fun intent(context: Context, entryKeys: Collection<String>): PendingIntent {
    val intent = Intent(context, TransferActions::class.java)
      .setAction(key)
      .setData(Uri.fromParts(SCHEME, entryKeys.firstOrNull().orEmpty(), null))
      .putExtra(ENTRIES, entryKeys.toTypedArray())
    val flags = PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
    return PendingIntent.getBroadcast(context, 0, intent, flags)
  }

  companion object {
    fun of(intent: Intent): TransferAction? = entries.find { it.key == intent.action }
  }
}

internal class TransferActions : BroadcastReceiver() {
  override fun onReceive(context: Context, intent: Intent) {
    val action = TransferAction.of(intent) ?: return
    val entryKeys = intent.getStringArrayExtra(ENTRIES).orEmpty().toList()
    val answer = goAsync()
    CoroutineScope(Dispatchers.Default).launch {
      try {
        Services.of(context).transfers.act(action, entryKeys)
      } catch (failure: RuntimeException) {
        logFailure("an action of the notification", failure)
      } finally {
        answer?.finish()
      }
    }
  }
}
