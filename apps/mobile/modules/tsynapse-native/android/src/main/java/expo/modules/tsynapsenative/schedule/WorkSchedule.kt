package expo.modules.tsynapsenative.schedule

import android.content.Context
import android.os.Build
import androidx.work.BackoffPolicy
import androidx.work.Constraints
import androidx.work.ExistingPeriodicWorkPolicy
import androidx.work.ExistingWorkPolicy
import androidx.work.ListenableWorker
import androidx.work.NetworkType
import androidx.work.OneTimeWorkRequest
import androidx.work.OutOfQuotaPolicy
import androidx.work.PeriodicWorkRequest
import androidx.work.WorkInfo
import androidx.work.WorkManager
import java.util.concurrent.TimeUnit

internal class WorkSchedule(context: Context) {
  private val work = WorkManager.getInstance(context)
  private val whenConnected = Constraints.Builder().setRequiredNetworkType(NetworkType.CONNECTED).build()

  fun start(connectionService: Boolean) {
    repeat(CLEANUP, PeriodicWorkRequest.Builder(CleanupWorker::class.java, 1, TimeUnit.HOURS))
    repeat(BATTERY, askingTheHub(BatteryWorker::class.java))
    if (connectionService) {
      repeat(CONNECTION, askingTheHub(ConnectionWorker::class.java))
    } else {
      work.cancelUniqueWork(CONNECTION)
    }
    once("$BATTERY-now", BatteryWorker::class.java)
    once("$CONNECTION-now", ConnectionWorker::class.java)
    deliver()
  }

  fun deliver() {
    val planned = work.getWorkInfosForUniqueWork(DELIVERY)
    val planUnlessWaiting = Runnable {
      val states = planned.get().map { it.state }
      val policy = if (WorkInfo.State.RUNNING in states) ExistingWorkPolicy.APPEND_OR_REPLACE else ExistingWorkPolicy.KEEP
      if (states.none { it in notStarted }) once(DELIVERY, DeliveryWorker::class.java, policy)
    }
    planned.addListener(planUnlessWaiting, Runnable::run)
  }

  fun deliverLate() {
    val request = OneTimeWorkRequest.Builder(LateDeliveryWorker::class.java)
      .setConstraints(whenConnected)
      .setInitialDelay(LATE_MINUTES, TimeUnit.MINUTES)
      .setBackoffCriteria(BackoffPolicy.LINEAR, LATE_MINUTES, TimeUnit.MINUTES)
      .build()
    work.enqueueUniqueWork(LATE_DELIVERY, ExistingWorkPolicy.KEEP, request)
  }

  fun lookForFiles() {
    val request = OneTimeWorkRequest.Builder(InboxWorker::class.java)
      .setConstraints(whenConnected)
      .setBackoffCriteria(BackoffPolicy.EXPONENTIAL, 10, TimeUnit.SECONDS)
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
      request.setExpedited(OutOfQuotaPolicy.RUN_AS_NON_EXPEDITED_WORK_REQUEST)
    }
    work.enqueueUniqueWork(INBOX, ExistingWorkPolicy.KEEP, request.build())
  }

  fun tellAboutGroupsLater() {
    val request = OneTimeWorkRequest.Builder(GroupNewsWorker::class.java)
      .setInitialDelay(MISSING_MINUTES, TimeUnit.MINUTES)
      .build()
    work.enqueueUniqueWork(GROUP_NEWS, ExistingWorkPolicy.REPLACE, request)
  }

  fun refreshWidgets() {
    val request = OneTimeWorkRequest.Builder(WidgetWorker::class.java)
      .setBackoffCriteria(BackoffPolicy.EXPONENTIAL, 10, TimeUnit.SECONDS)
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
      request.setExpedited(OutOfQuotaPolicy.RUN_AS_NON_EXPEDITED_WORK_REQUEST)
    }
    work.enqueueUniqueWork(WIDGETS, ExistingWorkPolicy.REPLACE, request.build())
  }

  fun refreshWidgetsLater(delayMillis: Long) {
    val request = OneTimeWorkRequest.Builder(WidgetWorker::class.java)
      .setInitialDelay(delayMillis, TimeUnit.MILLISECONDS)
      .build()
    work.enqueueUniqueWork(LATE_WIDGETS, ExistingWorkPolicy.REPLACE, request)
  }

  fun watchAdbPort(watching: Boolean) {
    if (watching) {
      repeat(ADB_PORT, PeriodicWorkRequest.Builder(AdbPortWorker::class.java, 15, TimeUnit.MINUTES))
    } else {
      work.cancelUniqueWork(ADB_PORT)
    }
  }

  private fun askingTheHub(worker: Class<out ListenableWorker>) =
    PeriodicWorkRequest.Builder(worker, 15, TimeUnit.MINUTES).setConstraints(whenConnected)

  private fun repeat(name: String, request: PeriodicWorkRequest.Builder) {
    work.enqueueUniquePeriodicWork(name, ExistingPeriodicWorkPolicy.UPDATE, request.build())
  }

  private fun once(
    name: String,
    worker: Class<out ListenableWorker>,
    policy: ExistingWorkPolicy = ExistingWorkPolicy.KEEP,
  ) {
    val request = OneTimeWorkRequest.Builder(worker)
      .setConstraints(whenConnected)
      .setBackoffCriteria(BackoffPolicy.EXPONENTIAL, 10, TimeUnit.SECONDS)
      .build()
    work.enqueueUniqueWork(name, policy, request)
  }

  companion object {
    const val BATTERY = "battery"
    const val CONNECTION = "connection"
    const val DELIVERY = "delivery"
    const val LATE_DELIVERY = "late-delivery"
    const val LATE_MINUTES = 5L
    const val CLEANUP = "cleanup"
    const val INBOX = "inbox"
    const val GROUP_NEWS = "group-news"
    const val MISSING_MINUTES = 10L
    const val ADB_PORT = "adb-port"
    const val WIDGETS = "widgets"
    const val LATE_WIDGETS = "late-widgets"
    val notStarted = setOf(WorkInfo.State.ENQUEUED, WorkInfo.State.BLOCKED)
  }
}
