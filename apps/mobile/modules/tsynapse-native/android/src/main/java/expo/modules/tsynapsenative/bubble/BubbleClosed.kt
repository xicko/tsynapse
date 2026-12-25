package expo.modules.tsynapsenative.bubble

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.logFailure
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch

internal class BubbleClosed : BroadcastReceiver() {
  override fun onReceive(context: Context, intent: Intent) {
    val sessionId = sessionIdOf(intent) ?: return
    inBackground("closing a bubble") { Services.of(context).bubbles.closed(sessionId) }
  }
}

internal fun BroadcastReceiver.inBackground(action: String, work: suspend () -> Unit) {
  val answer = goAsync()
  CoroutineScope(Dispatchers.IO).launch {
    try {
      work()
    } catch (failure: RuntimeException) {
      logFailure(action, failure)
    } finally {
      answer?.finish()
    }
  }
}
