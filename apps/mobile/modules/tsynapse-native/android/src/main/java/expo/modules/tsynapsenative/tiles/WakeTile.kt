package expo.modules.tsynapsenative.tiles

import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.Services
import kotlinx.coroutines.CoroutineStart
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.launch

internal class WakeTile : HubTile() {
  private val starting = scope.async(Dispatchers.IO, CoroutineStart.LAZY) { Services.of(this@WakeTile).waker }

  override suspend fun follow() = coroutineScope {
    val waker = starting.await()
    launch { waker.face.collect(::draw) }
    launch(Dispatchers.IO) { waker.follow() }
    Unit
  }

  override fun press() {
    scope.launch {
      val waker = starting.await()
      val face = waker.face.value
      when {
        face.canWake -> waker.wake()
        face.look != WakeLook.WAKING -> open(pageOf(waker.chosen))
      }
    }
  }

  private fun pageOf(computer: TileTarget?) =
    mapOf("category" to "devices") + listOfNotNull(computer?.let { "deviceId" to it.id })

  private fun draw(face: WakeFace) =
    draw(face.name ?: getString(R.string.tsynapse_tile_wake), getString(face.look.text), isActive = face.look == WakeLook.ON)
}

internal val WakeLook.text: Int
  get() = when (this) {
    WakeLook.NO_HUB -> R.string.tsynapse_tile_no_hub
    WakeLook.NOBODY_CHOSEN -> R.string.tsynapse_tile_choose
    WakeLook.ASKING -> R.string.tsynapse_tile_asking
    WakeLook.ON -> R.string.tsynapse_tile_on
    WakeLook.OFF -> R.string.tsynapse_tile_off
    WakeLook.WAKING -> R.string.tsynapse_tile_waking
    WakeLook.DID_NOT_WAKE -> R.string.tsynapse_tile_did_not_wake
    WakeLook.CANNOT_WAKE -> R.string.tsynapse_tile_cannot_wake
    WakeLook.HUB_AWAY -> R.string.tsynapse_tile_hub_away
  }
