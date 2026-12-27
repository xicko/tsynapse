package expo.modules.tsynapsenative.push

import expo.modules.tsynapsenative.bubble.Bubbles
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.storage.KeptMessages
import expo.modules.tsynapsenative.storage.RemovalKind
import expo.modules.tsynapsenative.storage.Removals
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.launch

internal class ReadMessages(
  private val shade: MessageShade,
  private val kept: KeptMessages,
  private val bubbles: Bubbles,
  private val removals: Removals,
  private val scope: CoroutineScope,
  private val tellRead: (ReadMessage) -> Unit,
  private val deliver: () -> Unit,
) {
  fun wasRead(message: ReadMessage) {
    shade.settle()
    kept.forget(message.key, message.id)
    message.sessionId?.let(kept::forgetSession)
    if (message.staysElsewhere) return
    tellRead(message)
    bubbles.wasRead(message)
  }

  fun wasOpened(message: ReadMessage) = afterwards("telling the hub what was opened") { wasRead(message) }

  fun bundleWasRead(name: String) = afterwards("telling the hub that a bundle was read") {
    val read = shade.takeBundle(name).associate { it.key to it.id }
    kept.forget(read)
    if (read.isNotEmpty() && removals.addAll(RemovalKind.PUSHED, read)) deliver()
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
