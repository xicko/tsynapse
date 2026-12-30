package expo.modules.tsynapsenative.schedule

import android.content.Context
import androidx.work.WorkerParameters
import expo.modules.tsynapsenative.Services

internal class CameraWatchWorker(context: Context, parameters: WorkerParameters) : ServiceWorker(context, parameters) {
  override suspend fun run(services: Services): Boolean {
    services.cameraPhotos.look()
    return true
  }
}

internal class CameraWorker(context: Context, parameters: WorkerParameters) : ServiceWorker(context, parameters) {
  override suspend fun run(services: Services): Boolean = services.cameraPhotos.sendNew()
}
