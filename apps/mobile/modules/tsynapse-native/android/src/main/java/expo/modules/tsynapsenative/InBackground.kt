package expo.modules.tsynapsenative

import android.content.BroadcastReceiver
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch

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
