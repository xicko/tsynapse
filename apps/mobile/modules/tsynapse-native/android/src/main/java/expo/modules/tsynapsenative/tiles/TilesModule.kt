package expo.modules.tsynapsenative.tiles

import android.app.StatusBarManager
import android.content.ComponentName
import android.content.Context
import android.graphics.drawable.Icon
import android.os.Build
import androidx.annotation.RequiresApi
import expo.modules.kotlin.exception.Exceptions
import expo.modules.kotlin.functions.Coroutine
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.Services
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlinx.coroutines.withContext
import kotlin.coroutines.resume

private const val BY_HAND = "by-hand"

class TilesModule : Module() {
  private val context: Context
    get() = appContext.reactContext?.applicationContext ?: throw Exceptions.ReactContextLost()

  private val waker: Waker
    get() = Services.of(context).waker

  override fun definition() = ModuleDefinition {
    Name("TsynapseTiles")

    Function("chosen") { waker.chosen?.id }

    AsyncFunction("choose") Coroutine { id: String, name: String ->
      waker.choose(Chosen(id, name))
      if (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU) BY_HAND else withContext(Dispatchers.Main) { offer() }
    }
  }

  @RequiresApi(Build.VERSION_CODES.TIRAMISU)
  private suspend fun offer(): String {
    val activity = appContext.currentActivity ?: return BY_HAND
    val answer = suspendCancellableCoroutine { waiting ->
      activity.getSystemService(StatusBarManager::class.java).requestAddTileService(
        ComponentName(activity, WakeTile::class.java),
        activity.getString(R.string.tsynapse_tile_wake),
        Icon.createWithResource(activity, R.drawable.tsynapse_tile_wake),
        activity.mainExecutor,
      ) { if (waiting.isActive) waiting.resume(it) }
    }
    return wordFor(answer)
  }
}

@RequiresApi(Build.VERSION_CODES.TIRAMISU)
internal fun wordFor(answer: Int): String = when (answer) {
  StatusBarManager.TILE_ADD_REQUEST_RESULT_TILE_ADDED,
  StatusBarManager.TILE_ADD_REQUEST_RESULT_TILE_ALREADY_ADDED,
  -> "there"
  StatusBarManager.TILE_ADD_REQUEST_RESULT_TILE_NOT_ADDED -> "not-added"
  else -> BY_HAND
}
