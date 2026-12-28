package expo.modules.tsynapsenative.transfers

import android.app.job.JobInfo
import android.app.job.JobScheduler
import android.content.ComponentName
import android.content.Context
import android.os.Build
import androidx.annotation.RequiresApi
import androidx.work.BackoffPolicy
import androidx.work.Constraints
import androidx.work.ExistingWorkPolicy
import androidx.work.NetworkType
import androidx.work.OneTimeWorkRequest
import androidx.work.WorkManager
import androidx.work.workDataOf
import expo.modules.tsynapsenative.logFailure
import java.util.concurrent.TimeUnit

private val firstPause = TimeUnit.SECONDS.toMillis(30)

internal class TransferSchedule(
  private val context: Context,
  private val jobs: JobScheduler? = ownJobs(context),
) : TransferJobs {

  override fun request(need: Need) {
    if (hasJob(need) || startsJob(need)) return
    startWork(need, ExistingWorkPolicy.KEEP)
  }

  override fun hurry(need: Need) {
    if (startsJob(need)) return
    if (need == Need.WIFI && hasJob(need)) return
    startWork(need, ExistingWorkPolicy.REPLACE)
  }

  private fun hasJob(need: Need): Boolean = jobs?.getPendingJob(need.jobId) != null

  private fun startsJob(need: Need): Boolean =
    Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE && startsUserInitiatedJob(need)

  @RequiresApi(Build.VERSION_CODES.UPSIDE_DOWN_CAKE)
  private fun startsUserInitiatedJob(need: Need): Boolean {
    val network = if (need == Need.WIFI) JobInfo.NETWORK_TYPE_UNMETERED else JobInfo.NETWORK_TYPE_ANY
    val job = JobInfo.Builder(need.jobId, ComponentName(context, TransferJobService::class.java))
      .setUserInitiated(true)
      .setPersisted(true)
      .setRequiredNetworkType(network)
      .setBackoffCriteria(firstPause, JobInfo.BACKOFF_POLICY_EXPONENTIAL)
      .build()
    return try {
      jobs?.schedule(job) == JobScheduler.RESULT_SUCCESS
    } catch (failure: RuntimeException) {
      logFailure("starting the job for transfers", failure)
      false
    }
  }

  private fun startWork(need: Need, policy: ExistingWorkPolicy) {
    val network = if (need == Need.WIFI) NetworkType.UNMETERED else NetworkType.CONNECTED
    val request = OneTimeWorkRequest.Builder(TransferWorker::class.java)
      .setConstraints(Constraints.Builder().setRequiredNetworkType(network).build())
      .setInputData(workDataOf(NEED to need.name))
      .setBackoffCriteria(BackoffPolicy.EXPONENTIAL, firstPause, TimeUnit.MILLISECONDS)
      .build()
    WorkManager.getInstance(context).enqueueUniqueWork(need.workName, policy, request)
  }

  companion object {
    const val NEED = "need"
    private const val NAMESPACE = "transfers"

    private fun ownJobs(context: Context): JobScheduler? {
      if (Build.VERSION.SDK_INT < Build.VERSION_CODES.UPSIDE_DOWN_CAKE) return null
      return context.getSystemService(JobScheduler::class.java)?.forNamespace(NAMESPACE)
    }
  }
}
