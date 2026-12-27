package expo.modules.tsynapsenative.bubble

import android.content.Context
import expo.modules.kotlin.exception.Exceptions
import expo.modules.kotlin.functions.Coroutine
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.SystemScreens
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

class BubbleModule : Module() {
  private val context: Context
    get() = appContext.reactContext?.applicationContext ?: throw Exceptions.ReactContextLost()

  private val services: Services
    get() = Services.of(context)

  override fun definition() = ModuleDefinition {
    Name("TsynapseBubbles")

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

    Function("openSettings") {
      services.bubbles.waitForSettings()
      SystemScreens(context).openBubbleSettings()
    }

    Function("useLock") { minutes: Int? ->
      services.appLock.use(minutes)
      services.widgets.paint()
    }
  }
}
