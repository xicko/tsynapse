package expo.modules.tsynapsenative.schedule

import android.content.Context
import android.os.Build
import android.provider.MediaStore
import androidx.work.BackoffPolicy
import androidx.work.Constraints
import androidx.work.Data
import androidx.work.ExistingPeriodicWorkPolicy
import androidx.work.ExistingWorkPolicy
import androidx.work.ListenableWorker
import androidx.work.NetworkType
import androidx.work.OneTimeWorkRequest
import androidx.work.OutOfQuotaPolicy
import androidx.work.PeriodicWorkRequest
import androidx.work.WorkInfo
import androidx.work.WorkManager
import expo.modules.tsynapsenative.camera.CameraWatch
import expo.modules.tsynapsenative.explorer.ExplorerWorker
import expo.modules.tsynapsenative.ring.BlinkWorker
import expo.modules.tsynapsenative.ring.blinksFor
import expo.modules.tsynapsenative.screenshots.ScreenshotWatch
import expo.modules.tsynapsenative.update.LEFT_ALONE_MINUTES
import expo.modules.tsynapsenative.update.UpdatePlans
import java.util.concurrent.TimeUnit

internal class WorkSchedule(context: Context) :
  UpdatePlans,
  ScreenshotWatch,
  CameraWatch {
  private val work = WorkManager.getInstance(context)
  private val whenConnected = Constraints.Builder().setRequiredNetworkType(NetworkType.CONNECTED).build()
  private val whenPicturesChange = Constraints.Builder()
    .addContentUriTrigger(MediaStore.Images.Media.EXTERNAL_CONTENT_URI, true)
    .setTriggerContentUpdateDelay(1, TimeUnit.SECONDS)
    .setTriggerContentMaxDelay(10, TimeUnit.SECONDS)
    .build()
  private val whenPhotosArrive = Constraints.Builder()
    .addContentUriTrigger(MediaStore.Images.Media.EXTERNAL_CONTENT_URI, true)
    .addContentUriTrigger(MediaStore.Video.Media.EXTERNAL_CONTENT_URI, true)
    .setTriggerContentUpdateDelay(15, TimeUnit.SECONDS)
    .setTriggerContentMaxDelay(2, TimeUnit.MINUTES)
    .build()

  fun start(connectionService: Boolean) {
    repeat(CLEANUP, PeriodicWorkRequest.Builder(CleanupWorker::class.java, 1, TimeUnit.HOURS))
    repeat(BATTERY, askingTheHub(BatteryWorker::class.java))
    repeat(UPDATE, PeriodicWorkRequest.Builder(UpdateWorker::class.java, 1, TimeUnit.HOURS).setConstraints(whenConnected))
    if (connectionService) {
      repeat(CONNECTION, askingTheHub(ConnectionWorker::class.java))
    } else {
      work.cancelUniqueWork(CONNECTION)
    }
    once("$BATTERY-now", BatteryWorker::class.java)
    once("$CONNECTION-now", ConnectionWorker::class.java)
    deliver()
  }

  fun deliver() = onceMore(DELIVERY, DeliveryWorker::class.java, whenConnected)

  override fun watchScreenshots(watching: Boolean) {
    if (watching) return onceMore(SCREENSHOT_WATCH, ScreenshotWatchWorker::class.java, whenPicturesChange)
    listOf(SCREENSHOT_WATCH, SCREENSHOTS).forEach(work::cancelUniqueWork)
  }

  fun workOnFiles() = onceMore(FILES, ExplorerWorker::class.java, Constraints.NONE)

  override fun sendScreenshots() = onceMore(SCREENSHOTS, ScreenshotWorker::class.java, whenConnected)

  override fun watchCamera(watching: Boolean) {
    if (watching) return onceMore(CAMERA_WATCH, CameraWatchWorker::class.java, whenPhotosArrive)
    work.cancelUniqueWork(CAMERA_WATCH)
  }

  override fun sendPhotos(onlyCharging: Boolean) {
    val conditions = Constraints.Builder().setRequiredNetworkType(NetworkType.UNMETERED).setRequiresCharging(onlyCharging).build()
    onceMore(CAMERA, CameraWorker::class.java, conditions)
  }

  override fun stopSendingPhotos() {
    work.cancelUniqueWork(CAMERA)
  }

  private fun onceMore(name: String, worker: Class<out ListenableWorker>, constraints: Constraints) {
    val planned = work.getWorkInfosForUniqueWork(name)
    val planUnlessWaiting = Runnable {
      val states = planned.get().map { it.state }
      val policy = if (WorkInfo.State.RUNNING in states) ExistingWorkPolicy.APPEND_OR_REPLACE else ExistingWorkPolicy.KEEP
      if (states.none { it in notStarted }) once(name, worker, policy, constraints)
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

  fun lookForTheHub(inSeconds: Long) {
    if (inSeconds == 0L) return atOnce(EARLY_CONNECTION, EarlyConnectionWorker::class.java, ExistingWorkPolicy.KEEP)
    val request = OneTimeWorkRequest.Builder(EarlyConnectionWorker::class.java)
      .setConstraints(whenConnected)
      .setInitialDelay(inSeconds, TimeUnit.SECONDS)
      .build()
    work.enqueueUniqueWork(EARLY_CONNECTION, ExistingWorkPolicy.KEEP, request)
  }

  fun lookForFiles() = atOnce(INBOX, InboxWorker::class.java, ExistingWorkPolicy.KEEP)

  fun takeCopy() = atOnce(COPY, CopyWorker::class.java, ExistingWorkPolicy.REPLACE)

  fun lookAtTheHub() = atOnce(HUB_AWAY, HubAwayWorker::class.java, ExistingWorkPolicy.KEEP)

  fun bringBackMessages() = atOnce(LOST_MESSAGES, LostMessagesWorker::class.java, ExistingWorkPolicy.KEEP)

  fun askWhatIsOver() {
    val request = OneTimeWorkRequest.Builder(WhatIsOverWorker::class.java)
      .setConstraints(whenConnected)
      .setBackoffCriteria(BackoffPolicy.EXPONENTIAL, 10, TimeUnit.SECONDS)
    work.enqueueUniqueWork(WHAT_IS_OVER, ExistingWorkPolicy.KEEP, request.build())
  }

  fun showMessagesAgain(delayMillis: Long) {
    val request = OneTimeWorkRequest.Builder(MessagesBackWorker::class.java)
      .setInputData(Data.Builder().putLong(DELAY, delayMillis).build())
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
      request.setExpedited(OutOfQuotaPolicy.RUN_AS_NON_EXPEDITED_WORK_REQUEST)
    }
    work.enqueueUniqueWork(MESSAGES_BACK, ExistingWorkPolicy.KEEP, request.build())
  }

  fun blink(key: String) {
    val request = OneTimeWorkRequest.Builder(BlinkWorker::class.java).setInputData(blinksFor(key))
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
      request.setExpedited(OutOfQuotaPolicy.RUN_AS_NON_EXPEDITED_WORK_REQUEST)
    }
    work.enqueueUniqueWork(BLINK, ExistingWorkPolicy.REPLACE, request.build())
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

  fun settleBubblesLater(delayMillis: Long) {
    val request = OneTimeWorkRequest.Builder(BubbleWorker::class.java)
      .setInitialDelay(delayMillis, TimeUnit.MILLISECONDS)
      .build()
    work.enqueueUniqueWork(BUBBLES, ExistingWorkPolicy.REPLACE, request)
  }

  override fun lookNow() = lookForUpdate(delayMinutes = 0)

  override fun lookWhenLeftAlone() = lookForUpdate(delayMinutes = LEFT_ALONE_MINUTES + 1)

  private fun lookForUpdate(delayMinutes: Long) {
    val request = OneTimeWorkRequest.Builder(UpdateWorker::class.java)
      .setConstraints(whenConnected)
      .setInitialDelay(delayMinutes, TimeUnit.MINUTES)
      .setBackoffCriteria(BackoffPolicy.EXPONENTIAL, 1, TimeUnit.MINUTES)
      .build()
    val name = if (delayMinutes == 0L) UPDATE_NOW else UPDATE_LATER
    work.enqueueUniqueWork(name, ExistingWorkPolicy.REPLACE, request)
  }

  fun watchAdbPort(watching: Boolean) {
    if (watching) {
      repeat(ADB_PORT, PeriodicWorkRequest.Builder(AdbPortWorker::class.java, 15, TimeUnit.MINUTES))
    } else {
      work.cancelUniqueWork(ADB_PORT)
    }
  }

  fun keepUp(withRoot: Boolean) {
    if (!withRoot) {
      listOf(UPKEEP, UPKEEP_NOW).forEach(work::cancelUniqueWork)
      return
    }
    repeat(UPKEEP, PeriodicWorkRequest.Builder(UpkeepWorker::class.java, 15, TimeUnit.MINUTES))
    val now = OneTimeWorkRequest.Builder(UpkeepWorker::class.java).build()
    work.enqueueUniqueWork(UPKEEP_NOW, ExistingWorkPolicy.KEEP, now)
  }

  private fun askingTheHub(worker: Class<out ListenableWorker>) =
    PeriodicWorkRequest.Builder(worker, 15, TimeUnit.MINUTES).setConstraints(whenConnected)

  private fun repeat(name: String, request: PeriodicWorkRequest.Builder) {
    work.enqueueUniquePeriodicWork(name, ExistingPeriodicWorkPolicy.UPDATE, request.build())
  }

  private fun atOnce(name: String, worker: Class<out ListenableWorker>, policy: ExistingWorkPolicy) {
    val request = OneTimeWorkRequest.Builder(worker)
      .setConstraints(whenConnected)
      .setBackoffCriteria(BackoffPolicy.EXPONENTIAL, 10, TimeUnit.SECONDS)
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
      request.setExpedited(OutOfQuotaPolicy.RUN_AS_NON_EXPEDITED_WORK_REQUEST)
    }
    work.enqueueUniqueWork(name, policy, request.build())
  }

  private fun once(
    name: String,
    worker: Class<out ListenableWorker>,
    policy: ExistingWorkPolicy = ExistingWorkPolicy.KEEP,
    constraints: Constraints = whenConnected,
  ) {
    val request = OneTimeWorkRequest.Builder(worker)
      .setConstraints(constraints)
      .setBackoffCriteria(BackoffPolicy.EXPONENTIAL, 10, TimeUnit.SECONDS)
      .build()
    work.enqueueUniqueWork(name, policy, request)
  }

  companion object {
    const val BATTERY = "battery"
    const val CONNECTION = "connection"
    const val EARLY_CONNECTION = "connection-early"
    const val DELIVERY = "delivery"
    const val LATE_DELIVERY = "late-delivery"
    const val LATE_MINUTES = 5L
    const val CLEANUP = "cleanup"
    const val INBOX = "inbox"
    const val GROUP_NEWS = "group-news"
    const val MISSING_MINUTES = 10L
    const val ADB_PORT = "adb-port"
    const val UPKEEP = "upkeep"
    const val UPKEEP_NOW = "upkeep-now"
    const val WIDGETS = "widgets"
    const val LATE_WIDGETS = "late-widgets"
    const val BUBBLES = "bubbles"
    const val BLINK = "blink"
    const val COPY = "copy"
    const val HUB_AWAY = "hub-away"
    const val LOST_MESSAGES = "lost-messages"
    const val MESSAGES_BACK = "messages-back"
    const val WHAT_IS_OVER = "what-is-over"
    const val DELAY = "delay"
    const val SCREENSHOTS = "screenshots"
    const val FILES = "files"
    const val SCREENSHOT_WATCH = "screenshot-watch"
    const val CAMERA = "camera"
    const val CAMERA_WATCH = "camera-watch"
    const val UPDATE = "update"
    const val UPDATE_NOW = "update-now"
    const val UPDATE_LATER = "update-later"
    val notStarted = setOf(WorkInfo.State.ENQUEUED, WorkInfo.State.BLOCKED)
  }
}
