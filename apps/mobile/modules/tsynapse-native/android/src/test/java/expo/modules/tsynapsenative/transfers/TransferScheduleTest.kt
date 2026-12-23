package expo.modules.tsynapsenative.transfers

import android.app.job.JobScheduler
import android.content.Intent
import androidx.work.ListenableWorker.Result
import androidx.work.NetworkType
import androidx.work.testing.TestListenableWorkerBuilder
import expo.modules.tsynapsenative.testing.FakeDocuments
import expo.modules.tsynapsenative.testing.FakeFileHub
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.waitUntil
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config
import org.robolectric.shadows.ShadowLooper.idleMainLooper

@RunWith(RobolectricTestRunner::class)
class TransferScheduleTest {
  private val test = TestServices()
  private val hub = FakeFileHub()
  private val provider = FakeDocuments.install()
  private val content = bytes(4_500)
  private val transfers = test.current.transfers

  @After
  fun close() {
    hub.close()
    test.close()
  }

  private fun upload() {
    test.current.settings.useHub(hub.url)
    val uri = provider.store("video.mp4", content)
    transfers.held.take(uri)
    val chosen = Chosen(uri, "video.mp4", content.size.toLong(), modifiedAt = 1_000)
    runBlocking { transfers.upload("upload-1", chosen, null, null) }
  }

  private fun work() = test.active(TransferSchedule.NAME)

  @Test
  fun `asks for a job that the user started and that outlives a restart`() {
    val jobs = context.getSystemService(JobScheduler::class.java)
    val schedule = TransferSchedule(context, jobs)
    schedule.request()
    val planned = checkNotNull(jobs.getPendingJob(TransferSchedule.JOB))
    assertTrue(planned.isUserInitiated)
    assertTrue(planned.isPersisted)
    assertNotNull(planned.requiredNetwork)
    assertTrue(work().isEmpty())
    shadowOf(jobs).failOnJob(TransferSchedule.JOB)
    schedule.request()
    assertTrue(work().isEmpty())
    schedule.hurry()
    assertEquals(1, work().size)
  }

  @Test
  @Config(sdk = [33])
  fun `asks for work with a network before Android 14`() {
    upload()
    assertEquals(NetworkType.CONNECTED, work().single().constraints.requiredNetworkType)
    upload()
    assertEquals(1, work().size)
  }

  @Test
  @Config(sdk = [33])
  fun `the worker finishes the transfers`() {
    upload()
    val worker = TestListenableWorkerBuilder.from(context, TransferWorker::class.java).build()
    assertEquals(Result.success(), runBlocking { worker.doWork() })
    assertEquals(content.size, hub.content("video.mp4")?.size)
  }

  @Test
  fun `the actions of the notification pause, continue and cancel`() {
    upload()
    fun press(action: TransferAction) = action.intent(context, listOf("upload-1")).send()
    press(TransferAction.PAUSE)
    idleMainLooper()
    waitUntil("it is paused") { transfers.now().single().transfer.state == State.PAUSED }
    press(TransferAction.CONTINUE)
    idleMainLooper()
    waitUntil("it goes on") { transfers.now().single().transfer.state == State.RUNNABLE }
    press(TransferAction.CANCEL)
    idleMainLooper()
    waitUntil("it is cancelled") { transfers.now().isEmpty() }
  }

  @Test
  fun `ignores another broadcast`() {
    TransferActions().onReceive(context, Intent("another"))
    assertNull(TransferAction.of(Intent("another")))
  }
}
