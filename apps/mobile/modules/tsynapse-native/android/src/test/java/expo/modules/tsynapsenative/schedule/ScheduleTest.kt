package expo.modules.tsynapsenative.schedule

import android.app.Application
import android.content.Intent
import android.net.NetworkCapabilities
import android.provider.DocumentsContract
import android.provider.MediaStore
import androidx.work.ListenableWorker.Result
import androidx.work.NetworkType
import androidx.work.WorkInfo
import androidx.work.WorkManager
import androidx.work.testing.TestListenableWorkerBuilder
import expo.modules.tsynapsenative.camera.CameraChoice
import expo.modules.tsynapsenative.camera.PhotoAccess
import expo.modules.tsynapsenative.shelves.MissedPictures
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.testing.FakeDocuments
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.add
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.installTailscale
import expo.modules.tsynapsenative.testing.posted
import expo.modules.tsynapsenative.testing.useNetwork
import expo.modules.tsynapsenative.testing.waitUntil
import expo.modules.tsynapsenative.transfers.Recipient
import expo.modules.tsynapsenative.update.UpdateMemory
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows

@RunWith(RobolectricTestRunner::class)
class ScheduleTest {
  private val test = TestServices()
  private val hub = test.hub
  private val services = test.current

  @After
  fun close() = test.close()

  private fun work(name: String) = test.work(name)

  private fun active(name: String) = test.active(name)

  private fun receive(action: String) = RestartReceiver().onReceive(context, Intent(action))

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
  fun `watches the pictures as long as screenshots are sent, and again after each change`() {
    val storage = "com.android.externalstorage.documents"
    Robolectric.setupContentProvider(FakeDocuments::class.java, storage)
    val folder = DocumentsContract.buildTreeDocumentUri(storage, "primary:DCIM/Screenshots")
    services.settings.useHub(hub.url)
    assertTrue(runBlocking { services.screenshots.turnOn(folder, Recipient("computer-1", "Mac mini")) })
    val watching = active("screenshot-watch").single()
    val pictures = MediaStore.Images.Media.EXTERNAL_CONTENT_URI
    assertEquals(listOf(pictures), watching.constraints.contentUriTriggers.map { it.uri })
    test.allowToRun(watching)
    waitUntil("it watches again") { active("screenshot-watch").singleOrNull()?.let { it.id != watching.id } == true }
    runBlocking { services.screenshots.turnOff() }
    assertTrue(active("screenshot-watch").isEmpty())
  }

  @Test
  fun `photos of the camera go only over Wi-Fi, and only while charging when the owner wants that`() {
    val permissions = PhotoAccess.asksFor.toTypedArray()
    Shadows.shadowOf(context as Application).grantPermissions(*permissions)
    services.settings.useHub(hub.url)
    val choice = CameraChoice(Recipient("computer-1", "attic"), "Photos")
    assertTrue(runBlocking { services.cameraPhotos.choose(choice.copy(onlyCharging = true)) })
    val media = listOf(MediaStore.Images.Media.EXTERNAL_CONTENT_URI, MediaStore.Video.Media.EXTERNAL_CONTENT_URI)
    assertEquals(media.toSet(), active("camera-watch").single().constraints.contentUriTriggers.map { it.uri }.toSet())
    fun conditions() = active("camera").single().constraints.let { it.requiredNetworkType to it.requiresCharging() }
    assertEquals(NetworkType.UNMETERED to true, conditions())
    runBlocking { services.cameraPhotos.choose(choice) }
    assertEquals(NetworkType.UNMETERED to false, conditions())
    WorkManager.getInstance(context).cancelAllWork()
    receive(Intent.ACTION_BOOT_COMPLETED)
    waitUntil("the photos go on after a restart") { active("camera").size == 1 && active("camera-watch").size == 1 }
    WorkManager.getInstance(context).cancelAllWork()
    MissedPictures().onCreate(context as Application)
    waitUntil("a photo is found that came while the app did not run") { active("camera").size == 1 }
    runBlocking { services.cameraPhotos.turnOff() }
    assertTrue(active("camera").isEmpty() && active("camera-watch").isEmpty())
  }

  @Test
  fun `starts again after a restart and an update`() {
    services.settings.useHub(hub.url)
    for (action in listOf(Intent.ACTION_BOOT_COMPLETED, Intent.ACTION_MY_PACKAGE_REPLACED)) {
      WorkManager.getInstance(context).cancelAllWork()
      receive(action)
      waitUntil("the work is planned after $action") { active("battery").size == 1 }
    }
  }

  @Test
  fun `plans nothing without a hub or for another broadcast`() {
    services.startAfterRestart()
    services.settings.useHub(hub.url)
    receive(Intent.ACTION_LOCALE_CHANGED)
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
  fun `looks for a new version of the app every hour, and once more when the app is left alone`() {
    services.useHub(hub.url)
    val planned = active("update").single()
    assertEquals(60 * 60_000L, planned.periodicityInfo?.repeatIntervalMillis)
    assertEquals(NetworkType.CONNECTED, planned.constraints.requiredNetworkType)
    WorkSchedule(context).lookNow()
    assertEquals(0L, active("update-now").single().initialDelayMillis)
    repeat(2) { WorkSchedule(context).lookWhenLeftAlone() }
    assertEquals(11 * 60_000L, active("update-later").single().initialDelayMillis)
  }

  @Test
  fun `an update of the app forgets what was known about it`() {
    val memory = UpdateMemory(ServiceDatabase(context))
    services.settings.useHub(hub.url)
    memory.rememberAsked("a")
    memory.wasPressed = true
    services.startAfterRestart()
    assertTrue(memory.wasPressed && !memory.askedRecently("a"))
    services.startAfterRestart(isNewVersion = true)
    assertFalse(memory.wasPressed)
    assertEquals(1, active("update").size)
  }

  @Test
  fun `the battery worker also sends what waits`() = runBlocking {
    services.settings.useHub(hub.url)
    services.outbox.add("a")
    context.sendStickyBroadcast(
      Intent(Intent.ACTION_BATTERY_CHANGED).putExtra("level", 50).putExtra("scale", 100),
    )
    val worker = TestListenableWorkerBuilder<BatteryWorker>(context).build()
    assertEquals(Result.success(), worker.doWork())
    assertEquals(1, hub.mirrored.size)
    assertEquals(1, hub.requests.count { it.path.endsWith("/battery") })
    assertEquals(1, hub.requests.count { it.path.endsWith("/phone-state") })
  }

  @Test
  fun `a delivery tries again, but not forever`() = runBlocking {
    services.settings.useHub(hub.url)
    services.outbox.add("a")
    hub.respond = { TestHub.problem(503) }
    val first = TestListenableWorkerBuilder<DeliveryWorker>(context).setRunAttemptCount(0).build()
    assertEquals(Result.retry(), first.doWork())
    val last = TestListenableWorkerBuilder<DeliveryWorker>(context).setRunAttemptCount(5).build()
    assertEquals(Result.success(), last.doWork())
    assertEquals(1, services.outbox.size)
    val late = active("late-delivery").single()
    assertEquals(5 * 60_000L, late.initialDelayMillis)
    assertEquals(NetworkType.CONNECTED, late.constraints.requiredNetworkType)
  }

  @Test
  fun `a delivery that finds no hub plans an early look for it`() = runBlocking {
    installTailscale()
    useNetwork(NetworkCapabilities.TRANSPORT_WIFI, "192.168.1.5")
    services.settings.useHub(hub.url)
    services.settings.rememberDevice(hub.url, "phone-1", onTailnet = true)
    services.outbox.add("a")
    assertEquals(Result.retry(), TestListenableWorkerBuilder<DeliveryWorker>(context).build().doWork())
    val early = active("connection-early").single()
    assertEquals(0L, early.initialDelayMillis)
    assertEquals(NetworkType.CONNECTED, early.constraints.requiredNetworkType)
  }

  @Test
  fun `the ten minutes for missing files start again with every file`() = runBlocking {
    val schedule = WorkSchedule(context)
    schedule.tellAboutGroupsLater()
    val first = active("group-news").single()
    assertEquals(10 * 60_000L, first.initialDelayMillis)
    schedule.tellAboutGroupsLater()
    assertTrue(active("group-news").single().id != first.id)
    assertEquals(Result.success(), TestListenableWorkerBuilder<GroupNewsWorker>(context).build().doWork())
  }

  @Test
  fun `a delivery that works plans no other one`() = runBlocking {
    services.settings.useHub(hub.url)
    services.outbox.add("a")
    val last = TestListenableWorkerBuilder<DeliveryWorker>(context).setRunAttemptCount(5).build()
    assertEquals(Result.success(), last.doWork())
    assertTrue(work("late-delivery").isEmpty())
  }

  @Test
  fun `a late delivery tries twice and leaves the rest to the regular work`() = runBlocking {
    services.settings.useHub(hub.url)
    services.outbox.add("a")
    hub.respond = { TestHub.problem(503) }
    val results = listOf(0, 1).map {
      TestListenableWorkerBuilder<LateDeliveryWorker>(context).setRunAttemptCount(it).build().doWork()
    }
    assertEquals(listOf(Result.retry(), Result.success()), results)
    assertTrue(work("late-delivery").isEmpty())
  }

  @Test
  fun `the connection worker sends what waits when the hub is there`() = runBlocking {
    services.settings.useHub(hub.url)
    services.outbox.add("a")
    val worker = TestListenableWorkerBuilder<ConnectionWorker>(context).build()
    assertEquals(Result.success(), worker.doWork())
    assertEquals(1, hub.mirrored.size)
  }

  @Test
  fun `deletes text that waited too long, also without a network and a hub`() = runBlocking {
    services.useHub(hub.url)
    assertEquals(NetworkType.NOT_REQUIRED, active("cleanup").single().constraints.requiredNetworkType)
    services.outbox.add("old")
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

    hub.respond = { if (it.notifications.isEmpty()) null else TestHub.problem(503) }
    services.mirror.posted(posted())
    waitUntil("another delivery is planned") { active("delivery").size == 2 }
    services.mirror.posted(posted(text = "Dinner?", id = 2))
    waitUntil("the second notification waits, too") { services.outbox.size == 2 }
    WorkSchedule(context).deliver()
    assertEquals(2, active("delivery").size)

    hub.respond = { null }
    tokenArrives.complete(Unit)
    test.allowToRun(active("delivery").single { it.id != first.id })
    waitUntil("everything is delivered") { services.outbox.size == 0 }
  }
}
