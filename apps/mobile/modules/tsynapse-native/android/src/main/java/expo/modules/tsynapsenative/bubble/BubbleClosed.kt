package expo.modules.tsynapsenative.bubble

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.inBackground

internal class BubbleClosed : BroadcastReceiver() {
  override fun onReceive(context: Context, intent: Intent) {
    val sessionId = sessionIdOf(intent) ?: return
    inBackground("closing a bubble") { Services.of(context).bubbles.closed(sessionId) }
  }
}
