package expo.modules.tsynapsenative.schedule

import android.content.Context
import androidx.work.WorkerParameters
import expo.modules.tsynapsenative.Services

internal class ScreenshotWatchWorker(context: Context, parameters: WorkerParameters) :
  ServiceWorker(context, parameters) {

  override suspend fun run(services: Services): Boolean {
    services.screenshots.look()
    return true
  }
}

internal class ScreenshotWorker(context: Context, parameters: WorkerParameters) : ServiceWorker(context, parameters) {
  override suspend fun run(services: Services): Boolean = services.screenshots.sendNew()
}
