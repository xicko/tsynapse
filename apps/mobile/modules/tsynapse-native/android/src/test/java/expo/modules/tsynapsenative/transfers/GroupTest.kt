package expo.modules.tsynapsenative.transfers

import android.Manifest
import android.app.Application
import android.app.NotificationManager
import androidx.core.app.NotificationCompat
import expo.modules.tsynapsenative.testing.FakeFileHub
import expo.modules.tsynapsenative.testing.TestHub.Companion.problem
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.waitUntil
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import okhttp3.mockwebserver.MockResponse
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import java.util.concurrent.CopyOnWriteArrayList

private const val NO_GROUPS = """{"status":422,"errors":[{"location":"body.group","message":"unexpected property"}]}"""

@RunWith(RobolectricTestRunner::class)
class GroupTest {
  private val test = TransfersFixture()
  private val hub = test.hub
  private val content = bytes(1_500)
  private val names = listOf("a.jpg", "b.jpg", "c.jpg")
  private val trip = SentGroup("trip-0001", "Trip", 3, 4_500, isFolder = true)
  private val manager = context.getSystemService(NotificationManager::class.java)
  private val told = CopyOnWriteArrayList<Ending>()

  @Before
  fun listen() {
    shadowOf(context as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)
    val transfers = test.transfers
    test.scope.launch { transfers.told.collect(told::add) }
  }

  @After
  fun close() = test.close()

  private fun sendTrip(recipient: Recipient? = null) =
    names.forEach { test.upload(it, content, recipient, trip, folder = "sea".takeIf { _ -> it == "c.jpg" }) }

  private fun shown(): List<Pair<String?, String?>> = manager.activeNotifications.map { it.notification.extras }.map {
    it.getCharSequence(NotificationCompat.EXTRA_TITLE)?.toString() to
      it.getCharSequence(NotificationCompat.EXTRA_TEXT)?.toString()
  }

  private fun waitForNotice(title: String, text: String) =
    try {
      waitUntil("$title: $text") { title to text in shown() }
    } catch (late: IllegalStateException) {
      throw IllegalStateException("${shown()} is shown, and ${test.table.all()} is left", late)
    }

  @Test
  fun `every file names its group, and the end is told once`() {
    sendTrip()
    test.hold()
    waitForNotice("Trip", "3 files uploaded to the hub")
    val groups = hub.uploads.values.sortedBy { it.name }.map { checkNotNull(it.group) }
    assertEquals(listOf("trip-0001", "Trip", 3), listOf("key", "name", "count").map(groups.first()::get))
    assertEquals(listOf("", "", "sea"), groups.map { it.optString("folder") })
    assertEquals(1, shown().size)
    assertEquals(listOf(Outcome.SENT), told.map { it.outcome })
    assertTrue(test.table.all().isEmpty())
  }

  @Test
  fun `an older hub gets the files without the group`() {
    hub.before = { request ->
      val isRefused = request.method == "POST" && "\"group\"" in request.body.clone().readUtf8()
      if (isRefused) problem(422).setBody(NO_GROUPS) else null
    }
    sendTrip()
    test.hold()
    waitForNotice("Trip", "3 files uploaded to the hub")
    assertEquals(listOf(null, null, null), hub.uploads.values.map { it.group })
  }

  @Test
  fun `a computer that is reached directly hears of the group, too`() {
    FakeFileHub(receiverKey = "receiver-key").use { computer ->
      hub.introduces = computer
      sendTrip(Recipient("computer-1", "Desk"))
      test.hold()
      waitForNotice("Trip", "3 files arrived on the computer")
      assertEquals(listOf("Trip", "Trip", "Trip"), computer.uploads.values.map { it.group?.getString("name") })
    }
  }

  @Test
  fun `one file with a problem holds up nothing, and is told at the end`() {
    hub.before = { request ->
      if (request.method == "POST" && "a.jpg" in request.body.clone().readUtf8()) problem(507) else null
    }
    sendTrip()
    test.hold()
    waitForNotice("Trip", "2 of 3 files done. Stopped: the hub has no space for it")
    assertEquals(1, shown().size)
    assertTrue(told.isEmpty())
    hub.before = { null }
    runBlocking { test.transfers.engine.goOn(listOf("a.jpg")) }
    waitForNotice("Trip", "3 files uploaded to the hub")
    assertEquals(1, told.size)
  }

  @Test
  fun `what was deleted on the hub meanwhile is not sent any further`() {
    hub.before = { if (it.method == "POST") problem(410) else null }
    sendTrip()
    test.hold()
    names.forEach { test.waitForState(it, State.STOPPED) }
    assertEquals(listOf(Problem.GROUP_GONE), test.table.all().map { it.problem }.distinct())
  }

  @Test
  fun `is paused, goes on and is cancelled as one, and keeps what was sent`() {
    hub.before = { request -> if (request.method == "PATCH" && !isFirst(request.path)) MockResponse().setResponseCode(503) else null }
    sendTrip()
    test.hold()
    waitUntil("one is there") { test.table.all().size == 2 }
    val key = test.table.all().first().entryKey
    runBlocking { test.transfers.act(TransferAction.PAUSE, listOf(key)) }
    assertEquals(listOf(State.PAUSED, State.PAUSED), test.table.all().map { it.state })
    waitForNotice("Trip", "Paused")
    runBlocking { test.transfers.act(TransferAction.CONTINUE, listOf(key)) }
    assertEquals(listOf(State.RUNNABLE, State.RUNNABLE), test.table.all().map { it.state })
    runBlocking { test.transfers.engine.cancel(test.table.all().map { it.id }) }
    waitUntil("nothing is left") { test.table.all().isEmpty() }
    assertEquals(1, hub.uploads.size)
    assertTrue(hub.uploads.values.single().isComplete)
  }

  private fun isFirst(path: String?) = path.orEmpty().endsWith("/upload-1")

  @Test
  fun `goes on with the same group after the app was away`() {
    hub.before = { request -> if (request.method == "PATCH" && !isFirst(request.path)) MockResponse().setResponseCode(503) else null }
    sendTrip()
    test.hold()
    waitUntil("one is there") { test.table.all().size == 2 }
    test.killProcess()
    hub.before = { null }
    test.hold()
    waitForNotice("Trip", "3 files uploaded to the hub")
    assertEquals(3, hub.uploads.size)
    assertEquals(setOf("trip-0001"), hub.uploads.values.map { it.group?.getString("key") }.toSet())
  }

  @Test
  fun `many small files wait for Wi-Fi like one large file`() {
    test.isMetered = true
    sendTrip()
    test.hold()
    names.forEach { waitUntil("$it waits") { test.phaseOf(it) == Phase.WAITING_FOR_WIFI } }
    waitForNotice("Trip", "Waits for Wi-Fi, 0 B of 4.39 KB")
    test.upload("single.jpg", content)
    assertEquals(Outcome.SENT, test.waitForEnd("single.jpg"))
    runBlocking { test.transfers.act(TransferAction.USE_MOBILE_DATA, listOf("upload/trip-0001")) }
    names.forEach { assertEquals(Outcome.SENT, test.waitForEnd(it)) }
  }

  @Test
  fun `a picture alone is told as before`() {
    test.upload("single.jpg", content)
    test.hold()
    waitForNotice("single.jpg", "Uploaded to the hub")
    assertNull(hub.uploads.values.single().group)
  }
}
