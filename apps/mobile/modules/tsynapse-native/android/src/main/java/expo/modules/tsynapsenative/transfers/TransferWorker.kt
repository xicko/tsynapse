package expo.modules.tsynapsenative.transfers

import android.app.Notification
import android.content.Context
import android.content.pm.ServiceInfo
import android.os.Build
import androidx.work.CoroutineWorker
import androidx.work.ForegroundInfo
import androidx.work.WorkerParameters
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.logFailure
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.launch

internal class TransferWorker(context: Context, parameters: WorkerParameters) : CoroutineWorker(context, parameters) {
  override suspend fun doWork(): Result = coroutineScope {
    val transfers = Services.of(applicationContext).transfersWithNetwork()
    val needsWifi = inputData.getString(TransferSchedule.NEED) == Need.WIFI.name
    val holder = if (needsWifi) Holder.WIFI_WORKER else Holder.WORKER
    val notice = launch { transfers.notice.follow(::showInForeground) }
    try {
      if (transfers.engine.workAs(holder)) Result.success() else Result.retry()
    } finally {
      notice.cancel()
    }
  }

  private suspend fun showInForeground(id: Int, notification: Notification) {
    try {
      setForeground(foregroundInfo(id, notification))
    } catch (failure: IllegalStateException) {
      logFailure("staying awake for the transfers", failure)
    }
  }

  private fun foregroundInfo(id: Int, notification: Notification) =
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
      ForegroundInfo(id, notification, ServiceInfo.FOREGROUND_SERVICE_TYPE_DATA_SYNC)
    } else {
      ForegroundInfo(id, notification)
    }
}
