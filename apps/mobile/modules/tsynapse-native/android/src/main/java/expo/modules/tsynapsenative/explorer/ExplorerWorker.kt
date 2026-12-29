package expo.modules.tsynapsenative.explorer

import android.content.Context
import androidx.work.CoroutineWorker
import androidx.work.WorkerParameters
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.stayAwake
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch

internal class ExplorerWorker(context: Context, parameters: WorkerParameters) : CoroutineWorker(context, parameters) {
  override suspend fun doWork(): Result = coroutineScope {
    val state = Services.of(applicationContext).explorerJobs.state
    val notice = launch {
      ExplorerNotice(applicationContext, state).follow { id, notification -> stayAwake("the files", id, notification) }
    }
    state.first { jobs -> jobs.values.none(ExplorerJob::isWorking) }
    notice.cancel()
    Result.success()
  }
}
