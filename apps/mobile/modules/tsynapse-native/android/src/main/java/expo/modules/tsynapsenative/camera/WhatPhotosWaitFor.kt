package expo.modules.tsynapsenative.camera

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.database.ContentObserver
import android.provider.MediaStore
import androidx.core.content.ContextCompat
import expo.modules.tsynapsenative.battery.Battery
import kotlinx.coroutines.channels.awaitClose
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.callbackFlow

internal fun whatPhotosWaitFor(context: Context): Flow<Unit> = callbackFlow {
  val media = object : ContentObserver(null) {
    override fun onChange(selfChange: Boolean) {
      trySend(Unit)
    }
  }
  val battery = object : BroadcastReceiver() {
    private var wasCharging: Boolean? = null

    override fun onReceive(context: Context, state: Intent) {
      val isCharging = Battery.read(state, now = 0)?.charging
      if (isCharging != wasCharging) trySend(Unit)
      wasCharging = isCharging
    }
  }
  for (collection in listOf(MediaStore.Images.Media.EXTERNAL_CONTENT_URI, MediaStore.Video.Media.EXTERNAL_CONTENT_URI)) {
    context.contentResolver.registerContentObserver(collection, true, media)
  }
  ContextCompat.registerReceiver(context, battery, IntentFilter(Intent.ACTION_BATTERY_CHANGED), ContextCompat.RECEIVER_NOT_EXPORTED)
  awaitClose {
    context.contentResolver.unregisterContentObserver(media)
    context.unregisterReceiver(battery)
  }
}
