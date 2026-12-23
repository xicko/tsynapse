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
import expo.modules.tsynapsenative.logFailure
import java.util.concurrent.TimeUnit

private val firstPause = TimeUnit.SECONDS.toMillis(30)

internal class TransferSchedule(
  private val context: Context,
  private val jobs: JobScheduler? = ownJobs(context),
) : Company {

  override fun request() {
    if (hasJob || startsJob()) return
    startWork(ExistingWorkPolicy.KEEP)
  }

  override fun hurry() {
    if (startsJob()) return
    startWork(ExistingWorkPolicy.REPLACE)
  }

  private val hasJob: Boolean
    get() = jobs?.getPendingJob(JOB) != null

  private fun startsJob(): Boolean =
    Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE && startsUserInitiatedJob()

  @RequiresApi(Build.VERSION_CODES.UPSIDE_DOWN_CAKE)
  private fun startsUserInitiatedJob(): Boolean {
    val job = JobInfo.Builder(JOB, ComponentName(context, TransferJobService::class.java))
      .setUserInitiated(true)
      .setPersisted(true)
      .setRequiredNetworkType(JobInfo.NETWORK_TYPE_ANY)
      .setBackoffCriteria(firstPause, JobInfo.BACKOFF_POLICY_EXPONENTIAL)
      .build()
    return try {
      jobs?.schedule(job) == JobScheduler.RESULT_SUCCESS
    } catch (failure: RuntimeException) {
      logFailure("starting the job for transfers", failure)
      false
    }
  }

  private fun startWork(policy: ExistingWorkPolicy) {
    val whenConnected = Constraints.Builder().setRequiredNetworkType(NetworkType.CONNECTED).build()
    val request = OneTimeWorkRequest.Builder(TransferWorker::class.java)
      .setConstraints(whenConnected)
      .setBackoffCriteria(BackoffPolicy.EXPONENTIAL, firstPause, TimeUnit.MILLISECONDS)
      .build()
    WorkManager.getInstance(context).enqueueUniqueWork(NAME, policy, request)
  }

  companion object {
    const val JOB = 1
    const val NAME = "transfers"

    private fun ownJobs(context: Context): JobScheduler? {
      if (Build.VERSION.SDK_INT < Build.VERSION_CODES.UPSIDE_DOWN_CAKE) return null
      return context.getSystemService(JobScheduler::class.java)?.forNamespace(NAME)
    }
  }
}
