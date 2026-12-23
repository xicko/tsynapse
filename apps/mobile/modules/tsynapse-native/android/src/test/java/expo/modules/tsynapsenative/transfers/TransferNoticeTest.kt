package expo.modules.tsynapsenative.transfers

import android.app.Notification
import android.app.NotificationManager
import androidx.core.app.NotificationCompat
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.ServiceSettings
import expo.modules.tsynapsenative.testing.context
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeoutOrNull
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf

private const val MIB = 1L shl 20

@RunWith(RobolectricTestRunner::class)
class TransferNoticeTest {
  private val manager = context.getSystemService(NotificationManager::class.java)
  private val notice = TransferNotice(context, { running }, beforeFirst = 1, betweenLooks = 5)
  private val film = Transfer("film", Direction.UPLOAD, "http://hub.test", "film.mp4", 1_000 * MIB, 0)
  private var running = listOf(Pictured(film, Shown(Phase.MOVING, 450 * MIB, 5 * MIB)))

  private fun granted() = shadowOf(context as android.app.Application)
    .grantPermissions(android.Manifest.permission.POST_NOTIFICATIONS)

  private fun shown(): Notification? = manager.activeNotifications.singleOrNull()?.notification

  private fun Notification.text(key: String) = extras.getCharSequence(key)?.toString()

  private fun ending(id: String, outcome: Outcome, problem: Problem? = null) =
    Ending(film.copy(id = id, name = "$id.mp4", problem = problem), outcome)

  @Test
  fun `shows name, percent, speed and time left with both actions`() {
    var attached: Notification? = null
    runBlocking { withTimeoutOrNull(100) { notice.follow { _, notification -> attached = notification } } }
    val drawn = checkNotNull(attached)
    assertEquals("film.mp4", drawn.text(NotificationCompat.EXTRA_TITLE))
    assertEquals("45%, 5 MB/s, 1 min left", drawn.text(NotificationCompat.EXTRA_TEXT))
    assertEquals("Upload", drawn.text(NotificationCompat.EXTRA_SUB_TEXT))
    assertEquals(45, drawn.extras.getInt(NotificationCompat.EXTRA_PROGRESS))
    assertEquals(listOf("Pause", "Cancel"), drawn.actions.map { it.title.toString() })
  }

  @Test
  fun `counts several files and offers to pause all of them`() {
    val photo = Transfer("photo", Direction.UPLOAD, "http://hub.test", "photo.jpg", 1_000 * MIB, 1)
    val content = notice.contentOf(running + Pictured(photo, Shown(Phase.QUEUED, 0)))
    assertEquals("2 files", content.title)
    assertEquals("22%, 5 MB/s, 5 min left", content.text)
    assertNull(content.onlyId)
  }

  @Test
  fun `says what a transfer waits for`() {
    fun textIn(phase: Phase) = notice.contentOf(listOf(Pictured(film, Shown(phase, 0)))).text
    assertEquals("0%, waiting for the hub", textIn(Phase.WAITING))
    assertEquals("0%, reading the file", textIn(Phase.CHECKING))
    assertEquals("0%, connecting to the computer", textIn(Phase.CONNECTING))
    assertEquals("0%", textIn(Phase.QUEUED))
  }

  @Test
  fun `updates what is shown`() {
    granted()
    runBlocking {
      withTimeoutOrNull(200) {
        notice.follow { _, _ -> running = listOf(Pictured(film, Shown(Phase.MOVING, 900 * MIB, 5 * MIB))) }
      }
    }
    assertEquals("90%, 5 MB/s, less than a minute left", shown()?.text(NotificationCompat.EXTRA_TEXT))
  }

  @Test
  fun `tells how it ended only while the app is not in front`() {
    granted()
    val outcomes = OutcomeNotice(context)
    outcomes.appIsInFront(true)
    outcomes.tell(ending("a", Outcome.SENT))
    assertNull(shown())
    outcomes.appIsInFront(false)
    outcomes.tell(ending("a", Outcome.SENT))
    assertEquals("a.mp4", shown()?.text(NotificationCompat.EXTRA_TITLE))
    outcomes.tell(ending("b", Outcome.SENT))
    assertEquals("2 files arrived", shown()?.text(NotificationCompat.EXTRA_TITLE))
    outcomes.appIsInFront(true)
    assertNull(shown())
  }

  @Test
  fun `says why it stopped and offers to go on after a pause`() {
    granted()
    val outcomes = OutcomeNotice(context)
    outcomes.tell(ending("a", Outcome.STOPPED, Problem.HUB_FULL))
    assertEquals("Stopped: the hub has no room for it", shown()?.text(NotificationCompat.EXTRA_TEXT))
    outcomes.appIsInFront(true)
    outcomes.appIsInFront(false)
    outcomes.tellPaused(film)
    assertEquals(listOf("Continue"), shown()?.actions?.map { it.title.toString() })
    outcomes.forgetPaused()
    assertNull(shown())
  }

  @Test
  fun `says what waits for Wi-Fi and offers mobile data`() {
    granted()
    val settings = ServiceSettings(ServiceDatabase(context))
    val notice = WifiNotice(context, settings)
    val waiting = film.copy(size = 1_495 * MIB, done = 380 * MIB)
    notice.show(listOf(waiting))
    assertEquals("film.mp4", shown()?.text(NotificationCompat.EXTRA_TITLE))
    assertEquals("Waits for Wi-Fi, 380 MB of 1.46 GB", shown()?.text(NotificationCompat.EXTRA_TEXT))
    assertEquals(listOf("Use mobile data"), shown()?.actions?.map { it.title.toString() })
    manager.cancelAll()
    WifiNotice(context, settings).show(listOf(waiting))
    assertNull("the owner dismissed it", shown())
    notice.tellAgain()
    notice.show(listOf(waiting, waiting.copy(id = "second", done = 0)))
    assertEquals("2 files wait for Wi-Fi", shown()?.text(NotificationCompat.EXTRA_TITLE))
    assertEquals("Waits for Wi-Fi, 380 MB of 2.92 GB", shown()?.text(NotificationCompat.EXTRA_TEXT))
    notice.show(emptyList())
    assertNull(shown())
  }

  @Test
  fun `leaves out what waits for Wi-Fi while something else moves`() {
    val waiting = film.copy(id = "waiting", name = "waiting.mp4")
    running = running + Pictured(waiting, Shown(Phase.WAITING_FOR_WIFI, 0))
    var attached: Notification? = null
    runBlocking { withTimeoutOrNull(100) { notice.follow { _, notification -> attached = notification } } }
    assertEquals("film.mp4", attached?.text(NotificationCompat.EXTRA_TITLE))
  }

  @Test
  fun `writes sizes and spans`() {
    val sizes = listOf(-1L, 0, 1023, 1024, 1_572_864, 120 * MIB, 2_576_980_378)
    assertEquals(listOf("0 B", "0 B", "1023 B", "1 KB", "1.5 MB", "120 MB", "2.4 GB"), sizes.map(::formatBytes))
    val spans = listOf(59L, 60, 3_599, 7_300, 90_000, 270_000)
    assertEquals(listOf("less than a minute", "1 min", "59 min", "2 h", "1 day", "3 days"), spans.map(::formatSpan))
  }
}
