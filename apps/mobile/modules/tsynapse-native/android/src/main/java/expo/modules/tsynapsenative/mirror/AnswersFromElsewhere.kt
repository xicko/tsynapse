package expo.modules.tsynapsenative.mirror

import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.os.Bundle
import android.service.notification.StatusBarNotification
import androidx.core.app.NotificationCompat.Action
import androidx.core.app.RemoteInput
import expo.modules.tsynapsenative.hub.HubReply
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.storage.fingerprint
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeoutOrNull
import java.text.Normalizer

private const val TRIES_TO_SETTLE = 2
private const val TIME_FOR_ALL = 18_000L

private val countAtTheEnd = Regex("""\s*\(\p{Nd}+\s[^()]*\)$""")

internal class AnswersFromElsewhere(
  private val context: Context,
  private val api: AnswerApi,
  private val reader: NotificationReader,
  private val isOn: () -> Boolean,
  private val deviceId: suspend () -> String?,
  private val shown: () -> List<StatusBarNotification>?,
) {
  fun carryOut() = runBlocking {
    withTimeoutOrNull(TIME_FOR_ALL) { carryOutWaiting() }
    Unit
  }

  private suspend fun carryOutWaiting() {
    val device = deviceId() ?: return
    val waiting = (api.take(device) as? HubReply.Given)?.value ?: return
    waiting.forEach { settle(device, it.id, carryOut(it)) }
  }

  private suspend fun settle(device: String, answerId: String, outcome: AnswerOutcome) {
    repeat(TRIES_TO_SETTLE) {
      if (api.settle(device, answerId, outcome) !is HubReply.Away) return
    }
  }

  private fun carryOut(answer: WaitingAnswer): AnswerOutcome {
    if (!isOn()) return AnswerOutcome.OFF
    return try {
      val active = shown() ?: return AnswerOutcome.FAILED
      val posted = active.find { fingerprint(it.key) == answer.shownAs }
      when {
        posted == null -> AnswerOutcome.GONE
        !isAbout(answer, posted) -> AnswerOutcome.CHANGED
        else -> act(answer, posted)
      }
    } catch (failure: PendingIntent.CanceledException) {
      logFailure("passing on an answer", failure)
      AnswerOutcome.FAILED
    } catch (failure: RuntimeException) {
      logFailure("passing on an answer", failure)
      AnswerOutcome.FAILED
    }
  }

  private fun isAbout(answer: WaitingAnswer, posted: StatusBarNotification): Boolean {
    val current = when (val reading = reader.read(posted)) {
      null -> return false
      is NotificationReading.Whole -> listOf(reading.content)
      is NotificationReading.Chat -> reading.messages.map { it.content }
    }
    return if (answer.conversation.isEmpty()) {
      current.any { it.conversation.isEmpty() && it.title.isSameNameAs(answer.title) }
    } else {
      current.any { it.conversation.isSameNameAs(answer.conversation) }
    }
  }

  private fun act(answer: WaitingAnswer, posted: StatusBarNotification): AnswerOutcome {
    if (answer.button != null) {
      val button = buttonAction(posted.notification, answer.button) ?: return AnswerOutcome.CHANGED
      button.intent.send()
      return AnswerOutcome.DONE
    }
    val action = answerAction(posted.notification) ?: return AnswerOutcome.CHANGED
    val field = action.answerField ?: return AnswerOutcome.CHANGED
    val written = Intent().addFlags(Intent.FLAG_RECEIVER_FOREGROUND)
    val results = Bundle().apply { putCharSequence(field.resultKey, answer.text.orEmpty()) }
    RemoteInput.addResultsToIntent(arrayOf(field), written, results)
    RemoteInput.setResultsSource(written, RemoteInput.SOURCE_FREE_FORM_INPUT)
    action.intent.send(context, 0, written)
    return AnswerOutcome.DONE
  }
}

private val Action.intent: PendingIntent
  get() = checkNotNull(actionIntent)

private fun String.isSameNameAs(other: String): Boolean = comparable() == other.comparable()

private fun String.comparable(): String =
  Normalizer.normalize(replace(countAtTheEnd, "").trim(), Normalizer.Form.NFC).shortenedTo(LONGEST_TITLE)
