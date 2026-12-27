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
import expo.modules.tsynapsenative.inBackground
import expo.modules.tsynapsenative.push.MessageShade
import expo.modules.tsynapsenative.push.PushedMessage
import expo.modules.tsynapsenative.push.takeReadMessage
import expo.modules.tsynapsenative.push.whenRead
import kotlinx.coroutines.withTimeoutOrNull

private const val TEXT = "tsynapse.answer"
private const val SESSION = "tsynapse.answer-session"
private const val SCHEME = "answer"
private const val LONGEST_WAIT = 8_000L

internal fun answerAction(context: Context, message: PushedMessage): NotificationCompat.Action? {
  val sessionId = message.data["sessionId"]
  val isOutcome = sessionId != null && message.key == shortcutIdOf(sessionId)
  if (!isOutcome || Build.VERSION.SDK_INT < Build.VERSION_CODES.S || Services.of(context).appLock.isOn) return null
  val field = RemoteInput.Builder(TEXT).setLabel(context.getString(R.string.tsynapse_bubble_message)).build()
  val intent = answerIntent(context, sessionId).whenRead(message)
  val flags = PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_MUTABLE
  return NotificationCompat.Action.Builder(
    0,
    context.getString(R.string.tsynapse_bubble_answer),
    PendingIntent.getBroadcast(context, 0, intent, flags),
  )
    .addRemoteInput(field)
    .setAuthenticationRequired(true)
    .setSemanticAction(NotificationCompat.Action.SEMANTIC_ACTION_REPLY)
    .setAllowGeneratedReplies(false)
    .setShowsUserInterface(false)
    .build()
}

private fun answerIntent(context: Context, sessionId: String): Intent = Intent(context, QuickAnswer::class.java)
  .setData(Uri.fromParts(SCHEME, sessionId, null))
  .putExtra(SESSION, sessionId)

private fun sendAgain(context: Context, sessionId: String, received: Intent): NotificationCompat.Action {
  val intent = Intent(received).setClass(context, QuickAnswer::class.java).setAction(Intent.ACTION_SEND)
  val flags = PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
  val again = PendingIntent.getBroadcast(context, sessionId.hashCode(), intent, flags)
  return NotificationCompat.Action.Builder(0, context.getString(R.string.tsynapse_bubble_send_again), again)
    .setAuthenticationRequired(true)
    .build()
}

internal class QuickAnswer : BroadcastReceiver() {
  override fun onReceive(context: Context, intent: Intent) {
    val sessionId = intent.getStringExtra(SESSION) ?: return
    val typed = RemoteInput.getResultsFromIntent(intent)?.getCharSequence(TEXT)?.toString()
    inBackground("sending an answer") { answer(context, sessionId, typed, intent) }
  }

  private suspend fun answer(context: Context, sessionId: String, typed: String?, intent: Intent) {
    val services = Services.of(context)
    val place = AnswerPlace(sessionId, isInShade = true)
    if (typed != null) services.answers.write(place, typed)
    services.answers.saved()
    val isLocked = context.getSystemService(KeyguardManager::class.java).isDeviceLocked || services.appLock.isOn
    val state = if (isLocked) null else withTimeoutOrNull(LONGEST_WAIT) { services.answers.send(place)?.await() }
    val shade = MessageShade(context)
    if (state?.isTaken == true) {
      takeReadMessage(intent)?.let(services.readMessages::wasRead)
      return shade.follow(shortcutIdOf(sessionId), context.getString(textOf(state)), again = null)
    }
    val stripped = Intent(intent).apply { clipData = null }
    shade.follow(
      shortcutIdOf(sessionId),
      state?.detail?.let { context.getString(R.string.tsynapse_bubble_refused, it) }
        ?: context.getString(R.string.tsynapse_bubble_not_sent),
      sendAgain(context, sessionId, stripped),
    )
  }
}
