package expo.modules.tsynapsenative.wireless

import android.content.Context
import androidx.work.Constraints
import androidx.work.ExistingPeriodicWorkPolicy
import androidx.work.ExistingWorkPolicy
import androidx.work.NetworkType
import androidx.work.OneTimeWorkRequest
import androidx.work.PeriodicWorkRequest
import androidx.work.WorkManager
import androidx.work.WorkerParameters
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.schedule.ServiceWorker
import java.util.concurrent.TimeUnit

internal class AdbReportWorker(context: Context, parameters: WorkerParameters) : ServiceWorker(context, parameters) {
  override suspend fun run(services: Services): Boolean {
    services.adbReporter.report()
    return true
  }
}

internal class AdbReportSchedule(context: Context) {
  private val work = WorkManager.getInstance(context)
  private val whenConnected = Constraints.Builder().setRequiredNetworkType(NetworkType.CONNECTED).build()

  fun start() {
    val request = PeriodicWorkRequest.Builder(AdbReportWorker::class.java, 15, TimeUnit.MINUTES)
      .setConstraints(whenConnected)
      .build()
    work.enqueueUniquePeriodicWork(REPORT, ExistingPeriodicWorkPolicy.UPDATE, request)
    now()
  }

  fun now() {
    val request = OneTimeWorkRequest.Builder(AdbReportWorker::class.java).setConstraints(whenConnected).build()
    work.enqueueUniqueWork("$REPORT-now", ExistingWorkPolicy.REPLACE, request)
  }

  companion object {
    const val REPORT = "adb-report"
  }
}
