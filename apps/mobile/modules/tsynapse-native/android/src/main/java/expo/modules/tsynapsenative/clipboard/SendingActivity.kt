package expo.modules.tsynapsenative.clipboard

import expo.modules.tsynapsenative.CardActivity
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.hub.HubReply
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

internal const val MOST_BYTES = 100 * 1024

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

  protected fun sendPicture(picture: CopiedPicture) {
    scope.launch {
      if (services.settings.hubUrl == null) return@launch fail(R.string.tsynapse_widget_no_hub)
      if (picture.isSensitive) return@launch fail(R.string.tsynapse_send_picture_marked)
      val content = withContext(Dispatchers.IO) { readPicture(this@SendingActivity, picture.address) }
      when {
        content == null -> fail(R.string.tsynapse_send_nothing)
        content.size > LARGEST_PICTURE -> fail(R.string.tsynapse_send_picture_too_large)
        else -> tell(sending { services.clipboard.clips.sharePicture(content) }, R.string.tsynapse_send_done)
      }
    }
  }

  protected open suspend fun waitUntilAllowed(text: String) = Unit

  private suspend fun sendUnlessHeld(text: String) {
    val reply = sending { services.clipboard.clips.share(text, isSensitive = false) }
    if (reply is HubReply.Refused && reply.isHeld) askAndSend(text) else tell(reply, R.string.tsynapse_send_done)
  }

  private suspend fun askAndSend(text: String) {
    waitForYes(getString(R.string.tsynapse_send_held), getString(R.string.tsynapse_send_this_one))
    tell(sending { services.clipboard.clips.share(text, isSensitive = true) }, R.string.tsynapse_send_done_sensitive)
  }

  private suspend fun sending(share: suspend () -> HubReply<Unit>): HubReply<Unit> {
    say(getString(R.string.tsynapse_send_working), isWorking = true)
    isSending = true
    val reply = share()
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
