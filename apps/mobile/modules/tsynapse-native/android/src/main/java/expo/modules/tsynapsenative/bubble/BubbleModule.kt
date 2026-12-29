package expo.modules.tsynapsenative.bubble

import android.content.Context
import expo.modules.kotlin.exception.Exceptions
import expo.modules.kotlin.functions.Coroutine
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.SystemScreens
import expo.modules.tsynapsenative.push.MessageShade
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.withContext

private const val LOCK_ASKED = "onLockAsked"
private const val PRESSED_NOTICE_LEAVES = 500L

class BubbleModule : Module() {
  private val context: Context
    get() = appContext.reactContext?.applicationContext ?: throw Exceptions.ReactContextLost()

  private val services: Services
    get() = Services.of(context)

  private val tellLock: () -> Unit = { sendEvent(LOCK_ASKED) }

  override fun definition() = ModuleDefinition {
    Name("TsynapseBubbles")

    Events(LOCK_ASKED)

    OnStartObserving(LOCK_ASKED) { services.appLock.listeners += tellLock }
    OnStopObserving(LOCK_ASKED) { services.appLock.listeners -= tellLock }
    OnDestroy { services.appLock.listeners -= tellLock }

    Function("isSupported") { services.bubbles.isSupported }

    AsyncFunction("open") Coroutine { sessionId: String, title: String ->
      withContext(Dispatchers.IO) {
        services.appLock.ownerIsInTheApp()
        services.bubbles.open(sessionId, title).value
      }
    }

    AsyncFunction("remove") Coroutine { sessionId: String, withDraft: Boolean ->
      withContext(Dispatchers.IO) { services.bubbles.remove(sessionId, withDraft) }
    }

    AsyncFunction("unsentAnswers") Coroutine { ->
      withContext(Dispatchers.IO) { unsentAnswers().map(Unsent::toMap) }
    }

    Function("takeAnswer") { name: String, text: String -> services.answers.take(name, text) }

    Function("openSettings") {
      services.bubbles.waitForSettings()
      SystemScreens(context).openBubbleSettings()
    }

    Function("useLock") { minutes: Int? ->
      services.appLock.use(minutes)
      services.widgets.paint()
    }

    Function("takeLockRequest") { services.appLock.takeRequest() }
  }

  private suspend fun unsentAnswers(): List<Unsent> {
    val shade = MessageShade(context)
    val leadsBack = { unsent: Unsent -> unsent.isLatest && shade.sendsAgain(unsent.place.messageKey) }
    val unsent = services.answers.unsentInShade()
    if (unsent.any(leadsBack)) delay(PRESSED_NOTICE_LEAVES)
    return unsent.filterNot(leadsBack)
  }
}

private fun Unsent.toMap(): Map<String, String?> = mapOf("name" to name, "text" to text, "key" to key) + when (place) {
  is AnswerPlace -> mapOf("sessionId" to place.sessionId)
  is ChatPlace -> mapOf("chatWith" to place.message.chatWith)
}
