package expo.modules.tsynapsenative.update

import android.content.Context
import android.media.AudioManager
import expo.modules.kotlin.exception.Exceptions
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.SystemScreens
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

private const val CHANGED = "onChanged"
private const val BETWEEN_CHANGES = 300L

class UpdatesModule : Module() {
  private val context: Context
    get() = appContext.reactContext?.applicationContext ?: throw Exceptions.ReactContextLost()

  private val updates: Updates
    get() = Services.of(context).updates

  private var watching: Job? = null

  override fun definition() = ModuleDefinition {
    Name("TsynapseUpdates")

    Events(CHANGED)

    OnStartObserving { watch() }
    OnStopObserving { stopWatching() }
    OnDestroy { stopWatching() }

    AsyncFunction("read") { state() }
    Function("look") { updates.look() }
    Function("installNow") { updates.installNow() }
    Function("later") { updates.later() }
    Function("setByItself") { enabled: Boolean -> updates.isByItself = enabled }
    Function("setUnfinishedWork") { unfinished: Boolean -> Services.of(context).rest.hasUnfinishedWork = unfinished }
    Function("pageFailed") { Services.of(context).failures.pageFailed() }
    Function("appFailed") {
      Services.of(context).failures.pageFailed()
      updates.offerRepair()
    }
    Function("isOnCall") { context.getSystemService(AudioManager::class.java).mode != AudioManager.MODE_NORMAL }
    Function("openInstallPermission") { SystemScreens(context).openInstallPermission() }
  }

  private fun state(): Map<String, Any?> = updates.view.value.toMap() + mapOf(
    "versionName" to updates.installed().versionName,
    "byItself" to updates.isByItself,
    "mayInstall" to updates.mayInstall,
    "tookMillis" to updates.lastTook?.toDouble(),
    "putOffAt" to updates.putOffAt?.toDouble(),
    "needsWifi" to updates.needsWifi,
  )

  @Synchronized
  private fun watch() {
    if (watching?.isActive == true) return
    val views = updates.view
    watching = appContext.backgroundCoroutineScope.launch {
      views.collect {
        sendEvent(CHANGED, state())
        delay(BETWEEN_CHANGES)
      }
    }
  }

  @Synchronized
  private fun stopWatching() {
    watching?.cancel()
    watching = null
  }
}
