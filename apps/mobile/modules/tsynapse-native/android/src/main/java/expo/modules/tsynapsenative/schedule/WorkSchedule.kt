package expo.modules.tsynapsenative.schedule

import android.content.Context
import androidx.work.BackoffPolicy
import androidx.work.Constraints
import androidx.work.ExistingPeriodicWorkPolicy
import androidx.work.ExistingWorkPolicy
import androidx.work.ListenableWorker
import androidx.work.NetworkType
import androidx.work.OneTimeWorkRequest
import androidx.work.PeriodicWorkRequest
import androidx.work.WorkManager
import java.util.concurrent.TimeUnit

internal class WorkSchedule(context: Context) {
  private val work = WorkManager.getInstance(context)
  private val whenConnected = Constraints.Builder().setRequiredNetworkType(NetworkType.CONNECTED).build()

  fun start(connectionService: Boolean) {
    repeat(BATTERY, BatteryWorker::class.java)
    if (connectionService) repeat(CONNECTION, ConnectionWorker::class.java) else work.cancelUniqueWork(CONNECTION)
    once("$BATTERY-now", BatteryWorker::class.java)
    once("$CONNECTION-now", ConnectionWorker::class.java)
    deliver()
  }

  fun deliver() = once(DELIVERY, DeliveryWorker::class.java)

  private fun repeat(name: String, worker: Class<out ListenableWorker>) {
    val request = PeriodicWorkRequest.Builder(worker, 15, TimeUnit.MINUTES).setConstraints(whenConnected).build()
    work.enqueueUniquePeriodicWork(name, ExistingPeriodicWorkPolicy.UPDATE, request)
  }

  private fun once(name: String, worker: Class<out ListenableWorker>) {
    val request = OneTimeWorkRequest.Builder(worker)
      .setConstraints(whenConnected)
      .setBackoffCriteria(BackoffPolicy.EXPONENTIAL, 10, TimeUnit.SECONDS)
      .build()
    work.enqueueUniqueWork(name, ExistingWorkPolicy.KEEP, request)
  }

  companion object {
    const val BATTERY = "battery"
    const val CONNECTION = "connection"
    const val DELIVERY = "delivery"
  }
}
