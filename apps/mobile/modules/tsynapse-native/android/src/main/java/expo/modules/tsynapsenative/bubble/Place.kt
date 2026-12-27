package expo.modules.tsynapsenative.bubble

import expo.modules.tsynapsenative.chat.ChatMessage

private const val IN_SHADE = "/shade"
private const val IN_CHAT = "chat/"

internal sealed interface Place {
  val name: String
  val messageKey: String
}

internal data class AnswerPlace(val sessionId: String, val isInShade: Boolean = false) : Place {
  override val name: String
    get() = if (isInShade) sessionId + IN_SHADE else sessionId

  override val messageKey: String
    get() = shortcutIdOf(sessionId)
}

internal data class ChatPlace(val message: ChatMessage) : Place {
  override val name: String
    get() = oldName + "/" + message.chatWith.orEmpty()

  val oldName: String
    get() = IN_CHAT + message.noteId

  override val messageKey: String
    get() = message.key
}

internal fun placeInShade(name: String): Place? {
  val parts = name.split('/')
  return when {
    name.startsWith(IN_CHAT) -> ChatPlace(ChatMessage(parts[1], parts.getOrNull(2)?.ifEmpty { null }))
    IN_SHADE in name -> AnswerPlace(parts.first(), isInShade = true)
    else -> null
  }
}
