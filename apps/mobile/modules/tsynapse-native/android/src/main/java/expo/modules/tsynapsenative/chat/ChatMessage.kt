package expo.modules.tsynapsenative.chat

import expo.modules.tsynapsenative.push.PushedMessage

internal const val CHAT_WITH = "chatWith"
private const val CATEGORY = "category"
private const val NOTE = "note"
private const val NOTE_ID = "noteId"
private const val EVERYONE_PAGE = "/message"

internal data class ChatMessage(val noteId: String, val chatWith: String?) {
  val key: String
    get() = "$NOTE:$noteId"
}

internal fun pageOfChat(chatWith: String?): String = if (chatWith == null) EVERYONE_PAGE else "$EVERYONE_PAGE/$chatWith"

internal val PushedMessage.chat: ChatMessage?
  get() {
    if (data[CATEGORY] != NOTE) return null
    return ChatMessage(noteId = data[NOTE_ID] ?: return null, chatWith = data[CHAT_WITH]).takeIf { it.key == key }
  }
