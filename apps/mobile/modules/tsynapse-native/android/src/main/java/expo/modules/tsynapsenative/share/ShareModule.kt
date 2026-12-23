package expo.modules.tsynapsenative.share

import android.content.Context
import android.provider.Settings
import expo.modules.kotlin.exception.Exceptions
import expo.modules.kotlin.functions.Coroutine
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import expo.modules.tsynapsenative.Services
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import java.util.concurrent.ConcurrentLinkedQueue

private const val SHARED = "onShared"

class ShareModule : Module() {
  private val context: Context
    get() = appContext.reactContext?.applicationContext ?: throw Exceptions.ReactContextLost()

  private val waiting = ConcurrentLinkedQueue<Shared>()

  override fun definition() = ModuleDefinition {
    Name("TsynapseShare")

    Events(SHARED)

    OnNewIntent { intent ->
      takeShared(context, intent)?.let {
        waiting += it
        sendEvent(SHARED)
      }
    }

    AsyncFunction("take") Coroutine { ->
      (startedTheApp() ?: waiting.poll())?.let { withContext(Dispatchers.IO) { describe(it) } }
    }
  }

  private fun startedTheApp(): Shared? {
    val activity = appContext.currentActivity ?: return null
    val shared = takeShared(context, activity.intent) ?: return null
    val starts = Settings.Global.getInt(context.contentResolver, Settings.Global.BOOT_COUNT, 0)
    val isNew = Services.of(context).settings.rememberShare("$starts ${activity.taskId} ${shared.hashCode()}")
    return shared.takeIf { isNew }
  }

  private fun describe(shared: Shared): Map<String, Any?> {
    val files = shared.files.mapNotNull(Services.of(context).transfers.held::pickUp)
    return mapOf(
      "files" to files,
      "leftOut" to shared.refused + shared.files.size - files.size,
      "text" to shared.text,
    )
  }
}
