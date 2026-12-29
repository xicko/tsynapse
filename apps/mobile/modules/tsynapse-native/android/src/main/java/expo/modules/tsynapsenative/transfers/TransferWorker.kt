package expo.modules.tsynapsenative.transfers

import android.content.Context
import androidx.work.CoroutineWorker
import androidx.work.WorkerParameters
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.stayAwake
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.launch

internal class TransferWorker(context: Context, parameters: WorkerParameters) : CoroutineWorker(context, parameters) {
  override suspend fun doWork(): Result = coroutineScope {
    val transfers = Services.of(applicationContext).transfersWithNetwork()
    val needsWifi = inputData.getString(TransferSchedule.NEED) == Need.WIFI.name
    val holder = if (needsWifi) Holder.WIFI_WORKER else Holder.WORKER
    val notice = launch { transfers.notice.follow { id, notification -> stayAwake("the transfers", id, notification) } }
    try {
      if (transfers.engine.workAs(holder)) Result.success() else Result.retry()
    } finally {
      notice.cancel()
    }
  }
}
