package expo.modules.tsynapsenative.tiles

import android.app.PendingIntent
import android.os.Build
import android.service.quicksettings.Tile
import android.service.quicksettings.TileService
import androidx.core.service.quicksettings.PendingIntentActivityWrapper
import androidx.core.service.quicksettings.TileServiceCompat
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.push.openedAt
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.CoroutineStart
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.async
import kotlinx.coroutines.cancel
import kotlinx.coroutines.launch

internal class WakeTile : TileService() {
  private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main.immediate)
  private val starting = scope.async(Dispatchers.IO, CoroutineStart.LAZY) { Services.of(this@WakeTile).waker }
  private var watching: Job? = null

  override fun onStartListening() {
    watching?.cancel()
    watching = scope.launch {
      val waker = starting.await()
      launch { waker.face.collect(::draw) }
      launch(Dispatchers.IO) { waker.follow() }
    }
  }

  override fun onStopListening() {
    watching?.cancel()
  }

  override fun onDestroy() {
    scope.cancel()
    super.onDestroy()
  }

  override fun onClick() = if (isLocked) unlockAndRun(::press) else press()

  private fun press() {
    scope.launch {
      val waker = starting.await()
      val face = waker.face.value
      when {
        face.canWake -> waker.wake()
        face.look != Look.WAKING -> open(waker.chosen)
      }
    }
  }

  private fun open(computer: Chosen?) {
    val page = mapOf("category" to "devices") + listOfNotNull(computer?.let { "deviceId" to it.id })
    val intent = openedAt(this, page) ?: return
    TileServiceCompat.startActivityAndCollapse(
      this,
      PendingIntentActivityWrapper(this, page.hashCode(), intent, PendingIntent.FLAG_UPDATE_CURRENT, false),
    )
  }

  private fun draw(face: Face) {
    val tile = qsTile ?: return
    val state = getString(face.look.text)
    tile.label = face.name ?: getString(R.string.tsynapse_tile_wake)
    tile.state = if (face.look == Look.ON) Tile.STATE_ACTIVE else Tile.STATE_INACTIVE
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) tile.subtitle = state
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) tile.stateDescription = state
    tile.updateTile()
  }
}

internal val Look.text: Int
  get() = when (this) {
    Look.NO_HUB -> R.string.tsynapse_tile_no_hub
    Look.NOBODY_CHOSEN -> R.string.tsynapse_tile_choose
    Look.ASKING -> R.string.tsynapse_tile_asking
    Look.ON -> R.string.tsynapse_tile_on
    Look.OFF -> R.string.tsynapse_tile_off
    Look.WAKING -> R.string.tsynapse_tile_waking
    Look.DID_NOT_WAKE -> R.string.tsynapse_tile_did_not_wake
    Look.CANNOT_WAKE -> R.string.tsynapse_tile_cannot_wake
    Look.HUB_AWAY -> R.string.tsynapse_tile_hub_away
  }
