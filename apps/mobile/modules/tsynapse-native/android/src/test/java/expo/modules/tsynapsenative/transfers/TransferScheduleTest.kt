package expo.modules.tsynapsenative.transfers

import android.app.job.JobInfo
import android.app.job.JobParameters
import android.app.job.JobScheduler
import android.content.Intent
import android.net.NetworkCapabilities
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
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config
import org.robolectric.shadow.api.Shadow
import org.robolectric.shadows.ShadowLooper.idleMainLooper
import org.robolectric.util.ReflectionHelpers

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

  private fun work(need: Need = Need.NETWORK) = test.active(need.workName)

  @Test
  fun `asks for a job that the user started and that outlives a restart`() {
    val jobs = context.getSystemService(JobScheduler::class.java)
    val schedule = TransferSchedule(context, jobs)
    schedule.request(Need.NETWORK)
    val planned = checkNotNull(jobs.getPendingJob(Need.NETWORK.jobId))
    assertTrue(planned.isUserInitiated)
    assertTrue(planned.isPersisted)
    assertFalse(planned.isForFreeNetworks)
    assertTrue(work().isEmpty())
    shadowOf(jobs).failOnJob(Need.NETWORK.jobId)
    schedule.request(Need.NETWORK)
    assertTrue(work().isEmpty())
    schedule.hurry(Need.NETWORK)
    assertEquals(1, work().size)
  }

  @Test
  fun `asks for a second job that waits for Wi-Fi`() {
    val jobs = context.getSystemService(JobScheduler::class.java)
    val schedule = TransferSchedule(context, jobs)
    schedule.request(Need.NETWORK)
    schedule.request(Need.WIFI)
    assertEquals(2, jobs.allPendingJobs.size)
    val planned = checkNotNull(jobs.getPendingJob(Need.WIFI.jobId))
    assertTrue(planned.isUserInitiated && planned.isPersisted)
    assertTrue(planned.isForFreeNetworks)
    shadowOf(jobs).failOnJob(Need.WIFI.jobId)
    schedule.hurry(Need.WIFI)
    assertTrue(work(Need.WIFI).isEmpty())
    jobs.cancel(Need.WIFI.jobId)
    schedule.hurry(Need.WIFI)
    assertEquals(NetworkType.UNMETERED, work(Need.WIFI).single().constraints.requiredNetworkType)
  }

  private val JobInfo.isForFreeNetworks: Boolean
    get() = checkNotNull(requiredNetwork).hasCapability(NetworkCapabilities.NET_CAPABILITY_NOT_METERED)

  @Test
  fun `a stop by the owner in the job pauses everything and asks for no other try`() {
    upload()
    val service = Robolectric.buildService(TransferJobService::class.java).create().get()
    fun stopFor(reason: Int): Boolean {
      val parameters = Shadow.newInstanceOf(JobParameters::class.java)
      ReflectionHelpers.setField(parameters, "jobId", Need.NETWORK.jobId)
      ReflectionHelpers.setField(parameters, "mStopReason", reason)
      return service.onStopJob(parameters)
    }
    assertTrue(stopFor(JobParameters.STOP_REASON_CONSTRAINT_CONNECTIVITY))
    assertFalse(stopFor(JobParameters.STOP_REASON_USER))
    waitUntil("it is paused") { transfers.now().single().transfer.state == State.PAUSED }
    assertEquals(Problem.APP_STOPPED, transfers.now().single().transfer.problem)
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
