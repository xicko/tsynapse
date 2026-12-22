package expo.modules.tsynapsenative.schedule

import android.content.Intent
import android.util.Log
import androidx.work.Configuration
import androidx.work.ListenableWorker.Result
import androidx.work.NetworkType
import androidx.work.WorkInfo
import androidx.work.WorkManager
import androidx.work.testing.SynchronousExecutor
import androidx.work.testing.TestListenableWorkerBuilder
import androidx.work.testing.WorkManagerTestInitHelper
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.context
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class ScheduleTest {
  private val hub = TestHub()
  private lateinit var services: Services

  @Before
  fun start() {
    val configuration = Configuration.Builder()
      .setMinimumLoggingLevel(Log.WARN)
      .setExecutor(SynchronousExecutor())
      .build()
    WorkManagerTestInitHelper.initializeTestWorkManager(context, configuration)
    services = Services(context)
    Services.replace(services)
  }

  @After
  fun close() {
    Services.replace(null)
    hub.close()
  }

  private fun work(name: String): List<WorkInfo> =
    WorkManager.getInstance(context).getWorkInfosForUniqueWork(name).get()

  private fun active(name: String) = work(name).filter { !it.state.isFinished }

  private fun restart(action: String) = RestartReceiver().onReceive(context, Intent(action))

  @Test
  fun `plans the work when a hub is chosen`() {
    services.useHub(hub.url)
    for (name in listOf("battery", "connection")) {
      val planned = active(name).single()
      assertEquals(15 * 60_000L, planned.periodicityInfo?.repeatIntervalMillis)
      assertEquals(NetworkType.CONNECTED, planned.constraints.requiredNetworkType)
    }
    for (name in listOf("battery-now", "connection-now", "delivery")) assertEquals(1, active(name).size)
  }

  @Test
  fun `starting twice does not plan twice`() {
    services.useHub(hub.url)
    val first = active("battery").single().id
    services.start()
    assertEquals(first, active("battery").single().id)
    assertEquals(1, active("delivery").size)
  }

  @Test
  fun `starts again after a restart and an update`() {
    services.settings.useHub(hub.url)
    restart(Intent.ACTION_BOOT_COMPLETED)
    assertEquals(1, active("battery").size)
    WorkManager.getInstance(context).cancelAllWork()
    restart(Intent.ACTION_MY_PACKAGE_REPLACED)
    assertEquals(1, active("battery").size)
  }

  @Test
  fun `plans nothing without a hub or for another broadcast`() {
    restart(Intent.ACTION_BOOT_COMPLETED)
    services.settings.useHub(hub.url)
    restart(Intent.ACTION_LOCALE_CHANGED)
    assertTrue(work("battery").isEmpty())
  }

  @Test
  fun `the connection service can be switched off and on`() {
    services.useHub(hub.url)
    services.useConnectionService(false)
    assertTrue(active("connection").isEmpty())
    assertEquals(1, active("battery").size)
    services.start()
    assertTrue(active("connection").isEmpty())
    services.useConnectionService(true)
    assertEquals(1, active("connection").size)
  }

  @Test
  fun `the battery worker also sends what waits`() = runBlocking {
    services.settings.useHub(hub.url)
    services.outbox.add("""{"title":"a"}""")
    context.sendStickyBroadcast(
      Intent(Intent.ACTION_BATTERY_CHANGED).putExtra("level", 50).putExtra("scale", 100)
    )
    val worker = TestListenableWorkerBuilder<BatteryWorker>(context).build()
    assertEquals(Result.success(), worker.doWork())
    assertEquals(1, hub.mirrored.size)
    assertEquals(1, hub.requests.count { it.path.endsWith("/battery") })
  }

  @Test
  fun `a delivery tries again, but not forever`() = runBlocking {
    services.settings.useHub(hub.url)
    services.outbox.add("""{"title":"a"}""")
    hub.respond = { TestHub.problem(503) }
    val first = TestListenableWorkerBuilder<DeliveryWorker>(context).setRunAttemptCount(0).build()
    assertEquals(Result.retry(), first.doWork())
    val last = TestListenableWorkerBuilder<DeliveryWorker>(context).setRunAttemptCount(5).build()
    assertEquals(Result.success(), last.doWork())
    assertEquals(1, services.outbox.size)
  }
}
