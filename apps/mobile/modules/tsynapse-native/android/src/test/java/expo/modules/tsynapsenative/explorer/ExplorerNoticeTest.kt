package expo.modules.tsynapsenative.explorer

import android.Manifest
import android.app.Application
import android.app.Notification
import android.app.NotificationManager
import androidx.work.ListenableWorker.Result
import androidx.work.testing.TestListenableWorkerBuilder
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf

private const val PATIENCE = 30_000L

@RunWith(RobolectricTestRunner::class)
class ExplorerNoticeTest {
  private val copy = ExplorerJob(
    id = "copy",
    kind = JobKind.COPY,
    names = listOf("Trip"),
    itemCount = 1,
    startedAt = 1,
    state = JobState.RUNNING,
    doneBytes = 40,
    bytes = 100,
    current = "a.jpg",
  )
  private val move = copy.copy(id = "move", kind = JobKind.MOVE, startedAt = 2, doneBytes = 100, current = "b.jpg")
  private val manager = context.getSystemService(NotificationManager::class.java)

  private fun Notification.text(key: String) = extras.getCharSequence(key)?.toString()

  private fun textsShown() = manager.activeNotifications.map { it.notification.text(Notification.EXTRA_TEXT) }

  @Test
  fun `shows the work that goes on and nothing else`() {
    assertEquals(JobsShown(JobKind.COPY, 40, "a.jpg", listOf("copy")), shownOf(listOf(copy)))
    assertEquals(JobsShown(JobKind.COPY, 70, "a.jpg", listOf("copy", "move")), shownOf(listOf(move, copy)))
    assertNull(shownOf(listOf(copy, move.copy(bytes = null)))?.percent)
    assertNull(shownOf(listOf(copy.copy(state = JobState.ASKS), move.copy(state = JobState.DONE))))
  }

  @Test
  fun `tells how far it is and can be stopped`() = runBlocking {
    shadowOf(context as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)
    val jobs = MutableStateFlow(mapOf(copy.id to copy))
    val attached = CompletableDeferred<Notification>()
    val following = launch { ExplorerNotice(context, jobs).follow { _, notification -> attached.complete(notification) } }
    val first = withTimeout(PATIENCE) { attached.await() }
    assertEquals("Copying files", first.text(Notification.EXTRA_TITLE))
    assertEquals("40%, a.jpg", first.text(Notification.EXTRA_TEXT))
    assertEquals(listOf("Stop"), first.actions.map { it.title.toString() })
    jobs.value = mapOf(copy.id to copy.copy(doneBytes = 90))
    withTimeout(PATIENCE) { while (textsShown() != listOf("90%, a.jpg")) delay(10) }
    following.cancel()
  }

  @Test
  fun `the worker ends when nothing is left to do`() {
    TestServices().use {
      assertEquals(Result.success(), runBlocking { TestListenableWorkerBuilder<ExplorerWorker>(context).build().doWork() })
    }
  }
}
