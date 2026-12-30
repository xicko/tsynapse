package expo.modules.tsynapsenative.camera

import android.content.Intent
import android.os.BatteryManager
import android.provider.MediaStore
import expo.modules.tsynapsenative.testing.context
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.shadows.ShadowLooper

@RunWith(RobolectricTestRunner::class)
class WhatPhotosWaitForTest {
  private var told = 0

  private fun tellBattery(level: Int, status: Int) {
    val state = Intent(Intent.ACTION_BATTERY_CHANGED)
      .putExtra(BatteryManager.EXTRA_LEVEL, level)
      .putExtra(BatteryManager.EXTRA_SCALE, 100)
      .putExtra(BatteryManager.EXTRA_STATUS, status)
    context.sendBroadcast(state)
    ShadowLooper.idleMainLooper()
  }

  @Test
  fun `hears of the charger and of new photos only as long as somebody looks`() {
    val page = CoroutineScope(Dispatchers.Unconfined).launch { whatPhotosWaitFor(context).collect { told += 1 } }
    tellBattery(80, BatteryManager.BATTERY_STATUS_DISCHARGING)
    val before = told
    tellBattery(79, BatteryManager.BATTERY_STATUS_DISCHARGING)
    assertEquals(before, told)
    tellBattery(79, BatteryManager.BATTERY_STATUS_CHARGING)
    assertEquals(before + 1, told)
    context.contentResolver.notifyChange(MediaStore.Video.Media.EXTERNAL_CONTENT_URI, null)
    ShadowLooper.idleMainLooper()
    assertEquals(before + 2, told)
    page.cancel()
    ShadowLooper.idleMainLooper()
    assertTrue(shadowOf(context.contentResolver).getContentObservers(MediaStore.Video.Media.EXTERNAL_CONTENT_URI).isEmpty())
  }
}
