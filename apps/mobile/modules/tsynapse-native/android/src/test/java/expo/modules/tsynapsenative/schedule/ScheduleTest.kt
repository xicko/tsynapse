package expo.modules.tsynapsenative.schedule

import android.content.Intent
import androidx.work.ListenableWorker.Result
import androidx.work.NetworkType
import androidx.work.WorkInfo
import androidx.work.WorkManager
import androidx.work.testing.TestListenableWorkerBuilder
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.posted
import expo.modules.tsynapsenative.testing.waitUntil
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class ScheduleTest {
  private val test = TestServices()
  private val hub = test.hub
  private val services = test.current

  @After
  fun close() = test.close()

  private fun work(name: String) = test.work(name)

  private fun active(name: String) = test.active(name)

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

  @Test
  fun `the connection worker sends what waits when the hub is there`() = runBlocking {
    services.settings.useHub(hub.url)
    services.outbox.add("""{"title":"a"}""")
    val worker = TestListenableWorkerBuilder<ConnectionWorker>(context).build()
    assertEquals(Result.success(), worker.doWork())
    assertEquals(1, hub.mirrored.size)
  }

  @Test
  fun `deletes text that waited too long, also without a network and a hub`() = runBlocking {
    services.useHub(hub.url)
    assertEquals(NetworkType.NOT_REQUIRED, active("cleanup").single().constraints.requiredNetworkType)
    services.outbox.add("""{"title":"old"}""")
    val database = ServiceDatabase(context)
    database.writableDatabase.execSQL("UPDATE waiting SET stored_at = 0")
    hub.close()
    assertEquals(Result.success(), TestListenableWorkerBuilder<CleanupWorker>(context).build().doWork())
    database.readableDatabase.rawQuery("SELECT body FROM waiting", null).use { assertEquals(0, it.count) }
    database.close()
  }

  @Test
  fun `plans one delivery for everything that waits`() {
    services.settings.useHub(hub.url)
    repeat(3) { WorkSchedule(context).deliver() }
    assertEquals(1, active("delivery").size)
  }

  @Test
  fun `a notification that fails while a delivery ends gets another delivery`() {
    val tokenArrives = CompletableDeferred<Unit>()
    var asked = false
    test.tokens.beforeAnswer = {
      asked = true
      tokenArrives.await()
    }
    services.settings.useHub(hub.url)
    WorkSchedule(context).deliver()
    val first = active("delivery").single()
    test.allowToRun(first)
    waitUntil("the first delivery waits for the token") { asked }
    assertEquals(WorkInfo.State.RUNNING, work("delivery").single().state)

    hub.respond = { if (it.path.endsWith("/notifications")) TestHub.problem(503) else null }
    services.mirror.posted(posted())
    waitUntil("another delivery is planned") { active("delivery").size == 2 }
    services.mirror.posted(posted(text = "Dinner?", id = 2))
    waitUntil("the second notification is refused, too") { hub.mirrored.size == 2 && services.outbox.size == 2 }
    WorkSchedule(context).deliver()
    assertEquals(2, active("delivery").size)

    hub.respond = { null }
    tokenArrives.complete(Unit)
    test.allowToRun(active("delivery").single { it.id != first.id })
    waitUntil("everything is delivered") { services.outbox.size == 0 }
  }
}
