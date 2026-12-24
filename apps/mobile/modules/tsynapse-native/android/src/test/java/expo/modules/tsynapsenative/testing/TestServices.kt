package expo.modules.tsynapsenative.testing

import android.util.Log
import androidx.work.Configuration
import androidx.work.WorkInfo
import androidx.work.WorkManager
import androidx.work.testing.SynchronousExecutor
import androidx.work.testing.WorkManagerTestInitHelper
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.push.Channels

internal class TestServices(private val searchPath: String = "") : AutoCloseable {
  val hub = TestHub()
  val tokens = FakePushTokens()
  var current: Services
    private set

  init {
    allowNoListener()
    val configuration = Configuration.Builder()
      .setMinimumLoggingLevel(Log.WARN)
      .setExecutor(SynchronousExecutor())
      .build()
    WorkManagerTestInitHelper.initializeTestWorkManager(context, configuration)
    Channels.create(context)
    current = startProcess()
  }

  fun startProcess(): Services = Services(context, tokens, searchPath = searchPath).also {
    current = it
    Services.replace(it)
  }

  fun work(name: String): List<WorkInfo> = WorkManager.getInstance(context).getWorkInfosForUniqueWork(name).get()

  fun active(name: String): List<WorkInfo> = work(name).filter { !it.state.isFinished }

  fun allowToRun(work: WorkInfo) =
    checkNotNull(WorkManagerTestInitHelper.getTestDriver(context)).setAllConstraintsMet(work.id)

  override fun close() {
    Services.replace(null)
    hub.close()
  }
}
