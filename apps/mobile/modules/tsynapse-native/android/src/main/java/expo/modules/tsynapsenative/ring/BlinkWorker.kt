package expo.modules.tsynapsenative.ring

import android.content.Context
import android.hardware.camera2.CameraAccessException
import android.hardware.camera2.CameraCharacteristics
import android.hardware.camera2.CameraManager
import androidx.work.CoroutineWorker
import androidx.work.Data
import androidx.work.WorkerParameters
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.push.MessageShade
import kotlinx.coroutines.delay
import kotlinx.coroutines.withTimeoutOrNull

private const val KEY = "key"
private const val HALF_A_BLINK = 350L
private const val LONGEST = 3 * 60_000L

internal fun blinksFor(key: String): Data = Data.Builder().putString(KEY, key).build()

internal class BlinkWorker(context: Context, parameters: WorkerParameters) : CoroutineWorker(context, parameters) {
  override suspend fun doWork(): Result {
    val key = inputData.getString(KEY) ?: return Result.failure()
    try {
      val cameras = applicationContext.getSystemService(CameraManager::class.java)
      val light = cameras.cameraIdList.firstOrNull(cameras::hasLight) ?: return Result.success()
      withTimeoutOrNull(LONGEST) { cameras.blink(light) { MessageShade(applicationContext).shows(key) } }
    } catch (failure: CameraAccessException) {
      logFailure("blinking", failure)
    }
    return Result.success()
  }
}

private fun CameraManager.hasLight(camera: String): Boolean =
  getCameraCharacteristics(camera).get(CameraCharacteristics.FLASH_INFO_AVAILABLE) == true

private suspend fun CameraManager.blink(camera: String, goesOn: () -> Boolean) {
  try {
    while (goesOn()) {
      setTorchMode(camera, true)
      delay(HALF_A_BLINK)
      setTorchMode(camera, false)
      delay(HALF_A_BLINK)
    }
  } finally {
    setTorchMode(camera, false)
  }
}
