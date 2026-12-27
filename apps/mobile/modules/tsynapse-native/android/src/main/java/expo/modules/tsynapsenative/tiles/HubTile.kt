package expo.modules.tsynapsenative.tiles

import android.app.PendingIntent
import android.os.Build
import android.service.quicksettings.Tile
import android.service.quicksettings.TileService
import androidx.core.service.quicksettings.PendingIntentActivityWrapper
import androidx.core.service.quicksettings.TileServiceCompat
import expo.modules.tsynapsenative.push.openedAt
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.launch

internal abstract class HubTile : TileService() {
  protected val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main.immediate)
  private var watching: Job? = null

  protected abstract suspend fun follow()

  protected abstract fun press()

  final override fun onStartListening() {
    watching?.cancel()
    watching = scope.launch { follow() }
  }

  final override fun onStopListening() {
    watching?.cancel()
  }

  final override fun onDestroy() {
    scope.cancel()
    super.onDestroy()
  }

  final override fun onClick() = if (isLocked) unlockAndRun(::press) else press()

  protected fun open(page: Map<String, String>) {
    val intent = openedAt(this, page) ?: return
    TileServiceCompat.startActivityAndCollapse(
      this,
      PendingIntentActivityWrapper(this, page.hashCode(), intent, PendingIntent.FLAG_UPDATE_CURRENT, false),
    )
  }

  protected fun draw(label: String, state: String, isActive: Boolean) {
    val tile = qsTile ?: return
    tile.label = label
    tile.state = if (isActive) Tile.STATE_ACTIVE else Tile.STATE_INACTIVE
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) tile.subtitle = state
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) tile.stateDescription = state
    tile.updateTile()
  }
}
