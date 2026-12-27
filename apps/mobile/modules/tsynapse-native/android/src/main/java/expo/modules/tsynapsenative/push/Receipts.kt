package expo.modules.tsynapsenative.push

import expo.modules.tsynapsenative.chat.chat
import expo.modules.tsynapsenative.storage.RemovalKind
import expo.modules.tsynapsenative.storage.Removals

internal class Receipts(private val removals: Removals, private val deliver: () -> Unit) {
  fun read(message: ReadMessage) = read(mapOf(message.key to message.id))

  fun read(messageIds: Map<String, String>) {
    if (messageIds.isNotEmpty()) tell(RemovalKind.PUSHED, messageIds)
  }

  fun arrived(message: PushedMessage) {
    val chat = message.chat ?: return
    chat.chatWith?.let { tell(RemovalKind.ARRIVED, mapOf(chat.noteId to it)) }
  }

  private fun tell(kind: RemovalKind, messageIds: Map<String, String>) {
    if (removals.addAll(kind, messageIds)) deliver()
  }
}
