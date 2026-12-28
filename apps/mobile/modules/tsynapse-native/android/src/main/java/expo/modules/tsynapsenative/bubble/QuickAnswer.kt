package expo.modules.tsynapsenative.bubble

import android.app.KeyguardManager
import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Build
import androidx.core.app.NotificationCompat
import androidx.core.app.RemoteInput
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.chat.ChatMessage
import expo.modules.tsynapsenative.chat.chat
import expo.modules.tsynapsenative.inBackground
import expo.modules.tsynapsenative.push.MessageShade
import expo.modules.tsynapsenative.push.PushedMessage
import expo.modules.tsynapsenative.push.takeReadMessage
import expo.modules.tsynapsenative.push.whenRead
import kotlinx.coroutines.withTimeoutOrNull

private const val TEXT = "tsynapse.answer"
private const val SESSION = "tsynapse.answer-session"
private const val NOTE = "tsynapse.answer-note"
private const val CHAT = "tsynapse.answer-chat"
private const val SCHEME = "answer"
private const val LONGEST_WAIT = 8_000L

private data class Field(val place: Place, val action: String, val hint: String)

internal fun answerAction(context: Context, message: PushedMessage): NotificationCompat.Action? {
  val field = fieldFor(context, message)
  if (field == null || Build.VERSION.SDK_INT < Build.VERSION_CODES.S || Services.of(context).appLock.isOn) return null
  val input = RemoteInput.Builder(TEXT).setLabel(field.hint).build()
  val intent = answerIntent(context, field.place).whenRead(message)
  val flags = PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_MUTABLE
  return NotificationCompat.Action.Builder(
    0,
    field.action,
    PendingIntent.getBroadcast(context, 0, intent, flags),
  )
    .addRemoteInput(input)
    .setAuthenticationRequired(true)
    .setSemanticAction(NotificationCompat.Action.SEMANTIC_ACTION_REPLY)
    .setAllowGeneratedReplies(false)
    .setShowsUserInterface(false)
    .build()
}

private fun fieldFor(context: Context, message: PushedMessage): Field? {
  val sessionId = message.data["sessionId"]
  if (sessionId != null && message.key == shortcutIdOf(sessionId)) {
    return Field(
      place = AnswerPlace(sessionId, isInShade = true),
      action = context.getString(R.string.tsynapse_bubble_answer),
      hint = context.getString(R.string.tsynapse_bubble_message),
    )
  }
  val chat = message.chat ?: return null
  return Field(
    place = ChatPlace(chat),
    action = context.getString(R.string.tsynapse_chat_reply),
    hint = if (chat.chatWith == null) {
      context.getString(R.string.tsynapse_chat_to_everyone)
    } else {
      context.getString(R.string.tsynapse_chat_to_one, message.title.orEmpty())
    },
  )
}

private fun answerIntent(context: Context, place: Place): Intent {
  val intent = Intent(context, QuickAnswer::class.java).setData(Uri.fromParts(SCHEME, place.name, null))
  return when (place) {
    is AnswerPlace -> intent.putExtra(SESSION, place.sessionId)
    is ChatPlace -> intent.putExtra(NOTE, place.message.noteId).putExtra(CHAT, place.message.chatWith)
  }
}

private fun placeIn(intent: Intent): Place? {
  intent.getStringExtra(SESSION)?.let { return AnswerPlace(it, isInShade = true) }
  return intent.getStringExtra(NOTE)?.let { ChatPlace(ChatMessage(it, intent.getStringExtra(CHAT))) }
}

private fun sendAgain(context: Context, place: Place, received: Intent): NotificationCompat.Action {
  val intent = Intent(received).setClass(context, QuickAnswer::class.java).setAction(Intent.ACTION_SEND)
  val flags = PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
  val again = PendingIntent.getBroadcast(context, place.messageKey.hashCode(), intent, flags)
  return NotificationCompat.Action.Builder(0, context.getString(R.string.tsynapse_bubble_send_again), again)
    .setAuthenticationRequired(true)
    .build()
}

internal class QuickAnswer(private val longestWait: Long = LONGEST_WAIT) : BroadcastReceiver() {
  override fun onReceive(context: Context, intent: Intent) {
    val place = placeIn(intent) ?: return
    val typed = RemoteInput.getResultsFromIntent(intent)?.getCharSequence(TEXT)?.toString()
    inBackground("sending an answer") { AnswerFromShade(context, place, intent).send(typed, longestWait) }
  }
}

private class AnswerFromShade(private val context: Context, private val place: Place, private val received: Intent) {
  private val services = Services.of(context)
  private val answers = services.answers
  private val shade = MessageShade(context)

  suspend fun send(typed: String?, longestWait: Long) {
    if (typed != null) answers.writeAnother(place, typed)
    answers.saved()
    if (typed == null && answers.draft(place).isEmpty()) {
      shade.remove(place.messageKey)
      return messageWasRead()
    }
    val sending = if (isLocked) null else answers.send(place)
    val state = sending?.let { withTimeoutOrNull(longestWait) { it.await() } }
    if (state?.isTaken == true) return showTaken(state)
    showNotSent(state?.detail)
    if (sending != null && state == null) {
      answers.whenEnded(sending) { late -> if (late.isTaken && shade.sendsAgain(place.messageKey)) showTaken(late) }
    }
  }

  private val isLocked: Boolean
    get() = context.getSystemService(KeyguardManager::class.java).isDeviceLocked || services.appLock.isOn

  private fun showTaken(state: AnswerState) {
    if (answers.draft(place).isEmpty()) {
      shade.follow(place.messageKey, context.getString(textOf(state)), again = null)
    }
    messageWasRead()
  }

  private fun showNotSent(refusal: String?) {
    val text = if (refusal == null) {
      context.getString(R.string.tsynapse_bubble_not_sent)
    } else {
      context.getString(R.string.tsynapse_bubble_refused, refusal)
    }
    val withoutText = Intent(received).apply { clipData = null }
    shade.follow(place.messageKey, text, sendAgain(context, place, withoutText))
  }

  private fun messageWasRead() {
    takeReadMessage(received)?.let(services.readMessages::wasRead)
  }
}
