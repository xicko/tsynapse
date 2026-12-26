package expo.modules.tsynapsenative.clipboard

import android.app.PendingIntent
import android.content.Intent
import android.service.quicksettings.Tile
import android.service.quicksettings.TileService
import androidx.core.service.quicksettings.PendingIntentActivityWrapper
import androidx.core.service.quicksettings.TileServiceCompat
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.Services

internal class SendTile : TileService() {
  override fun onTileAdded() {
    Services.of(this).settings.hasSendTile = true
  }

  override fun onTileRemoved() {
    Services.of(this).settings.hasSendTile = false
  }

  override fun onStartListening() {
    val tile = qsTile ?: return
    tile.label = getString(R.string.tsynapse_tile_send)
    tile.state = Tile.STATE_INACTIVE
    tile.updateTile()
  }

  override fun onClick() = if (isLocked) unlockAndRun(::open) else open()

  private fun open() {
    val window = Intent(this, SendCopied::class.java).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
    TileServiceCompat.startActivityAndCollapse(
      this,
      PendingIntentActivityWrapper(this, 0, window, PendingIntent.FLAG_UPDATE_CURRENT, false),
    )
  }
}
