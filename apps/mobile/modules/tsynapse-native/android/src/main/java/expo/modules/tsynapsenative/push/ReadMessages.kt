package expo.modules.tsynapsenative.push

import expo.modules.tsynapsenative.bubble.Bubbles
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.storage.KeptMessages
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.launch

internal class ReadMessages(
  private val shade: MessageShade,
  private val kept: KeptMessages,
  private val bubbles: Bubbles,
  private val receipts: Receipts,
  private val scope: CoroutineScope,
) {
  fun wasRead(message: ReadMessage) {
    shade.settle()
    kept.forget(message.key, message.id)
    message.sessionId?.let(kept::forgetSession)
    if (message.staysElsewhere) return
    receipts.read(message)
    bubbles.wasRead(message)
  }

  fun wasOpened(message: ReadMessage) = afterwards("telling the hub what was opened") { wasRead(message) }

  fun bundleWasRead(name: String) = afterwards("telling the hub that a bundle was read") {
    val read = shade.takeBundle(name).associate { it.key to it.id }
    kept.forget(read)
    receipts.read(read)
  }

  private fun afterwards(action: String, work: () -> Unit) {
    scope.launch {
      try {
        work()
      } catch (failure: RuntimeException) {
        logFailure(action, failure)
      }
    }
  }
}
