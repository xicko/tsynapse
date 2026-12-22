package expo.modules.tsynapsenative.schedule

import android.content.Context
import androidx.work.CoroutineWorker
import androidx.work.WorkerParameters
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.storage.Connection
import kotlinx.coroutines.CancellationException

private const val MOST_ATTEMPTS = 6

internal abstract class ServiceWorker(context: Context, parameters: WorkerParameters) :
  CoroutineWorker(context, parameters) {

  protected abstract suspend fun run(services: Services): Boolean

  final override suspend fun doWork(): Result {
    val done = try {
      run(Services.of(applicationContext))
    } catch (cancelled: CancellationException) {
      throw cancelled
    } catch (failure: RuntimeException) {
      logFailure(javaClass.simpleName, failure)
      false
    }
    return if (done || runAttemptCount + 1 >= MOST_ATTEMPTS) Result.success() else Result.retry()
  }
}

internal class BatteryWorker(context: Context, parameters: WorkerParameters) : ServiceWorker(context, parameters) {
  override suspend fun run(services: Services): Boolean {
    val reached = services.battery.report()
    if (reached) services.deliver()
    return reached
  }
}

internal class ConnectionWorker(context: Context, parameters: WorkerParameters) : ServiceWorker(context, parameters) {
  override suspend fun run(services: Services): Boolean {
    if (services.watch.check() == Connection.OK) services.deliver()
    return true
  }
}

internal class CleanupWorker(context: Context, parameters: WorkerParameters) : ServiceWorker(context, parameters) {
  override suspend fun run(services: Services): Boolean {
    services.outbox.dropExpired()
    return true
  }
}

internal class AdbPortWorker(context: Context, parameters: WorkerParameters) : ServiceWorker(context, parameters) {
  override suspend fun run(services: Services): Boolean {
    services.portWatch.check()
    return true
  }
}

internal class DeliveryWorker(context: Context, parameters: WorkerParameters) : ServiceWorker(context, parameters) {
  override suspend fun run(services: Services): Boolean = services.deliver()
}
