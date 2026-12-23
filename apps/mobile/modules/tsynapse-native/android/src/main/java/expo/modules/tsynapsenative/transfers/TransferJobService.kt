package expo.modules.tsynapsenative.transfers

import android.app.job.JobParameters
import android.app.job.JobService
import android.os.Build
import androidx.annotation.RequiresApi
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.logInfo
import kotlinx.coroutines.Job
import kotlinx.coroutines.MainScope
import kotlinx.coroutines.cancel
import kotlinx.coroutines.launch

@RequiresApi(Build.VERSION_CODES.UPSIDE_DOWN_CAKE)
internal class TransferJobService : JobService() {
  private val scope = MainScope()
  private val runs = mutableMapOf<Int, Job>()

  override fun onStartJob(parameters: JobParameters): Boolean {
    val transfers = Services.of(this).transfersWithNetwork()
    runs[parameters.jobId]?.cancel()
    runs[parameters.jobId] = scope.launch {
      val notice = launch {
        transfers.notice.follow { id, notification ->
          setNotification(parameters, id, notification, JOB_END_NOTIFICATION_POLICY_REMOVE)
        }
      }
      val isDone = transfers.engine.workAs(parameters.holder)
      notice.cancel()
      logInfo(if (isDone) "no transfer is left" else "transfers make no progress, Android starts them again later")
      jobFinished(parameters, !isDone)
    }
    return true
  }

  override fun onStopJob(parameters: JobParameters): Boolean {
    logInfo("Android stopped the transfers, reason ${parameters.stopReason}")
    runs.remove(parameters.jobId)?.cancel()
    val transfers = Services.of(this).transfers
    if (parameters.stopReason != JobParameters.STOP_REASON_USER) return transfers.engine.hasWorkFor(parameters.holder)
    transfers.stopAsTheOwnerDid()
    return false
  }

  private val JobParameters.holder: Holder
    get() = if (jobId == Need.WIFI.jobId) Holder.WIFI_JOB else Holder.JOB

  override fun onDestroy() {
    scope.cancel()
    super.onDestroy()
  }
}
