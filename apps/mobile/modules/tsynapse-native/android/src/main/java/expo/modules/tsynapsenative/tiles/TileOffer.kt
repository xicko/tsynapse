package expo.modules.tsynapsenative.tiles

import android.app.Activity
import android.app.StatusBarManager
import android.content.ComponentName
import android.graphics.drawable.Icon
import android.os.Build
import android.service.quicksettings.TileService
import androidx.annotation.RequiresApi
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlinx.coroutines.withContext
import kotlin.coroutines.resume

private const val BY_HAND = "by-hand"
internal const val THERE = "there"

internal suspend fun offerTile(activity: Activity?, tile: Class<out TileService>, label: Int, icon: Int): String =
  when {
    activity == null || Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU -> BY_HAND
    else -> withContext(Dispatchers.Main) { wordFor(ask(activity, tile, label, icon)) }
  }

@RequiresApi(Build.VERSION_CODES.TIRAMISU)
private suspend fun ask(activity: Activity, tile: Class<out TileService>, label: Int, icon: Int): Int =
  suspendCancellableCoroutine { waiting ->
    activity.getSystemService(StatusBarManager::class.java).requestAddTileService(
      ComponentName(activity, tile),
      activity.getString(label),
      Icon.createWithResource(activity, icon),
      activity.mainExecutor,
    ) { if (waiting.isActive) waiting.resume(it) }
  }

@RequiresApi(Build.VERSION_CODES.TIRAMISU)
internal fun wordFor(answer: Int): String = when (answer) {
  StatusBarManager.TILE_ADD_REQUEST_RESULT_TILE_ADDED,
  StatusBarManager.TILE_ADD_REQUEST_RESULT_TILE_ALREADY_ADDED,
  -> THERE

  StatusBarManager.TILE_ADD_REQUEST_RESULT_TILE_NOT_ADDED -> "not-added"

  else -> BY_HAND
}
