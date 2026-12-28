package expo.modules.tsynapsenative.transfers

import android.app.Notification
import android.app.NotificationManager
import android.content.Intent
import androidx.core.app.NotificationCompat
import androidx.core.content.IntentCompat
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.ServiceSettings
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.installAppScreen
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf

private const val MIB = 1L shl 20
private const val PATIENCE = 30_000L

@RunWith(RobolectricTestRunner::class)
class TransferNoticeTest {
  private val manager = context.getSystemService(NotificationManager::class.java)
  private val notice = TransferNotice(context, { running }, beforeFirst = 1, betweenLooks = 5)
  private val film = Transfer("film", Direction.UPLOAD, "http://hub.test", "film.mp4", 1_000 * MIB, 0)
  private var running = listOf(ShownTransfer(film, Shown(Phase.MOVING, 450 * MIB, 5 * MIB)))

  private fun granted() = shadowOf(context as android.app.Application)
    .grantPermissions(android.Manifest.permission.POST_NOTIFICATIONS)

  private fun shown(): Notification? = manager.activeNotifications.singleOrNull()?.notification

  private fun Notification.text(key: String) = extras.getCharSequence(key)?.toString()

  private fun ending(id: String, outcome: Outcome, problem: Problem? = null) =
    Ending(film.copy(id = id, name = "$id.mp4", problem = problem), outcome)

  private fun followUntil(attach: (Notification) -> Unit, isDone: () -> Boolean) = runBlocking {
    val following = launch { notice.follow { _, notification -> attach(notification) } }
    withTimeout(PATIENCE) { while (!isDone()) delay(1) }
    following.cancel()
  }

  private fun firstDrawn(): Notification {
    var attached: Notification? = null
    followUntil({ attached = it }) { attached != null }
    return checkNotNull(attached)
  }

  @Test
  fun `shows name, percent, speed and time left, and can be paused but not cancelled`() {
    val drawn = firstDrawn()
    assertEquals("film.mp4", drawn.text(NotificationCompat.EXTRA_TITLE))
    assertEquals("45%, 5 MB/s, 1 min left", drawn.text(NotificationCompat.EXTRA_TEXT))
    assertEquals("Upload", drawn.text(NotificationCompat.EXTRA_SUB_TEXT))
    assertEquals(45, drawn.extras.getInt(NotificationCompat.EXTRA_PROGRESS))
    assertEquals(listOf("Pause"), drawn.actions.map { it.title.toString() })
  }

  @Test
  fun `counts several files and offers to pause all of them`() {
    val photo = Transfer("photo", Direction.UPLOAD, "http://hub.test", "photo.jpg", 1_000 * MIB, 1)
    val content = notice.contentOf(running + ShownTransfer(photo, Shown(Phase.QUEUED, 0)))
    assertEquals("2 files", content.title)
    assertEquals("22%, 5 MB/s, 5 min left", content.text)
    assertNull(content.onlyEntry)
  }

  @Test
  fun `one line for what is sent together, with all its files`() {
    val trip = SentGroup("trip-0001", "Trip", 40, 4_000 * MIB)
    fun inTrip(id: String, change: Transfer.() -> Transfer = { this }) = film.copy(id = id, group = trip).change()
    val moving = ShownTransfer(inTrip("a"), Shown(Phase.MOVING, 500 * MIB, 5 * MIB))
    val queued = ShownTransfer(inTrip("b"), Shown(Phase.QUEUED, 0))
    val paused = ShownTransfer(inTrip("c") { copy(state = State.PAUSED) }, Shown(Phase.QUEUED, 0))
    val content = notice.contentOf(listOf(moving, queued, paused))
    assertEquals("Trip", content.title)
    assertEquals("37%, 5 MB/s, 8 min left", content.text)
    assertEquals("Upload, 37 of 40 files", content.about)
    assertEquals("upload/trip-0001", content.onlyEntry)
    val other = ShownTransfer(film.copy(id = "other"), Shown(Phase.QUEUED, 0))
    assertEquals("3 files", notice.contentOf(listOf(moving, queued, paused, other)).title)
  }

  @Test
  fun `says what a transfer waits for`() {
    fun textIn(phase: Phase) = notice.contentOf(listOf(ShownTransfer(film, Shown(phase, 0)))).text
    assertEquals("0%, waiting for the hub", textIn(Phase.WAITING))
    assertEquals("0%, reading the file", textIn(Phase.CHECKING))
    assertEquals("0%, connecting to the other device", textIn(Phase.CONNECTING))
    assertEquals("0%", textIn(Phase.QUEUED))
  }

  @Test
  fun `updates what is shown`() {
    granted()
    followUntil({ running = listOf(ShownTransfer(film, Shown(Phase.MOVING, 900 * MIB, 5 * MIB))) }) { shown() != null }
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

  private fun received(id: String, isForThisPhone: Boolean = true) = Ending(
    Transfer(
      id = id,
      direction = Direction.DOWNLOAD,
      hubUrl = "http://hub.test",
      name = "$id.jpg",
      size = 1,
      startedAt = 0,
      mediaType = "image/jpeg",
      recipient = if (isForThisPhone) Recipient("phone-1", "") else null,
      savedUri = "content://media/external_primary/images/media/$id",
      savedIn = "Pictures/tsynapse",
    ),
    Outcome.DOWNLOADED,
  )

  private fun Notification.intentOf(action: String) =
    shadowOf(actions.first { it.title.toString() == action }.actionIntent).savedIntent

  @Test
  fun `a file that came by itself can be opened and shared`() {
    granted()
    val outcomes = OutcomeNotice(context)
    outcomes.tell(received("1"))
    val one = checkNotNull(shown())
    assertEquals("Saved in Pictures/tsynapse", one.text(NotificationCompat.EXTRA_TEXT))
    assertEquals("files", one.channelId)
    val view = one.intentOf("Open")
    assertEquals(Intent.ACTION_VIEW, view.action)
    assertEquals("content://media/external_primary/images/media/1", view.dataString)
    assertTrue(view.flags and Intent.FLAG_GRANT_READ_URI_PERMISSION != 0)
    outcomes.appIsInFront(true)
    assertEquals("1.jpg", shown()?.text(NotificationCompat.EXTRA_TITLE))
    outcomes.appIsInFront(false)
    outcomes.tell(received("2"))
    outcomes.tell(received("3"))
    val several = checkNotNull(shown())
    assertEquals("2 files arrived on this phone", several.text(NotificationCompat.EXTRA_TITLE))
    assertEquals(listOf("Share"), several.actions.map { it.title.toString() })
    val sent = IntentCompat.getParcelableExtra(several.intentOf("Share"), Intent.EXTRA_INTENT, Intent::class.java)
    assertEquals(Intent.ACTION_SEND_MULTIPLE, sent?.action)
    assertEquals("image/jpeg", sent?.type)
    assertEquals(2, sent?.clipData?.itemCount)
  }

  @Test
  fun `a page that arrived opens in the app and not in another one`() {
    granted()
    installAppScreen()
    fun told(name: String, size: Long): Notification {
      val ending = received("1")
      OutcomeNotice(context).tell(ending.copy(transfer = ending.transfer.copy(name = name, size = size, fileId = "file-1")))
      return checkNotNull(shown())
    }
    val page = told("Plan.HTML", 200)
    listOf(page.intentOf("Open"), shadowOf(page.contentIntent).savedIntent).forEach { intent ->
      assertEquals(context.packageName, intent.component?.packageName ?: intent.`package`)
      assertEquals("file-1", intent.getStringExtra("fileId"))
      assertEquals("page", intent.getStringExtra("shows"))
    }
    assertEquals(listOf("Open", "Share"), page.actions.map { it.title.toString() })
    listOf(told("plan.html.zip", 200), told("large.html", 17 * MIB)).forEach { other ->
      assertEquals(Intent.ACTION_VIEW, other.intentOf("Open").action)
    }
  }

  @Test
  fun `a download by hand is told quietly and goes when the app opens`() {
    granted()
    val outcomes = OutcomeNotice(context)
    outcomes.tell(received("1", isForThisPhone = false))
    assertEquals("transfers", shown()?.channelId)
    outcomes.appIsInFront(true)
    assertNull(shown())
  }

  @Test
  fun `says why it stopped and offers to go on after a pause`() {
    granted()
    val outcomes = OutcomeNotice(context)
    outcomes.tell(ending("a", Outcome.STOPPED, Problem.HUB_FULL))
    assertEquals("Stopped: the hub has no space for it", shown()?.text(NotificationCompat.EXTRA_TEXT))
    outcomes.appIsInFront(true)
    outcomes.appIsInFront(false)
    outcomes.tellPaused(listOf(film))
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
    running = running + ShownTransfer(waiting, Shown(Phase.WAITING_FOR_WIFI, 0))
    assertEquals("film.mp4", firstDrawn().text(NotificationCompat.EXTRA_TITLE))
  }

  @Test
  fun `writes sizes and spans`() {
    val sizes = listOf(-1L, 0, 1023, 1024, 1_572_864, 120 * MIB, 2_576_980_378)
    assertEquals(listOf("0 B", "0 B", "1023 B", "1 KB", "1.5 MB", "120 MB", "2.4 GB"), sizes.map(::formatBytes))
    val spans = listOf(59L, 60, 3_599, 7_300, 90_000, 270_000)
    assertEquals(listOf("less than a minute", "1 min", "59 min", "2 h", "1 day", "3 days"), spans.map(context.resources::span))
  }
}
