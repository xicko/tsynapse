package expo.modules.tsynapsenative.clipboard

import expo.modules.tsynapsenative.CardActivity
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.hub.HubReply
import kotlinx.coroutines.launch

private const val MOST_BYTES = 100 * 1024

internal abstract class SendingActivity : CardActivity() {
  private var isSending = false
  private var isLeft = false

  override fun onStop() {
    super.onStop()
    isLeft = true
    if (!isSending) finish()
  }

  protected fun send(copied: Copied?) {
    scope.launch {
      when {
        services.settings.hubUrl == null -> fail(R.string.tsynapse_widget_no_hub)

        copied == null -> fail(R.string.tsynapse_send_nothing)

        copied.isCut -> fail(R.string.tsynapse_send_cut)

        copied.text.toByteArray().size > MOST_BYTES -> fail(R.string.tsynapse_send_too_long)

        else -> {
          waitUntilAllowed(copied.text)
          if (copied.isSensitive) askAndSend(copied.text) else sendUnlessHeld(copied.text)
        }
      }
    }
  }

  protected open suspend fun waitUntilAllowed(text: String) = Unit

  private suspend fun sendUnlessHeld(text: String) {
    val reply = share(text, isSensitive = false)
    if (reply is HubReply.Refused && reply.isHeld) askAndSend(text) else tell(reply, R.string.tsynapse_send_done)
  }

  private suspend fun askAndSend(text: String) {
    waitForYes(getString(R.string.tsynapse_send_held), getString(R.string.tsynapse_send_this_one))
    tell(share(text, isSensitive = true), R.string.tsynapse_send_done_sensitive)
  }

  private suspend fun share(text: String, isSensitive: Boolean): HubReply<Unit> {
    say(getString(R.string.tsynapse_send_working), isWorking = true)
    isSending = true
    val reply = services.clipboard.clips.share(text, isSensitive)
    isSending = false
    if (isLeft) finish()
    return reply
  }

  private suspend fun tell(reply: HubReply<Unit>, done: Int) = when (reply) {
    is HubReply.Given -> end(getString(done), isDone = true)
    is HubReply.Refused -> end(reply.detail ?: getString(R.string.tsynapse_send_refused), isDone = false)
    HubReply.Away -> fail(R.string.tsynapse_tag_away)
  }

  private suspend fun fail(reason: Int) = end(getString(reason), isDone = false)
}
